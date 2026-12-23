package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
	"time"

	"github.com/cangrejometralleta/muchi-api/internal/model"
	"github.com/cangrejometralleta/muchi-api/internal/search"
)

type fakeCK struct {
	quotes   map[string]model.CKQuote
	calls    []string
	preloads [][]string
	err      error
	// hang makes a lookup wait until its context ends, like a Firestore that does not answer.
	hang bool
}

func (f *fakeCK) Preload(_ context.Context, ids []string) error {
	f.preloads = append(f.preloads, ids)
	return nil
}

func (f *fakeCK) Quote(ctx context.Context, scryfallID, finishKey string) (model.CKQuote, bool, error) {
	f.calls = append(f.calls, scryfallID+"/"+finishKey)
	if f.hang {
		<-ctx.Done()
		return model.CKQuote{}, false, ctx.Err()
	}
	if f.err != nil {
		return model.CKQuote{}, false, f.err
	}
	quote, found := f.quotes[scryfallID+"/"+finishKey]
	return quote, found, nil
}

func newFakeCK() *fakeCK {
	return &fakeCK{quotes: map[string]model.CKQuote{
		"sf-1/normal": {USD: "3.99", Date: "2026-12-23"},
		"sf-1/foil":   {USD: "18.99", Date: "2026-12-23"},
	}}
}

type listedSource struct{ items []model.Offer }

func (s listedSource) FindOffers(context.Context, model.CardQuery) ([]model.Offer, error) {
	return append([]model.Offer(nil), s.items...), nil
}
func (listedSource) SourceName() string { return "tienda.cl" }

type singleOfferReader struct{ offer model.Offer }

func (r singleOfferReader) GetOffer(context.Context, string) (model.Offer, error) {
	return r.offer, nil
}

func ckOffer(id, finish, currency string, metadata map[string]string) model.Offer {
	return model.Offer{
		ID: id, CardName: "Sol Ring", Store: "Tienda", URL: "https://tienda.test/" + id,
		PriceAmount: "4000", PriceCurrency: currency, Finish: finish, Source: "tienda.cl",
		StockStatus: "available", Metadata: metadata,
	}
}

func getJSON(t *testing.T, handler Handler, target string, into any) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, target, nil)
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()
	handler.BuildHandler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("GET %s status=%d body=%s", target, response.Code, response.Body)
	}
	if err := json.NewDecoder(response.Body).Decode(into); err != nil {
		t.Fatal(err)
	}
}

func TestCardOffersCarryTheCardKingdomPrice(t *testing.T) {
	ck := newFakeCK()
	moxfield := ckOffer("moxfield", "", "CLP", map[string]string{"scryfall_id": "sf-1", "ck_usd": "2.50"})
	moxfield.Source = "moxfield"
	source := listedSource{items: []model.Offer{
		ckOffer("normal", "", "CLP", map[string]string{"scryfall_id": "sf-1"}),
		ckOffer("foil", "Foil", "CLP", map[string]string{"scryfall_id": "sf-1"}),
		ckOffer("untagged", "", "CLP", map[string]string{}),
		ckOffer("dollars", "", "USD", map[string]string{"scryfall_id": "sf-1"}),
		moxfield,
	}}
	store := &fakeStore{}
	service := search.Service{OfferService: search.OfferService{
		SourcesByGame: map[model.Game][]search.OfferSource{model.GameMagic: {source}},
	}}.WithRepository(store)
	handler := Handler{Searches: service, Health: store, Token: "secret", CKPrices: ck}

	var reply struct {
		Offers []offerDTO `json:"offers"`
	}
	getJSON(t, handler, "/v1/cards/offers?game=magic&name=Sol+Ring", &reply)

	got := map[string]offerDTO{}
	for _, offer := range reply.Offers {
		got[offer.ID] = offer
	}
	if len(got) != 5 {
		t.Fatalf("offers = %d, want 5", len(got))
	}
	for id, want := range map[string][2]string{
		"normal": {"3.99", "2026-12-23"}, "foil": {"18.99", "2026-12-23"},
		"untagged": {"", ""}, "dollars": {"", ""}, "moxfield": {"2.50", ""},
	} {
		if got[id].CKUSD != want[0] || got[id].CKDate != want[1] {
			t.Errorf("offer %s ck_usd=%q ck_date=%q, want %q %q", id, got[id].CKUSD, got[id].CKDate, want[0], want[1])
		}
	}
	sort.Strings(ck.calls)
	if len(ck.calls) != 2 || ck.calls[0] != "sf-1/foil" || ck.calls[1] != "sf-1/normal" {
		t.Errorf("reader calls = %v, want one per finish, none for untagged, USD or Moxfield offers", ck.calls)
	}
}

