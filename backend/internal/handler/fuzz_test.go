package handler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/cangrejometralleta/muchi-api/internal/model"
	"github.com/cangrejometralleta/muchi-api/internal/search"
)

func FuzzSearchAndCardHandlers(f *testing.F) {
	f.Add("search_1", "Sol Ring", "req-abc", `{"cards":[{"name":"Sol Ring","quantity":1}],"options":{"verify_stock":false}}`)
	f.Add("a/b", "<script>alert(1)</script>", "<script>alert(1)</script>", "{bad json")
	f.Add("__reserved__", "' OR '1'='1", "bad\r\nid", `{"cards":[],"options":{"verify_stock":"no"}}`)
	f.Add("..", "Pokémon 🔥 Ñandú", strings.Repeat("r", 200), "null")

	router := Handler{
		Searches: search.Service{
			SearchService: search.SearchService{Repository: &fakeStore{}},
			CardService: search.CardService{
				Metadata:     map[model.Game]search.MetadataProvider{model.GameMagic: fakeMetadata{}},
				Autocomplete: map[model.Game]search.AutocompleteProvider{model.GameMagic: fakeMetadata{}},
			},
		},
		Token: "secret",
	}.BuildHandler()

	f.Fuzz(func(t *testing.T, searchID, cardName, requestID, jsonBody string) {
		targets := []struct {
			method string
			path   string
			body   string
		}{
			{http.MethodGet, "/v1/searches/" + url.PathEscape(searchID), ""},
			{http.MethodGet, "/v1/cards/metadata?name=" + url.QueryEscape(cardName), ""},
			{http.MethodGet, "/v1/cards/autocomplete?name=" + url.QueryEscape(cardName), ""},
			{http.MethodPost, "/v1/searches", jsonBody},
		}
		for _, tc := range targets {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer secret")
			req.Header.Set("Idempotency-Key", "fuzz-key")
			req.Header.Set("X-Request-ID", requestID)
			res := httptest.NewRecorder()

			router.ServeHTTP(res, req)

			if res.Code >= http.StatusInternalServerError {
				t.Fatalf("%s %s returned 5xx (%d): %s", tc.method, tc.path, res.Code, res.Body.String())
			}
			if res.Header().Get("X-Content-Type-Options") != "nosniff" || res.Header().Get("X-Frame-Options") != "DENY" || res.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("%s %s missing defensive headers: %v", tc.method, tc.path, res.Header())
			}
			if gotID := res.Header().Get("X-Request-ID"); !validRequestID(gotID) {
				t.Fatalf("%s %s emitted invalid X-Request-ID %q", tc.method, tc.path, gotID)
			}
		}
	})
}
