package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/cangrejometralleta/muchi-api/internal/model"
	"github.com/cangrejometralleta/muchi-api/internal/search"
)

const maxDocumentIDBytes = 1500

// readResourceID Validates a Caller-Supplied Identifier that Maps straight
// onto a Firestore Document Key. Rejecting Slashes and Reserved Names at the
// Edge Prevents Backend Storage Errors from Escaping as 500s.
func (a Handler) readResourceID(w http.ResponseWriter, r *http.Request, field string) (string, bool) {
	id := r.PathValue(field)
	if strings.TrimSpace(id) == "" || len(id) > maxDocumentIDBytes || strings.Contains(id, "/") ||
		id == "." || id == ".." || (strings.HasPrefix(id, "__") && strings.HasSuffix(id, "__")) {
		a.reportError(w, r, search.ErrInvalid)
		return "", false
	}
	return id, true
}

func (a Handler) registerSearchRoutes(mux *http.ServeMux) {
	mux.Handle("GET /v1/supported-games", a.authenticate(http.HandlerFunc(a.listSupportedGames)))
	mux.Handle("GET /v1/offers/{offer_id}", a.authenticate(http.HandlerFunc(a.getOffer)))
	mux.Handle("POST /v1/searches", a.authenticate(http.HandlerFunc(a.createSearch)))
	mux.Handle("GET /v1/searches/{search_id}", a.authenticate(http.HandlerFunc(a.getSearch)))
	mux.Handle("GET /v1/searches/{search_id}/results", a.authenticate(http.HandlerFunc(a.listResults)))
	mux.Handle("POST /v1/searches/{search_id}/stock", a.authenticate(http.HandlerFunc(a.checkStock)))
	mux.Handle("POST /v1/searches/{search_id}/checkout", a.authenticate(http.HandlerFunc(a.createCheckoutLinks)))
	mux.Handle("POST /v1/searches/{search_id}/orders", a.authenticate(http.HandlerFunc(a.placeOrder)))
	mux.Handle("GET /v1/searches/{search_id}/orders/{order_id}", a.authenticate(http.HandlerFunc(a.getOrder)))
	mux.Handle("POST /v1/searches/{search_id}/orders/links", a.authenticate(http.HandlerFunc(a.linkOrder)))
	mux.Handle("POST /v1/searches/{search_id}/orders/{order_id}/report", a.authenticate(http.HandlerFunc(a.reportOrder)))
	mux.Handle("POST /v1/searches/{search_id}/cancel", a.authenticate(http.HandlerFunc(a.cancelSearch)))
}

func (a Handler) getOffer(w http.ResponseWriter, r *http.Request) {
	offer, err := a.Searches.GetOffer(r.Context(), r.PathValue("offer_id"))
	if err != nil {
		a.reportError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, a.renderOfferWithCK(r.Context(), offer))
}

func (a Handler) listSupportedGames(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	if kind != "" && kind != string(model.KindSingle) && kind != string(model.KindSealed) {
		a.reportError(w, r, search.ErrInvalid)
		return
	}
	games := make([]model.GameSupport, 0, len(a.SupportedGames))
	for _, game := range a.SupportedGames {
		if kind != "" && !game.Asked(kind == string(model.KindSealed)) {
			continue
		}
		games = append(games, game)
	}
	writeJSON(w, http.StatusOK, map[string]any{"games": renderGameSupportList(games)})
}

func (a Handler) createSearch(w http.ResponseWriter, r *http.Request) {
	key, ok := requireIdempotency(w, r)
	if !ok {
		return
	}
	input, err := decodeSearch(r)
	if err != nil {
		a.reportError(w, r, search.ErrInvalid)
		return
	}
	if !a.requireHeavyQuota(w, r) {
		return
	}
	job, err := a.Searches.CreateSearch(r.Context(), key, input)
	if err != nil {
		a.reportError(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, renderJob(job))
}

func (a Handler) getSearch(w http.ResponseWriter, r *http.Request) {
	searchID, ok := a.readResourceID(w, r, "search_id")
	if !ok {
		return
	}
	job, err := a.Searches.GetSearch(r.Context(), searchID)
	if err != nil {
		a.reportError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, renderJob(job))
}

func (a Handler) listResults(w http.ResponseWriter, r *http.Request) {
	searchID, ok := a.readResourceID(w, r, "search_id")
	if !ok {
		return
	}
	page, err := decodeResultPage(r)
	if err != nil {
		a.reportError(w, r, search.ErrInvalid)
		return
	}
	result, err := a.Searches.ListResults(r.Context(), searchID, page)
	if err != nil {
		a.reportError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, a.renderResultWithCK(r.Context(), result))
}

func decodeResultPage(r *http.Request) (model.ResultPage, error) {
	after, err := readQueryNumber(r, "after", 0)
	if err != nil || after < 0 {
		return model.ResultPage{}, search.ErrInvalid
	}
	limit, err := readQueryNumber(r, "limit", defaultResultLimit)
	if err != nil || limit < 1 || limit > maxResultLimit {
		return model.ResultPage{}, search.ErrInvalid
	}
	return model.ResultPage{After: after, Limit: limit}, nil
}

func readQueryNumber(r *http.Request, name string, fallback int) (int, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return fallback, nil
	}
	return strconv.Atoi(value)
}