func TestSearchResultsAndASingleOfferCarryTheCardKingdomPrice(t *testing.T) {
	tagged := ckOffer("one", "", "CLP", map[string]string{"scryfall_id": "sf-1"})
	store := &fakeStore{job: model.Job{ID: "search_one"}, items: []model.Item{{ID: "item", Offers: []model.Offer{tagged}}}}
	service := search.Service{OfferService: search.OfferService{Offers: singleOfferReader{offer: tagged}}}.WithRepository(store)
	handler := Handler{Searches: service, Health: store, Token: "secret", CKPrices: newFakeCK()}

	var results struct {
		Items []struct {
			Offers []offerDTO `json:"offers"`
		} `json:"items"`
	}
	getJSON(t, handler, "/v1/searches/search_one/results", &results)
	if len(results.Items) != 1 || len(results.Items[0].Offers) != 1 || results.Items[0].Offers[0].CKUSD != "3.99" {
		t.Fatalf("results = %+v", results)
	}

	var single offerDTO
	getJSON(t, handler, "/v1/offers/one", &single)
	if single.CKUSD != "3.99" || single.CKDate != "2026-12-23" {
		t.Fatalf("single offer = %+v", single)
	}
}

func TestACardKingdomFailureStillServesTheOffer(t *testing.T) {
	ck := newFakeCK()
	ck.err = errors.New("firestore unavailable")
	store := &fakeStore{}
	service := search.Service{OfferService: search.OfferService{
		SourcesByGame: map[model.Game][]search.OfferSource{model.GameMagic: {listedSource{items: []model.Offer{
			ckOffer("normal", "", "CLP", map[string]string{"scryfall_id": "sf-1"}),
		}}}},
	}}.WithRepository(store)
	var reply struct {
		Offers []offerDTO `json:"offers"`
	}
	getJSON(t, Handler{Searches: service, Health: store, Token: "secret", CKPrices: ck}, "/v1/cards/offers?game=magic&name=Sol+Ring", &reply)
	if len(reply.Offers) != 1 || reply.Offers[0].CKUSD != "" {
		t.Fatalf("offers = %+v", reply.Offers)
	}
}

func TestWithoutAReaderOffersAreServedAsBefore(t *testing.T) {
	store := &fakeStore{}
	service := search.Service{OfferService: search.OfferService{
		SourcesByGame: map[model.Game][]search.OfferSource{model.GameMagic: {listedSource{items: []model.Offer{
			ckOffer("normal", "", "CLP", map[string]string{"scryfall_id": "sf-1"}),
		}}}},
	}}.WithRepository(store)
	var reply struct {
		Offers []offerDTO `json:"offers"`
	}
	getJSON(t, Handler{Searches: service, Health: store, Token: "secret"}, "/v1/cards/offers?game=magic&name=Sol+Ring", &reply)
	if len(reply.Offers) != 1 || reply.Offers[0].CKUSD != "" {
		t.Fatalf("offers = %+v", reply.Offers)
	}
}

// TestTheFinishIsReadLikeThePillIsBuilt A store that writes "No Foil", or that names
// the finish only in its variant or title, must still be compared with the right
// Card Kingdom price: dividing a normal copy by the foil price shows a store dollar
// several times too low, in green.
func TestTheFinishIsReadFromTheFieldTheVariantAndTheTitle(t *testing.T) {
	store := &fakeStore{}
	service := search.Service{OfferService: search.OfferService{
		SourcesByGame: map[model.Game][]search.OfferSource{model.GameMagic: {listedSource{items: []model.Offer{
			ckOffer("nofoil", "No Foil", "CLP", map[string]string{"scryfall_id": "sf-1"}),
			ckOffer("sinfoil", "Sin Foil", "CLP", map[string]string{"scryfall_id": "sf-1"}),
			ckOffer("title", "", "CLP", map[string]string{"scryfall_id": "sf-1", "title": "Sol Ring [C21] Foil"}),
			ckOffer("variant", "", "CLP", map[string]string{"scryfall_id": "sf-1", "variant": "Foil NM Inglés"}),
			ckOffer("plain", "", "CLP", map[string]string{"scryfall_id": "sf-1", "title": "Sol Ring [C21] #263"}),
		}}}},
	}}.WithRepository(store)
	var reply struct {
		Offers []offerDTO `json:"offers"`
	}
	getJSON(t, Handler{Searches: service, Health: store, Token: "secret", CKPrices: newFakeCK()}, "/v1/cards/offers?game=magic&name=Sol+Ring", &reply)
	got := map[string]string{}
	for _, offer := range reply.Offers {
		got[offer.ID] = offer.CKUSD
	}
	want := map[string]string{"nofoil": "3.99", "sinfoil": "3.99", "title": "18.99", "variant": "18.99", "plain": "3.99"}
	for id, usd := range want {
		if got[id] != usd {
			t.Errorf("offer %s ck_usd = %q, want %q", id, got[id], usd)
		}
	}
}

