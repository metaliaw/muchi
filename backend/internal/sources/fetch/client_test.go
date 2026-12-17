package fetch

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetryFetch(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if attempts.Add(1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()
	client := Client{HTTP: server.Client(), MaxAttempts: 3, BaseDelay: time.Millisecond}
	data, err := client.FetchSource(context.Background(), "test", server.URL)
	if err != nil || string(data) != "ok" || attempts.Load() != 3 {
		t.Fatalf("FetchSource() data=%q attempts=%d err=%v", data, attempts.Load(), err)
	}
}

func TestSetHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "muchi-test/1.0" || !strings.Contains(r.Header.Get("Accept"), "application/json") {
			t.Fatalf("unexpected headers: %v", r.Header)
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()
	client := Client{HTTP: server.Client(), UserAgent: "muchi-test/1.0", MaxAttempts: 1}
	if _, err := client.FetchSource(context.Background(), "test", server.URL); err != nil {
		t.Fatal(err)
	}
}

func TestStopRetry(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client := Client{HTTP: server.Client(), MaxAttempts: 3, BaseDelay: time.Millisecond}
	_, err := client.FetchSource(context.Background(), "test", server.URL)
	if err == nil || attempts.Load() != 1 {
		t.Fatalf("FetchSource() attempts=%d err=%v", attempts.Load(), err)
	}
}

func TestParseRetry(t *testing.T) {
	if got := ParseRetryAfter("2"); got != 2*time.Second {
		t.Fatalf("ParseRetryAfter() = %s", got)
	}
}

func TestStorefrontHeaders(t *testing.T) {
	var ajax atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ajax.Load() {
			if r.Header.Get("X-Requested-With") != "XMLHttpRequest" || r.Header.Get("Referer") != "http://"+r.Host+"/" {
				t.Errorf("missing storefront headers: %v", r.Header)
			}
		} else if r.Header.Get("X-Requested-With") != "" {
			t.Error("storefront headers leaked to ordinary request")
		}
		_, _ = w.Write([]byte(`{"products":[]}`))
	}))
	defer server.Close()
	client := Client{HTTP: server.Client(), MaxAttempts: 1}
	ajax.Store(true)
	if _, err := client.FetchStorefront(context.Background(), "test", server.URL); err != nil {
		t.Fatal(err)
	}
	ajax.Store(false)
	if _, err := client.FetchSource(context.Background(), "test", server.URL); err != nil {
		t.Fatal(err)
	}
}

func TestStopLongRetryAfter(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.Header().Set("Retry-After", "3600")
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	client := Client{HTTP: server.Client(), MaxAttempts: 3, BaseDelay: time.Millisecond}
	started := time.Now()
	_, err := client.FetchSource(context.Background(), "test", server.URL)
	if err == nil || attempts.Load() != 1 || time.Since(started) > time.Second {
		t.Fatalf("FetchSource() attempts=%d elapsed=%s err=%v", attempts.Load(), time.Since(started), err)
	}
}

func TestStopRetryPastDeadline(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.Header().Set("Retry-After", "10")
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	client := Client{HTTP: server.Client(), MaxAttempts: 3, BaseDelay: time.Millisecond}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	started := time.Now()
	_, err := client.FetchSource(ctx, "test", server.URL)
	if err == nil || attempts.Load() != 1 || time.Since(started) > time.Second {
		t.Fatalf("FetchSource() attempts=%d elapsed=%s err=%v", attempts.Load(), time.Since(started), err)
	}
}

func TestHonorShortRetryAfter(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if attempts.Add(1) < 2 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()
	client := Client{HTTP: server.Client(), MaxAttempts: 2, BaseDelay: time.Millisecond}
	data, err := client.FetchSource(context.Background(), "test", server.URL)
	if err != nil || string(data) != "ok" || attempts.Load() != 2 {
		t.Fatalf("FetchSource() data=%q attempts=%d err=%v", data, attempts.Load(), err)
	}
}

// TestStatusErrorStaysReadable Keeps a Maintenance Page out of every Log Line
// and out of the Fault the API Answers with.
func TestStatusErrorStaysReadable(t *testing.T) {
	page := "<!doctype html>\n<html>\n  <head>\n    <title></title>\n  </head>\n  <body>\n" +
		strings.Repeat("    <p>Estaremos de vuelta en breve.</p>\n", 20) + "</body>\n</html>\n"
	message := StatusError{Code: 503, Body: page}.Error()
	if strings.Contains(message, "\n") {
		t.Fatalf("message spans lines: %q", message)
	}
	if len(message) > 200 {
		t.Fatalf("message is %d bytes: %q", len(message), message)
	}
	if !strings.Contains(message, "503") {
		t.Fatalf("message lost the status: %q", message)
	}
	if got := (StatusError{Code: 404}).Error(); got != "source returned HTTP 404" {
		t.Fatalf("empty body message = %q", got)
	}
}

// TestThrottledNamesOnlyTheRateLimit Covers the Line between a Store Asking
// for Calm and a Store Falling over. Only 429 Means the first.
func TestAnsweredMissingCoversCallerAndNotFoundStatuses(t *testing.T) {
	for _, code := range []int{http.StatusBadRequest, http.StatusNotFound} {
		if !AnsweredMissing(StatusError{Code: code}) {
			t.Errorf("HTTP %d should count as missing/syntax answer", code)
		}
	}
	for _, code := range []int{http.StatusForbidden, http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		if AnsweredMissing(StatusError{Code: code}) {
			t.Errorf("HTTP %d must not count as answered missing", code)
		}
	}
	if AnsweredMissing(errors.New("connection refused")) {
		t.Error("network error read as answered missing")
	}
}

func TestThrottledNamesOnlyTheRateLimit(t *testing.T) {
	if !Throttled(StatusError{Code: 429}) {
		t.Error("a 429 did not read as throttling")
	}
	for _, code := range []int{500, 503, 404, 403} {
		if Throttled(StatusError{Code: code}) {
			t.Errorf("HTTP %d read as throttling", code)
		}
	}
	if Throttled(errors.New("connection refused")) {
		t.Error("a dead connection read as throttling")
	}
}
