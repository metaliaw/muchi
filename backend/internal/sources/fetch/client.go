package fetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// UserAgent Identifies this Service to Card Sources; it does not Vary by
// Environment.
const UserAgent = "muchi-api/1.0"

var ErrCircuitOpen = errors.New("source circuit is open")

// bodyCapFallback keeps an unset MaxBodyBytes from truncating every response to
// nothing. It Holds the largest published Inventory with room to Grow: a Moxfield
// List already Weighs three Megabytes, and a truncated one Decodes into nothing.
const bodyCapFallback = 16 << 20

// retryAfterCeiling Bounds how long a Source may Hold the Caller.
// Past it, Retry-After Reads as "come back later", not as a Wait.
const retryAfterCeiling = 30 * time.Second

// TrafficGate Coordinates calls through https://firebase.google.com/docs/firestore/manage-data/transactions.
type TrafficGate interface {
	AwaitSource(context.Context, string) error
	RecordSource(context.Context, string, time.Duration, error) error
}

type Client struct {
	HTTP         *http.Client
	Gate         TrafficGate
	Logger       *slog.Logger
	UserAgent    string
	MaxAttempts  int
	BaseDelay    time.Duration
	MaxBodyBytes int64
	storefront   bool
}

type StatusError struct {
	Code int
	Body string
}

// bodyHint Bounds how much of a Failed Body the Message Carries. A Maintenance
// Page is a Kilobyte of HTML, and that Kilobyte Travelled into every Log Line
// and into the Fault the API Answers with.
const bodyHint = 120

func (e StatusError) Error() string {
	hint := readBodyHint(e.Body)
	if hint == "" {
		return fmt.Sprintf("source returned HTTP %d", e.Code)
	}
	return fmt.Sprintf("source returned HTTP %d: %s", e.Code, hint)
}

// readBodyHint Leaves one readable Line: the Body Keeps its Shape in the Store,
// not in the Message that Names the Failure.
func readBodyHint(body string) string {
	hint := strings.Join(strings.Fields(body), " ")
	if len(hint) <= bodyHint {
		return hint
	}
	return hint[:bodyHint] + "â€¦"
}

func (c Client) FetchSource(ctx context.Context, domain, target string) ([]byte, error) {
	var lastErr error
	for attempt := 1; attempt <= c.MaxAttempts; attempt++ {
		data, retryAfter, err := c.fetchAttempt(ctx, domain, target, attempt)
		if err == nil {
			return data, nil
		}
		lastErr = err
		if !CanRetry(err) || attempt == c.MaxAttempts || !canWaitRetry(ctx, retryAfter) {
			break
		}
		if err := waitRetry(ctx, retryAfter, c.BaseDelay, attempt); err != nil {
			return nil, err
		}
	}
	return nil, lastErr
}

func (c Client) fetchAttempt(ctx context.Context, domain, target string, attempt int) ([]byte, time.Duration, error) {
	if c.Gate != nil {
		if err := c.Gate.AwaitSource(ctx, domain); err != nil {
			return nil, 0, err
		}
	}
	started := time.Now()
	data, retry, err := c.sendRequest(ctx, target)
	if c.Gate != nil {
		_ = c.Gate.RecordSource(ctx, domain, time.Since(started), err)
	}
	if c.Logger != nil {
		c.Logger.InfoContext(ctx, "Source Request", "source", domain, "attempt", attempt, "latency_ms", time.Since(started).Milliseconds(), "error", err)
	}
	return data, retry, err
}

func (c Client) sendRequest(ctx context.Context, target string) ([]byte, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, 0, err
	}
	userAgent := c.UserAgent
	if userAgent == "" {
		userAgent = UserAgent
	}
	req.Header.Set("Accept", "application/json, text/html;q=0.9")
	req.Header.Set("User-Agent", userAgent)
	if c.storefront {
		req.Header.Set("X-Requested-With", "XMLHttpRequest")
		req.Header.Set("Referer", req.URL.Scheme+"://"+req.URL.Host+"/")
	}
	response, err := c.HTTP.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer response.Body.Close()
	retry := ParseRetryAfter(response.Header.Get("Retry-After"))
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
		return nil, retry, StatusError{Code: response.StatusCode, Body: string(data)}
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, c.bodyCap()))
	return data, retry, err
}

