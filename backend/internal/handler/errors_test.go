package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cangrejometralleta/muchi-api/internal/search"
)

func TestReportErrorMapsKnownFailures(t *testing.T) {
	cases := []struct {
		name    string
		failure error
		want    errorDescription
	}{
		{name: "invalid", failure: search.ErrInvalid, want: errInvalidRequest},
		{name: "missing", failure: search.ErrNotFound, want: errNotFound},
		{name: "conflict", failure: search.ErrConflict, want: errIdempotencyConflict},
		{name: "state", failure: search.ErrNotRunning, want: errInvalidState},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			response := httptest.NewRecorder()
			writeErrorDescription(nil, response, request, "req-1", describeFailure(test.failure), test.failure)
			if response.Code != test.want.Status || !strings.Contains(response.Body.String(), `"code":"`+test.want.Code+`"`) || !strings.Contains(response.Body.String(), `"request_id":"req-1"`) {
				t.Fatalf("response = %d %s", response.Code, response.Body.String())
			}
		})
	}
}

func TestReportErrorHidesUnexpectedFailure(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	failure := errors.New("database password leaked")
	writeErrorDescription(nil, response, request, "req-2", describeFailure(failure), failure)
	if response.Code != http.StatusInternalServerError || strings.Contains(response.Body.String(), "password") || !strings.Contains(response.Body.String(), `"incident_id":"inc_`) {
		t.Fatalf("response = %d %s", response.Code, response.Body.String())
	}
}
