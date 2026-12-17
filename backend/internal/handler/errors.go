package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/cangrejometralleta/muchi-api/internal/model"
	"github.com/cangrejometralleta/muchi-api/internal/search"
)

// errorDescription Names the Public Answer for one HTTP Failure.
type errorDescription struct {
	Status  int
	Code    string
	Message string
}

var (
	errUnauthorized            = errorDescription{http.StatusUnauthorized, "unauthorized", "Bearer token required"}
	errMissingIdempotencyKey   = errorDescription{http.StatusBadRequest, "missing_idempotency_key", "Valid Idempotency-Key header required"}
	errInvalidRequest          = errorDescription{http.StatusBadRequest, "invalid_request", "Request is invalid"}
	errNotFound                = errorDescription{http.StatusNotFound, "not_found", "Search was not found"}
	errMissingStoreList        = errorDescription{http.StatusNotFound, "not_found", "Store publishes no such list"}
	errIdempotencyConflict     = errorDescription{http.StatusConflict, "idempotency_conflict", "Idempotency key was used with another request"}
	errInvalidState            = errorDescription{http.StatusConflict, "invalid_state", "Search cannot be cancelled"}
	errInternal                = errorDescription{http.StatusInternalServerError, "internal_error", "Internal service error"}
	errUnsupportedCardMetadata = errorDescription{http.StatusNotFound, "not_found", "Card metadata is not supported for this game"}
	errUnsupportedAutocomplete = errorDescription{http.StatusNotFound, "not_found", "Card autocomplete is not supported for this game"}
	errMissingCardName         = errorDescription{http.StatusBadRequest, "invalid_request", "Card name is required"}
	errUnsupportedCardNames    = errorDescription{http.StatusNotFound, "not_found", "Card name resolution is not supported for this game"}
	errCardNotFound            = errorDescription{http.StatusNotFound, "not_found", "Card was not found"}
	errUnsupportedLanguage     = errorDescription{http.StatusBadRequest, "invalid_request", "Language is not supported for this game"}
	errOrderNotFound           = errorDescription{http.StatusNotFound, "not_found", "Order was not found"}
	errOrderNotSupported       = errorDescription{http.StatusUnprocessableEntity, "order_not_supported", "This store cannot place an order yet"}
	errOrderConflict           = errorDescription{http.StatusConflict, "order_conflict", "Order already moved past that status"}
	errRateLimited             = errorDescription{http.StatusTooManyRequests, "rate_limited", "Too many requests; retry shortly"}
)

type errorReply struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	RequestID  string `json:"request_id"`
	IncidentID string `json:"incident_id,omitempty"`
}

func (a Handler) reportError(w http.ResponseWriter, r *http.Request, failure error) {
	a.reportDescription(w, r, describeFailure(failure), failure)
}

func (a Handler) reportDescription(w http.ResponseWriter, r *http.Request, description errorDescription, cause any) {
	writeErrorDescription(a.Logger, w, r, readRequestID(r), description, cause)
}

// writeErrorDescription Writes a Known Public Answer without exposing its cause.
func writeErrorDescription(logger *slog.Logger, w http.ResponseWriter, r *http.Request, requestID string, description errorDescription, cause any) {
	incident := ""
	if description.Status >= http.StatusInternalServerError {
		incident = fmt.Sprintf("inc_%d", time.Now().UnixNano())
		if logger == nil {
			logger = slog.Default()
		}
		logger.ErrorContext(r.Context(), "Request Failed", "request_id", requestID,
			"incident_id", incident, "error", cause)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(description.Status)
	_ = json.NewEncoder(w).Encode(errorReply{
		Code: description.Code, Message: description.Message,
		RequestID: requestID, IncidentID: incident,
	})
}

func describeFailure(failure error) errorDescription {
	switch {
	case errors.Is(failure, search.ErrInvalid):
		return errInvalidRequest
	case errors.Is(failure, search.ErrNotFound):
		return errNotFound
	case errors.Is(failure, model.ErrNoList):
		return errMissingStoreList
	case errors.Is(failure, search.ErrConflict):
		return errIdempotencyConflict
	case errors.Is(failure, search.ErrNotRunning):
		return errInvalidState
	case errors.Is(failure, search.ErrNoCardMetadata):
		return errUnsupportedCardMetadata
	case errors.Is(failure, search.ErrNoAutocomplete):
		return errUnsupportedAutocomplete
	case errors.Is(failure, search.ErrNoCardName):
		return errMissingCardName
	case errors.Is(failure, search.ErrNoCardNames):
		return errUnsupportedCardNames
	case errors.Is(failure, search.ErrCardNotFound):
		return errCardNotFound
	case errors.Is(failure, search.ErrUnsupportedLanguage):
		return errUnsupportedLanguage
	case errors.Is(failure, model.ErrOrderNotFound):
		return errOrderNotFound
	case errors.Is(failure, model.ErrOrderNotSupported):
		return errOrderNotSupported
	case errors.Is(failure, model.ErrOrderConflict):
		return errOrderConflict
	default:
		return errInternal
	}
}