func (a Handler) checkStock(w http.ResponseWriter, r *http.Request) {
	searchID, ok := a.readResourceID(w, r, "search_id")
	if !ok {
		return
	}
	var request stockRequest
	if err := decodeJSON(r, &request); err != nil {
		a.reportError(w, r, search.ErrInvalid)
		return
	}
	if !a.requireHeavyQuota(w, r) {
		return
	}
	readings, err := a.Searches.CheckOfferStock(r.Context(), searchID, request.Offers)
	if err != nil {
		a.reportError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"offers": renderOfferStockList(readings)})
}

func (a Handler) createCheckoutLinks(w http.ResponseWriter, r *http.Request) {
	searchID, ok := a.readResourceID(w, r, "search_id")
	if !ok {
		return
	}
	var request checkoutRequest
	if err := decodeJSON(r, &request); err != nil {
		a.reportError(w, r, search.ErrInvalid)
		return
	}
	checkouts, err := a.Searches.CheckoutLinks(r.Context(), searchID, buildCartRequestList(request.Items), buildShippingAddressPointer(request.Shipping))
	if err != nil {
		a.reportError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stores": renderStoreCheckoutList(checkouts)})
}

func (a Handler) placeOrder(w http.ResponseWriter, r *http.Request) {
	searchID, ok := a.readResourceID(w, r, "search_id")
	if !ok {
		return
	}
	key, ok := requireIdempotency(w, r)
	if !ok {
		return
	}
	var request orderRequest
	if err := decodeJSON(r, &request); err != nil {
		a.reportError(w, r, search.ErrInvalid)
		return
	}
	order, err := a.Searches.PlaceOrder(r.Context(), searchID, key, buildCartRequestList(request.Items), buildShippingAddress(request.Shipping))
	if err != nil {
		a.reportError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, renderOrder(order))
}

func (a Handler) getOrder(w http.ResponseWriter, r *http.Request) {
	searchID, ok := a.readResourceID(w, r, "search_id")
	if !ok {
		return
	}
	orderID, ok := a.readResourceID(w, r, "order_id")
	if !ok {
		return
	}
	order, err := a.Searches.GetOrder(r.Context(), searchID, orderID)
	if err != nil {
		a.reportError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, renderOrder(order))
}

func (a Handler) linkOrder(w http.ResponseWriter, r *http.Request) {
	searchID, ok := a.readResourceID(w, r, "search_id")
	if !ok {
		return
	}
	key, ok := requireIdempotency(w, r)
	if !ok {
		return
	}
	var request linkRequest
	if err := decodeJSON(r, &request); err != nil {
		a.reportError(w, r, search.ErrInvalid)
		return
	}
	order, err := a.Searches.LinkOrder(r.Context(), searchID, key, buildCartRequestList(request.Items))
	if err != nil {
		a.reportError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, renderOrder(order))
}

func (a Handler) reportOrder(w http.ResponseWriter, r *http.Request) {
	searchID, ok := a.readResourceID(w, r, "search_id")
	if !ok {
		return
	}
	orderID, ok := a.readResourceID(w, r, "order_id")
	if !ok {
		return
	}
	var request reportRequest
	if err := decodeJSON(r, &request); err != nil {
		a.reportError(w, r, search.ErrInvalid)
		return
	}
	order, err := a.Searches.ReportOrder(r.Context(), searchID, orderID, request.StoreOrder)
	if err != nil {
		a.reportError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, renderOrder(order))
}

func (a Handler) cancelSearch(w http.ResponseWriter, r *http.Request) {
	searchID, ok := a.readResourceID(w, r, "search_id")
	if !ok {
		return
	}
	key, ok := requireIdempotency(w, r)
	if !ok {
		return
	}
	job, err := a.Searches.CancelSearch(r.Context(), searchID, key)
	if err != nil {
		a.reportError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, renderJob(job))
}
