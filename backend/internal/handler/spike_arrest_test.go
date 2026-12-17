package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cangrejometralleta/muchi-api/internal/search"
)

func TestSpikeArrestProtectsHeavyGeneralAndWebhookTiers(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	limiter := NewSpikeArrest(SpikeArrestConfig{
		GeneralBurst: 6,
		GeneralRPM:   60,
		HeavyBurst:   2,
		HeavyRPM:     60,
		WebhookBurst: 1,
		WebhookRPM:   60,
		Clock:        func() time.Time { return now },
	})

	router := Handler{
		Searches: search.Service{
			SearchService: search.SearchService{
				MaxCards:    500,
				MaxQuantity: 99,
			},
		}.WithRepository(&fakeStore{}),
		Token:              "secret",
		OrderWebhookSecret: "wh-secret",
		OrderWebhook:       fakeOrderWebhook{},
		SpikeArrest:        limiter,
	}.BuildHandler()

	// Unauthenticated calls fail 401 before touching general quota.
	for range 5 {
		req := httptest.NewRequest(http.MethodGet, "/v1/supported-games", nil)
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", res.Code)
		}
	}

	// Invalid search payload returns 400 before consuming heavy search quota.
	badSearch := httptest.NewRequest(http.MethodPost, "/v1/searches", strings.NewReader(`{"bad":1}`))
	badSearch.Header.Set("Authorization", "Bearer secret")
	badSearch.Header.Set("Idempotency-Key", "idem-bad")
	badRes := httptest.NewRecorder()
	router.ServeHTTP(badRes, badSearch)
	if badRes.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid search, got %d", badRes.Code)
	}

	validBody := `{"cards":[{"name":"Sol Ring","quantity":1}],"options":{"verify_stock":false}}`
	for idx := range 2 {
		req := httptest.NewRequest(http.MethodPost, "/v1/searches", strings.NewReader(validBody))
		req.Header.Set("Authorization", "Bearer secret")
		req.Header.Set("Idempotency-Key", "idem-ok-"+string(rune('a'+idx)))
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != http.StatusAccepted {
			t.Fatalf("expected 202 on search %d, got %d: %s", idx, res.Code, res.Body.String())
		}
	}

	// Third valid search in the same instant trips heavy spike arrest (429).
	third := httptest.NewRequest(http.MethodPost, "/v1/searches", strings.NewReader(validBody))
	third.Header.Set("Authorization", "Bearer secret")
	third.Header.Set("Idempotency-Key", "idem-third")
	thirdRes := httptest.NewRecorder()
	router.ServeHTTP(thirdRes, third)
	if thirdRes.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on heavy burst overflow, got %d", thirdRes.Code)
	}
	if thirdRes.Header().Get("Retry-After") == "" || thirdRes.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing Retry-After or defensive headers: %v", thirdRes.Header())
	}
	var errPayload errorReply
	if err := json.Unmarshal(thirdRes.Body.Bytes(), &errPayload); err != nil || errPayload.Code != "rate_limited" {
		t.Fatalf("unexpected 429 payload: %s", thirdRes.Body.String())
	}

	// Advancing clock by 1s refills 1 token (60 RPM = 1/s).
	now = now.Add(time.Second)
	refilled := httptest.NewRequest(http.MethodPost, "/v1/searches", strings.NewReader(validBody))
	refilled.Header.Set("Authorization", "Bearer secret")
	refilled.Header.Set("Idempotency-Key", "idem-refilled")
	refilledRes := httptest.NewRecorder()
	router.ServeHTTP(refilledRes, refilled)
	if refilledRes.Code != http.StatusAccepted {
		t.Fatalf("expected 202 after refill, got %d", refilledRes.Code)
	}

	// Webhook spike arrest blocks second delivery in same second before signature/store lookup.
	for idx, want := range []int{http.StatusUnauthorized, http.StatusTooManyRequests} {
		req := httptest.NewRequest(http.MethodPost, "/v1/webhooks/woocommerce/shop.cl/orders", strings.NewReader(`{}`))
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("webhook call %d: expected %d, got %d", idx, want, res.Code)
		}
	}
}
