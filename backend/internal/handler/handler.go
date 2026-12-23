package handler

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/cangrejometralleta/muchi-api/internal/model"
	"github.com/cangrejometralleta/muchi-api/internal/search"
)

type Handler struct {
	Searches       search.Service
	Health         search.HealthStore
	Inventories    InventoryShelf
	OrderWebhook   OrderWebhookParser
	SupportedGames []model.GameSupport
	Stores         []model.ListedStore
	Token          string
	// AdminToken Guards operational Routes such as Inventory Cache Refreshes.
	// Empty Refuses every Call, keeping caller Tokens out of admin Operations.
	AdminToken         string
	Logger             *slog.Logger
	HealthCheckTimeout time.Duration
	// OrderWebhookSecret Verifies a Store Order Webhook's own Signature.
	// Empty Refuses every Delivery: an unsigned Webhook route is an open Door
	// to Confirm or Release an Order nobody Placed.
	OrderWebhookSecret string
	SpikeArrest        *SpikeArrest
	// CKPrices Answers the Card Kingdom price of a print. Nil leaves offers
	// without one.
	CKPrices CKReader
	// CKTimeout Bounds the Card Kingdom lookups of one request; zero means two seconds.
	CKTimeout time.Duration
}

// CKReader Answers the Card Kingdom price of one print and finish, or not found.
type CKReader interface {
	Quote(ctx context.Context, scryfallID, finishKey string) (model.CKQuote, bool, error)
}

// OrderWebhookParser Verifies and Decodes an incoming Store Order Webhook.
type OrderWebhookParser interface {
	VerifySignature(secret string, body []byte, signature string) bool
	ParseOrderUpdate(body []byte) (storeOrder string, target model.OrderStatus, moves bool, err error)
}

// InventoryShelf Forgets the Published Lists a Store Keeps, so the next Search
// Reads them again instead of Waiting for their Cache to Expire.
type InventoryShelf interface {
	RefreshStoreLists(ctx context.Context, store, label string) (int, error)
}

type contextKey string

const requestIDKey contextKey = "request_id"

const (
	defaultResultLimit = 50
	maxResultLimit     = 100
)

// BuildHandler Connects each API Story to its public route.
func (a Handler) BuildHandler() http.Handler {
	mux := http.NewServeMux()
	a.registerHealthRoutes(mux)
	a.registerSearchRoutes(mux)
	a.registerCardRoutes(mux)
	a.registerInventoryRoutes(mux)
	a.registerOrderWebhookRoutes(mux)
	return hardenHeaders(a.identifyRequest(a.recoverPanic(mux)))
}

func (a Handler) authenticate(next http.Handler) http.Handler {
	return a.authenticateToken(a.Token, a.guardGeneral(next))
}

func (a Handler) authenticateAdmin(next http.Handler) http.Handler {
	return a.authenticateToken(a.AdminToken, a.guardGeneral(next))
}

func (a Handler) authenticateToken(expected string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		value := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		sameLength := len(value) == len(expected)
		sameToken := subtle.ConstantTimeCompare([]byte(value), []byte(expected)) == 1
		valid := sameLength && sameToken
		if !valid || expected == "" {
			a.reportDescription(w, r, errUnauthorized, nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func hardenHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY")
		header.Set("Cache-Control", "no-store")
		header.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func (a Handler) identifyRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if !validRequestID(id) {
			id = fmt.Sprintf("req_%d", time.Now().UnixNano())
		}
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func validRequestID(id string) bool {
	if id == "" || len(id) > 128 {
		return false
	}
	for index := range len(id) {
		ch := id[index]
		allowed := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') || ch == '-' || ch == '_' || ch == '.' || ch == ':'
		if !allowed {
			return false
		}
	}
	return true
}

func (a Handler) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if value := recover(); value != nil {
				a.reportDescription(w, r, errInternal, value)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func requireIdempotency(w http.ResponseWriter, r *http.Request) (string, bool) {
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if key == "" || len(key) > 128 {
		writeErrorDescription(nil, w, r, readRequestID(r), errMissingIdempotencyKey, nil)
		return "", false
	}
	return key, true
}

func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	return ensureEOF(decoder)
}

func ensureEOF(decoder *json.Decoder) error {
	var extra any
	err := decoder.Decode(&extra)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return errors.New("request must contain one JSON value")
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func readRequestID(r *http.Request) string {
	id, _ := r.Context().Value(requestIDKey).(string)
	return id
}