func manyOffersHandler(t *testing.T, ck *fakeCK) Handler {
	t.Helper()
	store := &fakeStore{}
	service := search.Service{OfferService: search.OfferService{
		SourcesByGame: map[model.Game][]search.OfferSource{model.GameMagic: {listedSource{items: []model.Offer{
			ckOffer("a", "", "CLP", map[string]string{"scryfall_id": "sf-1"}),
			ckOffer("b", "Foil", "CLP", map[string]string{"scryfall_id": "sf-1"}),
			ckOffer("c", "", "CLP", map[string]string{"scryfall_id": "sf-2"}),
		}}}},
	}}.WithRepository(store)
	return Handler{Searches: service, Health: store, Token: "secret", CKPrices: ck, CKTimeout: 50 * time.Millisecond}
}

// TestACardKingdomOutageNeverBlocksTheOffers The price is a reference: a lookup that
// does not answer must cost the request a short, fixed wait, and the offers still come.
func TestACardKingdomOutageNeverBlocksTheOffers(t *testing.T) {
	ck := newFakeCK()
	ck.hang = true
	var reply struct {
		Offers []offerDTO `json:"offers"`
	}
	started := time.Now()
	getJSON(t, manyOffersHandler(t, ck), "/v1/cards/offers?game=magic&name=Sol+Ring", &reply)
	if time.Since(started) > time.Second {
		t.Fatalf("the request took %v, want about the 50ms timeout", time.Since(started))
	}
	if len(reply.Offers) != 3 {
		t.Fatalf("offers = %d, want all 3", len(reply.Offers))
	}
	for _, offer := range reply.Offers {
		if offer.CKUSD != "" {
			t.Errorf("offer %s ck_usd = %q, want none", offer.ID, offer.CKUSD)
		}
	}
}

// TestTheFirstFailedLookupStopsTheRest If the store is down, asking again for every
// offer only multiplies the wait.
func TestTheFirstFailedLookupStopsTheRest(t *testing.T) {
	ck := newFakeCK()
	ck.err = errors.New("firestore down")
	var reply struct {
		Offers []offerDTO `json:"offers"`
	}
	getJSON(t, manyOffersHandler(t, ck), "/v1/cards/offers?game=magic&name=Sol+Ring", &reply)
	if len(ck.calls) != 1 {
		t.Fatalf("lookups = %v, want only the first", ck.calls)
	}
	if len(reply.Offers) != 3 {
		t.Fatalf("offers = %d, want all 3", len(reply.Offers))
	}
}

// TestThePricesOfAPageAreWarmedOnce A page of offers over two prints asks the store
// for those two ids in one preload, before the first lookup.
func TestThePricesOfAPageAreWarmedOnce(t *testing.T) {
	ck := newFakeCK()
	var reply struct {
		Offers []offerDTO `json:"offers"`
	}
	getJSON(t, manyOffersHandler(t, ck), "/v1/cards/offers?game=magic&name=Sol+Ring", &reply)
	if len(ck.preloads) != 1 {
		t.Fatalf("preloads = %v, want one", ck.preloads)
	}
	got := append([]string(nil), ck.preloads[0]...)
	sort.Strings(got)
	if len(got) != 2 || got[0] != "sf-1" || got[1] != "sf-2" {
		t.Fatalf("preloaded ids = %v, want sf-1 and sf-2", got)
	}
}