func (c Client) bodyCap() int64 {
	if c.MaxBodyBytes < 1 {
		return bodyCapFallback
	}
	return c.MaxBodyBytes
}

// Throttled Answers whether a Source Asked the Caller to Slow down.
//
// A 429 is not a Sick Store. It is a healthy one Saying the Calls Arrive too
// Fast, and the Answer is to Space them â€” not to Count the Store as Falling
// until its Circuit Opens and nobody Asks it anything for a Minute.
func Throttled(err error) bool {
	var status StatusError
	return errors.As(err, &status) && status.Code == http.StatusTooManyRequests
}

// AnsweredMissing Answers whether a Source Replied that the Asked Resource Does
// not Exist or was Rejected by Query Syntax. A 400 or 404 Proves the Source is
// Up; Counting it against the Circuit Breaker Lets one Bad Query Silence it.
func AnsweredMissing(err error) bool {
	var status StatusError
	return errors.As(err, &status) && (status.Code == http.StatusBadRequest || status.Code == http.StatusNotFound)
}

func CanRetry(err error) bool {
	if errors.Is(err, ErrCircuitOpen) {
		return false
	}
	var status StatusError
	if errors.As(err, &status) {
		return status.Code == http.StatusTooManyRequests || status.Code >= 500
	}
	return true
}

func ParseRetryAfter(value string) time.Duration {
	seconds, err := strconv.Atoi(value)
	if err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second
	}
	date, err := http.ParseTime(value)
	if err != nil {
		return 0
	}
	return max(time.Until(date), 0)
}

// canWaitRetry Answers whether the asked Wait Fits the Caller's Budget.
func canWaitRetry(ctx context.Context, retry time.Duration) bool {
	if retry > retryAfterCeiling {
		return false
	}
	deadline, ok := ctx.Deadline()
	return !ok || retry < time.Until(deadline)
}

func waitRetry(ctx context.Context, retry, base time.Duration, attempt int) error {
	if retry <= 0 {
		factor := time.Duration(1 << (attempt - 1))
		retry = base*factor + time.Duration(rand.Int64N(int64(max(base, time.Millisecond))))
	}
	timer := time.NewTimer(retry)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// FetchStorefront Uses the Public Ajax Contract while Preserving Retries and Traffic Coordination.
func (c Client) FetchStorefront(ctx context.Context, domain, target string) ([]byte, error) {
	c.storefront = true
	return c.FetchSource(ctx, domain, target)
}

// SessionRequest Carries one Call that Moves a Store Session forward, such as
// Adding a Line to a Cart.
type SessionRequest struct {
	Method string
	Target string
	Body   []byte
	Header http.Header
}

// SendSession Makes one Call with a Body and Hands back the Reply Headers the
// Session Lives in. It never Retries: a second Add to Cart Doubles the Line.
func (c Client) SendSession(ctx context.Context, domain string, request SessionRequest) ([]byte, http.Header, error) {
	if c.Gate != nil {
		if err := c.Gate.AwaitSource(ctx, domain); err != nil {
			return nil, nil, err
		}
	}
	started := time.Now()
	data, header, err := c.sendSession(ctx, request)
	if c.Gate != nil {
		_ = c.Gate.RecordSource(ctx, domain, time.Since(started), err)
	}
	if c.Logger != nil {
		c.Logger.InfoContext(ctx, "Source Session Request", "source", domain, "method", request.Method, "latency_ms", time.Since(started).Milliseconds(), "error", err)
	}
	return data, header, err
}

func (c Client) sendSession(ctx context.Context, request SessionRequest) ([]byte, http.Header, error) {
	var body io.Reader
	if request.Body != nil {
		body = strings.NewReader(string(request.Body))
	}
	req, err := http.NewRequestWithContext(ctx, request.Method, request.Target, body)
	if err != nil {
		return nil, nil, err
	}
	for key, values := range request.Header {
		req.Header[key] = values
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.UserAgent)
	if request.Body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := c.HTTP.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
		return nil, response.Header, StatusError{Code: response.StatusCode, Body: string(data)}
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, c.bodyCap()))
	return data, response.Header, err
}
