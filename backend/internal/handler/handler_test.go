package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cangrejometralleta/muchi-api/internal/model"
	"github.com/cangrejometralleta/muchi-api/internal/search"
	"github.com/cangrejometralleta/muchi-api/internal/stores/commerce"
	"github.com/cangrejometralleta/muchi-api/internal/stores/directory"
)

type fakeStore struct {
	job   model.Job
	page  model.ResultPage
	items []model.Item
}

type fakeMetadata struct{}

func (fakeMetadata) CardMetadata(_ context.Context, request model.CardMetadataRequest) (model.CardMetadata, error) {
	return model.CardMetadata{Name: request.Name, Image: "https://images.example/pikachu.jpg"}, nil
}

func (fakeMetadata) Autocomplete(_ context.Context, name, _ string) ([]string, error) {
	return []string{name, name + " VMAX"}, nil
}

func (s *fakeStore) CreateSearch(_ context.Context, _, _ string, input model.CreateInput) (model.Job, error) {
	s.job = model.Job{ID: "search_one", Status: model.JobQueued, Total: len(input.Cards), CreatedAt: time.Now(), UpdatedAt: time.Now()}
	return s.job, nil
}
func (s *fakeStore) GetSearch(context.Context, string) (model.Job, error) { return s.job, nil }
func (s *fakeStore) ListResults(_ context.Context, _ string, page model.ResultPage) (model.Result, error) {
	s.page = page
	items := s.items
	if items == nil {
		items = []model.Item{}
	}
	return model.Result{SearchID: s.job.ID, Items: items, Cursor: page.After}, nil
}
func (s *fakeStore) CancelSearch(context.Context, string, string, string) (model.Job, error) {
	s.job.Status = model.JobCancelled
	return s.job, nil
}
func (*fakeStore) ClaimSearchItem(context.Context, string, time.Duration) (model.Item, error) {
	return model.Item{}, search.ErrNotFound
}
func (*fakeStore) RenewItemLease(context.Context, string, string, time.Duration) error { return nil }
func (*fakeStore) CompleteSearchItem(context.Context, model.Item, []model.Offer) error { return nil }
func (*fakeStore) CheckHealth(context.Context) error                                   { return nil }
func (*fakeStore) ListSourceHealth(context.Context) ([]model.SourceHealth, error)      { return nil, nil }

func TestCreateSearch(t *testing.T) {
	store := &fakeStore{}
	handler := Handler{Searches: search.Service{
		SearchService: search.SearchService{
			MaxCards:    500,
			MaxQuantity: 99,
		},
	}.WithRepository(store), Health: store, Token: "secret"}
	body := `{"game":"magic","cards":[{"name":"Sol Ring","quantity":1}],"options":{"verify_stock":true}}`
	request := httptest.NewRequest(http.MethodPost, "/v1/searches", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer secret")
	request.Header.Set("Idempotency-Key", "request-one")
	response := httptest.NewRecorder()
	handler.BuildHandler().ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("POST /v1/searches status = %d body=%s", response.Code, response.Body.String())
	}
	var job model.Job
	if err := json.NewDecoder(response.Body).Decode(&job); err != nil || job.ID != "search_one" {
		t.Fatalf("POST /v1/searches job=%#v err=%v", job, err)
	}
}

func TestDecodeSearchDefaultsToMagic(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/v1/searches", strings.NewReader(`{"cards":[{"name":"Sol Ring","quantity":1}]}`))

	input, err := decodeSearch(request)

	if err != nil || input.Game != model.GameMagic {
		t.Fatalf("decodeSearch() game=%q err=%v", input.Game, err)
	}
}

func TestDecodeSearchKeepsExplicitGame(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/v1/searches", strings.NewReader(`{"game":"pokemon","cards":[{"name":"Pikachu","quantity":1}]}`))

	input, err := decodeSearch(request)

	if err != nil || input.Game != model.GamePokemon {
		t.Fatalf("decodeSearch() game=%q err=%v", input.Game, err)
	}
}

func TestDecodeSearchPromotesHTTPBody(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/v1/searches", strings.NewReader(`{"game":"magic","cards":[{"name":"Sol Ring","quantity":2}],"options":{"verify_stock":true,"match":"includes","kind":"single"}}`))

	input, err := decodeSearch(request)

	if err != nil || input.Game != model.GameMagic || len(input.Cards) != 1 ||
		input.Cards[0].Name != "Sol Ring" || input.Cards[0].Quantity != 2 ||
		!input.Options.VerifyStock || input.Options.Match != model.MatchIncludes ||
		input.Options.Kind != model.KindSingle {
		t.Fatalf("decoded input=%+v err=%v", input, err)
	}
}

func TestDecodeSearchRejectsUnknownHTTPMode(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/v1/searches", strings.NewReader(`{"cards":[{"name":"Sol Ring","quantity":1}],"options":{"match":"approximate"}}`))

	if _, err := decodeSearch(request); !errors.Is(err, search.ErrInvalid) {
		t.Fatalf("decodeSearch() error=%v", err)
	}
}

func TestRequireHeaders(t *testing.T) {
	store := &fakeStore{}
	handler := Handler{Searches: search.Service{
		SearchService: search.SearchService{
			MaxCards:    500,
			MaxQuantity: 99,
		},
	}.WithRepository(store), Health: store, Token: "secret"}
	request := httptest.NewRequest(http.MethodPost, "/v1/searches", strings.NewReader(`{}`))
	response := httptest.NewRecorder()
	handler.BuildHandler().ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d", response.Code)
	}
	request = httptest.NewRequest(http.MethodPost, "/v1/searches", strings.NewReader(`{}`))
	request.Header.Set("Authorization", "Bearer secret")
	response = httptest.NewRecorder()
	handler.BuildHandler().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("missing idempotency status = %d", response.Code)
	}
}

func gamesHandler() Handler {
	return Handler{
		Token: "secret",
		SupportedGames: []model.GameSupport{
			{Key: "magic", Name: "Magic: The Gathering", Singles: true, Sealed: true},
			{Key: "mitos-y-leyendas", Name: "Mitos y Leyendas", Singles: true},
			{Key: "sellado", Name: "Solo Cajas", Sealed: true},
		},
	}
}

func askGames(t *testing.T, query string) string {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/v1/supported-games"+query, nil)
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()
	gamesHandler().BuildHandler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("GET /v1/supported-games%s status=%d", query, response.Code)
	}
	return response.Body.String()
}

func TestListSupportedGames(t *testing.T) {
	body := askGames(t, "")

	wanted := `{"games":[{"reference_key":"magic","name":"Magic: The Gathering","singles":true,"sealed":true},` +
		`{"reference_key":"mitos-y-leyendas","name":"Mitos y Leyendas","singles":true,"sealed":false},` +
		`{"reference_key":"sellado","name":"Solo Cajas","singles":false,"sealed":true}]}` + "\n"
	if body != wanted {
		t.Fatalf("body=%s", body)
	}
}

// Un Selector de Cajas Dibuja solo los Juegos que Tienen Cajas: Ofrecer el
// resto Prometería una Búsqueda que Contesta vacía se Pregunte como se Pregunte.
func TestListSupportedGamesByKind(t *testing.T) {
	if body := askGames(t, "?kind=sealed"); strings.Contains(body, "mitos-y-leyendas") {
		t.Fatalf("a singles-only game answered a sealed question: %s", body)
	}
	if body := askGames(t, "?kind=single"); strings.Contains(body, "Solo Cajas") {
		t.Fatalf("a sealed-only game answered a card question: %s", body)
	}
}

func TestListSupportedGamesRefusesAnUnknownKind(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/v1/supported-games?kind=barajas", nil)
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()

	gamesHandler().BuildHandler().ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", response.Code)
	}
}

func TestGetCardMetadataUsesSelectedGame(t *testing.T) {
	handler := Handler{
		Searches: search.Service{CardService: search.CardService{
			Metadata: map[model.Game]search.MetadataProvider{model.GamePokemon: fakeMetadata{}},
		}},
		Token: "secret",
	}
	request := httptest.NewRequest(http.MethodGet, "/v1/cards/metadata?game=pokemon&name=Pikachu", nil)
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()

	handler.BuildHandler().ServeHTTP(response, request)

	if response.Code != http.StatusOK || response.Body.String() != `{"name":"Pikachu","image":"https://images.example/pikachu.jpg"}`+"\n" {
		t.Fatalf("GET /v1/cards/metadata status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestAutocompleteCardsUsesSelectedGame(t *testing.T) {
	handler := Handler{
		Searches: search.Service{CardService: search.CardService{
			Autocomplete: map[model.Game]search.AutocompleteProvider{model.GamePokemon: fakeMetadata{}},
		}},
		Token: "secret",
	}
	request := httptest.NewRequest(http.MethodGet, "/v1/cards/autocomplete?game=pokemon&name=Pikachu", nil)
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()

	handler.BuildHandler().ServeHTTP(response, request)

	if response.Code != http.StatusOK || response.Body.String() != `{"suggestions":["Pikachu","Pikachu VMAX"]}`+"\n" {
		t.Fatalf("GET /v1/cards/autocomplete status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestAutocompleteCardsRefusesALanguageTheGameDoesNotDeclare(t *testing.T) {
	handler := Handler{
		Searches: search.Service{CardService: search.CardService{
			Autocomplete: map[model.Game]search.AutocompleteProvider{model.GameMagic: fakeMetadata{}},
			Languages:    map[model.Game][]string{model.GameMagic: {"es", "en"}},
		}},
		Token: "secret",
	}
	request := httptest.NewRequest(http.MethodGet, "/v1/cards/autocomplete?game=magic&name=Sol&language=ja", nil)
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()

	handler.BuildHandler().ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "Language is not supported for this game") {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestSupportedGamesCarryTheirLanguages(t *testing.T) {
	handler := Handler{
		Token: "secret",
		SupportedGames: []model.GameSupport{{
			Key: "magic", Name: "Magic: The Gathering", Singles: true,
			Languages: []model.Language{{Code: "es", Label: "Español", Example: "Anillo solar"}},
		}},
	}
	request := httptest.NewRequest(http.MethodGet, "/v1/supported-games", nil)
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()

	handler.BuildHandler().ServeHTTP(response, request)

	wanted := `{"games":[{"reference_key":"magic","name":"Magic: The Gathering","singles":true,"sealed":false,` +
		`"languages":[{"code":"es","label":"Español","example":"Anillo solar"}]}]}` + "\n"
	if response.Body.String() != wanted {
		t.Fatalf("body=%s", response.Body.String())
	}
}

type fakeNames struct{ failure error }

func (f fakeNames) CanonicalName(_ context.Context, name, _ string) (string, error) {
	if f.failure != nil {
		return "", f.failure
	}
	return "Sol Ring", nil
}

func askCanonicalName(t *testing.T, names search.NameProvider, query string) *httptest.ResponseRecorder {
	t.Helper()
	handler := Handler{
		Searches: search.Service{CardService: search.CardService{
			Names:     map[model.Game]search.NameProvider{model.GameMagic: names},
			Languages: map[model.Game][]string{model.GameMagic: {"es", "en"}},
		}},
		Token: "secret",
	}
	request := httptest.NewRequest(http.MethodGet, "/v1/cards/canonical-name"+query, nil)
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()
	handler.BuildHandler().ServeHTTP(response, request)
	return response
}

func TestCanonicalNameAnswersTheNameTheShopsIndex(t *testing.T) {
	response := askCanonicalName(t, fakeNames{}, "?name=Anillo+Solar&language=es")

	if response.Code != http.StatusOK || response.Body.String() != `{"canonical_name":"Sol Ring"}`+"\n" {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestCanonicalNameAnswersNotFoundForAnUnknownCard(t *testing.T) {
	response := askCanonicalName(t, fakeNames{model.ErrCardNotFound}, "?name=zzzz")

	if response.Code != http.StatusNotFound || !strings.Contains(response.Body.String(), "Card was not found") {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestCanonicalNameRefusesALanguageTheGameDoesNotDeclare(t *testing.T) {
	response := askCanonicalName(t, fakeNames{}, "?name=Sol+Ring&language=ja")

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestListResultPage(t *testing.T) {
	store := &fakeStore{job: model.Job{ID: "search_one"}}
	handler := Handler{Searches: search.Service{}.WithRepository(store), Token: "secret"}
	request := httptest.NewRequest(http.MethodGet, "/v1/searches/search_one/results?after=12&limit=25", nil)
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()
	handler.BuildHandler().ServeHTTP(response, request)
	if response.Code != http.StatusOK || store.page != (model.ResultPage{After: 12, Limit: 25}) {
		t.Fatalf("result page=%#v status=%d body=%s", store.page, response.Code, response.Body.String())
	}
}

func TestRejectResultPage(t *testing.T) {
	store := &fakeStore{}
	handler := Handler{Searches: search.Service{}.WithRepository(store), Token: "secret"}
	request := httptest.NewRequest(http.MethodGet, "/v1/searches/search_one/results?after=-1&limit=101", nil)
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()
	handler.BuildHandler().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid result page status=%d body=%s", response.Code, response.Body.String())
	}
}

// TestARetiredOptionIsRefused Covers the Contract, not just the Code: the
// Decoder Refuses Unknown Fields, so a Client still Sending `stores_only`
// Learns it in the Answer instead of Believing it was Honoured.
func TestARetiredOptionIsRefused(t *testing.T) {
	body := `{"game":"magic","cards":[{"name":"Sol Ring","quantity":1}],"options":{"verify_stock":true,"stores_only":true}}`
	store := &fakeStore{}
	handler := Handler{Searches: search.Service{
		SearchService: search.SearchService{
			MaxCards:    500,
			MaxQuantity: 99,
		},
	}.WithRepository(store), Health: store, Token: "secret"}
	request := httptest.NewRequest(http.MethodPost, "/v1/searches", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer secret")
	request.Header.Set("Idempotency-Key", "retired-option")
	response := httptest.NewRecorder()
	handler.BuildHandler().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("POST /v1/searches status = %d, want 400", response.Code)
	}
}

// stockStore Answers one Page with two Offers, one of each Price.
type stockStore struct{ fakeStore }

func (s *stockStore) ListResults(context.Context, string, model.ResultPage) (model.Result, error) {
	return model.Result{SearchID: "search_one", Items: []model.Item{{ID: "item-1", Offers: []model.Offer{
		{ID: "cheap", URL: "https://store.test/cheap", PriceAmount: "1000"},
		{ID: "dear", URL: "https://store.test/dear", PriceAmount: "2000"},
	}}}}, nil
}

// countingStock Answers Sold Out for the cheap Offer and counts its Visits.
type countingStock struct{ visits []string }

func (c *countingStock) CheckStock(_ context.Context, item model.Offer) (model.StockReading, error) {
	c.visits = append(c.visits, item.ID)
	if item.ID == "cheap" {
		return model.CountStock("unavailable", 0), nil
	}
	return model.CountStock("available", 3), nil
}

func askStock(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	store := &stockStore{}
	handler := Handler{Searches: search.Service{
		StockService: search.StockService{
			Stocks: &countingStock{},
		},
	}.WithRepository(store), Token: "secret"}
	request := httptest.NewRequest(http.MethodPost, "/v1/searches/search_one/stock", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer secret")
	recorder := httptest.NewRecorder()
	handler.BuildHandler().ServeHTTP(recorder, request)
	return recorder
}

// TestCheckStockAnswersEachOfferAsked Spells the Contract the Caller Reads: one
// Reading per Offer, in the Order Asked, and a Count when the Store Kept one.
func TestCheckStockAnswersEachOfferAsked(t *testing.T) {
	recorder := askStock(t, `{"offers":["cheap","dear"]}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	var reply struct {
		Offers []offerStockDTO `json:"offers"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	if len(reply.Offers) != 2 || reply.Offers[0].ID != "cheap" || reply.Offers[1].ID != "dear" {
		t.Fatalf("offers = %+v", reply.Offers)
	}
	if reply.Offers[0].Status != "unavailable" || reply.Offers[0].Quantity == nil || *reply.Offers[0].Quantity != 0 {
		t.Fatalf("the sold out offer = %+v", reply.Offers[0])
	}
	if reply.Offers[1].Status != "available" || reply.Offers[1].Quantity == nil || *reply.Offers[1].Quantity != 3 {
		t.Fatalf("the stocked offer = %+v", reply.Offers[1])
	}
}

// TestCheckStockRefusesAnOfferOutsideTheSearch Keeps this Route from Becoming a
// Proxy: only an Offer this Search Found can be Asked about.
func TestCheckStockRefusesAnOfferOutsideTheSearch(t *testing.T) {
	if recorder := askStock(t, `{"offers":["https://evil.test/anything"]}`); recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d", recorder.Code)
	}
}

// TestCheckStockRefusesAnEmptyList Answers nothing to ask with a Refusal, not
// with an empty Success that Reads like a finished Check.
func TestCheckStockRefusesAnEmptyList(t *testing.T) {
	if recorder := askStock(t, `{"offers":[]}`); recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", recorder.Code)
	}
}

// fallenSource Fails the Way a Store Down Fails: it Names itself and Says why.
type fallenSource struct{ name string }

func (f fallenSource) FindOffers(context.Context, model.CardQuery) ([]model.Offer, error) {
	return nil, errors.New("source returned HTTP 503")
}
func (f fallenSource) SourceName() string { return f.name }

// TestEverySourceFallingIsAnAnswerNotAFailure Covers the Reply a Caller Gets
// when nothing Answered. The Faults Name who Fell; a 500 Threw them away and
// Left the Caller with a blank Failure it could do nothing about.
func TestEverySourceFallingIsAnAnswerNotAFailure(t *testing.T) {
	store := &fakeStore{}
	service := search.Service{
		OfferService: search.OfferService{
			SourcesByGame: map[model.Game][]search.OfferSource{
				model.GameMagic: {fallenSource{name: "lacripta.cl"}},
			},
		},
	}.WithRepository(store)
	handler := Handler{Searches: service, Health: store, Token: "secret"}
	request := httptest.NewRequest(http.MethodGet,
		"/v1/cards/offers?game=magic&name=Play+Booster&kind=sealed", nil)
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()

	handler.BuildHandler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
	// El Cuerpo se Mira crudo: `offers` debe Llegar como Arreglo vacío, nunca
	// como `null`. Decodificado, uno y otro se Ven iguales.
	if strings.Contains(response.Body.String(), `"offers":null`) {
		t.Errorf("offers = null, want an empty array: %s", response.Body.String())
	}
	var reply struct {
		Offers []offerDTO       `json:"offers"`
		Faults []sourceFaultDTO `json:"faults"`
	}
	if err := json.NewDecoder(response.Body).Decode(&reply); err != nil {
		t.Fatal(err)
	}
	if len(reply.Offers) != 0 {
		t.Errorf("offers = %d, want none", len(reply.Offers))
	}
	if len(reply.Faults) != 1 || reply.Faults[0].Source != "lacripta.cl" {
		t.Errorf("faults = %#v", reply.Faults)
	}
}

type fakeShelf struct {
	store, list string
	err         error
}

func (s *fakeShelf) RefreshStoreLists(_ context.Context, store, list string) (int, error) {
	s.store, s.list = store, list
	if s.err != nil {
		return 0, s.err
	}
	return 2, nil
}

func refreshInventory(handler Handler, target string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, target, nil)
	request.Header.Set("Authorization", "Bearer admin-secret")
	response := httptest.NewRecorder()
	handler.BuildHandler().ServeHTTP(response, request)
	return response
}

func TestRefreshStoreInventory(t *testing.T) {
	shelf := &fakeShelf{}
	response := refreshInventory(Handler{Token: "secret", AdminToken: "admin-secret", Inventories: shelf}, "/v1/stores/el-wombat-rabioso-tcg/inventory/refresh?list=Negro")

	if response.Code != http.StatusOK || response.Body.String() != `{"store_id":"el-wombat-rabioso-tcg","list":"Negro","refreshed":2}`+"\n" {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	if shelf.store != "el-wombat-rabioso-tcg" || shelf.list != "Negro" {
		t.Fatalf("store=%s list=%s", shelf.store, shelf.list)
	}
}

func TestRefreshUnknownStoreAnswersNotFound(t *testing.T) {
	shelf := &fakeShelf{err: model.ErrNoList}
	response := refreshInventory(Handler{Token: "secret", AdminToken: "admin-secret", Inventories: shelf}, "/v1/stores/la-cripta/inventory/refresh")

	if response.Code != http.StatusNotFound {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestRefreshStoreInventoryRejectsOrdinaryCallerToken(t *testing.T) {
	shelf := &fakeShelf{}
	request := httptest.NewRequest(http.MethodPost, "/v1/stores/la-cripta/inventory/refresh", nil)
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()

	Handler{Token: "secret", AdminToken: "admin-secret", Inventories: shelf}.BuildHandler().ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized || shelf.store != "" {
		t.Fatalf("status=%d store=%q body=%s", response.Code, shelf.store, response.Body.String())
	}
}

// checkoutStore Answers Offers from a Shopify Store, a Store without a Cart
// Link, and a Second Unit of the same Shopify Variant.
type checkoutStore struct{ fakeStore }

func (s *checkoutStore) ListResults(context.Context, string, model.ResultPage) (model.Result, error) {
	return model.Result{SearchID: "search_one", Items: []model.Item{{ID: "item-1", Offers: []model.Offer{
		{ID: "ring", Store: "Shop", URL: "https://shop.test/products/sol-ring?variant=11", Source: "shop.test"},
		{ID: "bolt", Store: "Shop", URL: "https://shop.test/products/bolt", VariantID: "22", Source: "shop.test"},
		{ID: "woo", Store: "Woo", URL: "https://woo.test/producto/sol-ring", VariantID: "7", Source: "woo.test"},
	}}}}, nil
}

func askCheckout(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	links := commerce.Shops{Config: directory.Config{Stores: map[string]directory.StoreConfig{
		"shop.test": {Platform: "shopify", Enabled: true},
		"woo.test":  {Platform: "woocommerce", Enabled: true},
	}}}
	handler := Handler{Searches: search.Service{
		CheckoutService: search.CheckoutService{
			Checkouts: links,
		},
	}.WithRepository(&checkoutStore{}), Token: "secret"}
	request := httptest.NewRequest(http.MethodPost, "/v1/searches/search_one/checkout", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer secret")
	recorder := httptest.NewRecorder()
	handler.BuildHandler().ServeHTTP(recorder, request)
	return recorder
}

// TestCheckoutLinksGroupsLinesByStore Spells the Contract: one Entry per Store
// in the Order first Asked, a Cart Link where the Platform has one, and the
// Product Pages everywhere else. A single WooCommerce Line gets its own
// `add-to-cart` Link; a second one would not.
func TestCheckoutLinksGroupsLinesByStore(t *testing.T) {
	recorder := askCheckout(t, `{"items":[{"offer_id":"ring","quantity":2},{"offer_id":"woo","quantity":1},{"offer_id":"bolt","quantity":4}]}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", recorder.Code, recorder.Body)
	}
	var reply struct {
		Stores []storeCheckoutDTO `json:"stores"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	if len(reply.Stores) != 2 {
		t.Fatalf("stores = %+v", reply.Stores)
	}
	shop, woo := reply.Stores[0], reply.Stores[1]
	if shop.Domain != "shop.test" || shop.Mode != "cart" || shop.URL != "https://shop.test/cart/11:2,22:4" || len(shop.Lines) != 2 {
		t.Fatalf("shop = %+v", shop)
	}
	if woo.Mode != "cart" || woo.URL != "https://woo.test/?add-to-cart=7&quantity=1" || woo.Lines[0].URL != "https://woo.test/producto/sol-ring" {
		t.Fatalf("woo = %+v", woo)
	}
}

// TestCheckoutLinksRefusesUnknownOffersAndBadQuantities Keeps the Route from
// Linking a URL of the Caller's Choosing or an Absurd Cart.
func TestCheckoutLinksRefusesUnknownOffersAndBadQuantities(t *testing.T) {
	if recorder := askCheckout(t, `{"items":[{"offer_id":"https://evil.test/x","quantity":1}]}`); recorder.Code != http.StatusNotFound {
		t.Fatalf("unknown offer status = %d", recorder.Code)
	}
	for _, body := range []string{`{"items":[]}`, `{"items":[{"offer_id":"ring","quantity":0}]}`, `{"items":[{"offer_id":"ring","quantity":100}]}`} {
		if recorder := askCheckout(t, body); recorder.Code != http.StatusBadRequest {
			t.Fatalf("%s status = %d", body, recorder.Code)
		}
	}
}

// fixedQuoter Prices every Store but the Shopify one, which it cannot Ask.
type fixedQuoter struct{ address model.ShippingAddress }

func (q *fixedQuoter) QuoteCart(_ context.Context, domain string, lines []model.CartLine, address model.ShippingAddress) (model.CartQuote, error) {
	q.address = address
	if domain != "woo.test" {
		return model.CartQuote{}, model.ErrNoQuote
	}
	return model.CartQuote{Currency: "CLP", Total: "7990", Lines: []model.QuoteLine{{OfferID: lines[0].Offer.ID, Quantity: lines[0].Quantity}}}, nil
}

// TestCheckoutLinksQuotesStoresWhenAskedWithAnAddress Keeps the Quote Optional:
// only an Address Asks the Stores, and a Store that cannot be Asked Stays Silent.
func TestCheckoutLinksQuotesStoresWhenAskedWithAnAddress(t *testing.T) {
	quoter := &fixedQuoter{}
	handler := Handler{Searches: search.Service{
		CheckoutService: search.CheckoutService{
			Quotes: quoter,
		},
	}.WithRepository(&checkoutStore{}), Token: "secret"}
	body := `{"items":[{"offer_id":"ring","quantity":1},{"offer_id":"woo","quantity":2}],"shipping":{"country":"CL","region":"CL-RM","city":"Santiago"}}`
	request := httptest.NewRequest(http.MethodPost, "/v1/searches/search_one/checkout", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer secret")
	recorder := httptest.NewRecorder()
	handler.BuildHandler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", recorder.Code, recorder.Body)
	}
	var reply struct {
		Stores []storeCheckoutDTO `json:"stores"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Stores[0].Quote != nil || reply.Stores[0].QuoteError != "" {
		t.Fatalf("shop = %+v", reply.Stores[0])
	}
	if quote := reply.Stores[1].Quote; quote == nil || quote.Total != "7990" || quote.Lines[0].Quantity != 2 {
		t.Fatalf("woo = %+v", reply.Stores[1])
	}
	if quoter.address.Region != "CL-RM" {
		t.Fatalf("address = %+v", quoter.address)
	}
	if recorder := askCheckout(t, `{"items":[{"offer_id":"woo","quantity":1}],"shipping":{"city":"Santiago"}}`); recorder.Code != http.StatusBadRequest {
		t.Fatalf("address without country status = %d", recorder.Code)
	}
}

// fixedOrderer Places one fixed Order for whichever domain it is Asked, and
// Remembers the Lines it Saw.
type fixedOrderer struct{ domain string }

func (o *fixedOrderer) PlaceOrder(_ context.Context, domain string, lines []model.CartLine, _ model.ShippingAddress) (model.Order, error) {
	o.domain = domain
	return model.Order{Store: "Woo", Domain: domain, Status: model.OrderPending, StoreOrder: "501"}, nil
}

// fixedOrderRepository Plays the Idempotency Contract CreateOrder Promises:
// the same Key Answers the same Order, a different Hash Conflicts.
type fixedOrderRepository struct {
	byKey map[string]model.Order
	hash  map[string]string
}

func (r *fixedOrderRepository) CreateOrder(_ context.Context, key, hash string, order model.Order) (model.Order, error) {
	if r.byKey == nil {
		r.byKey, r.hash = map[string]model.Order{}, map[string]string{}
	}
	if existing, found := r.byKey[key]; found {
		if r.hash[key] != hash {
			return model.Order{}, search.ErrConflict
		}
		return existing, nil
	}
	order.ID = "order_one"
	r.byKey[key], r.hash[key] = order, hash
	return order, nil
}
func (r *fixedOrderRepository) GetOrder(_ context.Context, id string) (model.Order, error) {
	for _, order := range r.byKey {
		if order.ID == id {
			return order, nil
		}
	}
	return model.Order{}, model.ErrOrderNotFound
}
func (r *fixedOrderRepository) FindOrderByStoreOrder(context.Context, string, string) (model.Order, error) {
	return model.Order{}, model.ErrOrderNotFound
}
func (r *fixedOrderRepository) ReportOrder(context.Context, string, string) (model.Order, error) {
	return model.Order{}, model.ErrOrderNotFound
}
func (r *fixedOrderRepository) MoveOrderStatus(context.Context, string, model.OrderStatus, model.OrderStatus) (model.Order, error) {
	return model.Order{}, model.ErrOrderNotFound
}

// TestPlaceOrderCreatesOneOrderForOneStore Spells the Contract: every Line
// must Belong to the same Store, the Idempotency Key Guards a doubled Tap,
// and a Store the Orderer Refuses Answers 422.
func TestPlaceOrderCreatesOneOrderForOneStore(t *testing.T) {
	orderer, repository := &fixedOrderer{}, &fixedOrderRepository{}
	handler := Handler{Searches: search.Service{
		OrderService: search.OrderService{
			Orderer: orderer,
			Orders:  repository,
		},
	}.WithRepository(&checkoutStore{}), Token: "secret"}
	place := func(key, body string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/v1/searches/search_one/orders", strings.NewReader(body))
		request.Header.Set("Authorization", "Bearer secret")
		if key != "" {
			request.Header.Set("Idempotency-Key", key)
		}
		recorder := httptest.NewRecorder()
		handler.BuildHandler().ServeHTTP(recorder, request)
		return recorder
	}
	body := `{"items":[{"offer_id":"woo","quantity":1}],"shipping":{"country":"CL"}}`
	first := place("order-key", body)
	if first.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", first.Code, first.Body)
	}
	var reply orderDTO
	if err := json.Unmarshal(first.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	if reply.ID != "order_one" || reply.Domain != "woo.test" || reply.Status != "pending" {
		t.Fatalf("order = %+v", reply)
	}
	// A retried Call with the same Key Answers the same Order.
	if again := place("order-key", body); again.Code != http.StatusCreated || !strings.Contains(again.Body.String(), `"id":"order_one"`) {
		t.Fatalf("retry status = %d body = %s", again.Code, again.Body)
	}
	if missing := place("", body); missing.Code != http.StatusBadRequest {
		t.Fatalf("missing idempotency key status = %d", missing.Code)
	}
	mixed := `{"items":[{"offer_id":"ring","quantity":1},{"offer_id":"woo","quantity":1}],"shipping":{"country":"CL"}}`
	if crossed := place("mixed-key", mixed); crossed.Code != http.StatusBadRequest {
		t.Fatalf("mixed-store order status = %d: %s", crossed.Code, crossed.Body)
	}
}

// TestGetOrderReadsBackOnlyThroughItsOwnSearch Keeps an Order Id from Leaking
// across Searches: the Search that Placed it Reads it, any other Answers 404.
func TestGetOrderReadsBackOnlyThroughItsOwnSearch(t *testing.T) {
	repository := &fixedOrderRepository{byKey: map[string]model.Order{
		"key": {ID: "order_one", SearchID: "search_one", Domain: "woo.test", Status: model.OrderConfirmed},
	}}
	handler := Handler{Searches: search.Service{
		OrderService: search.OrderService{
			Orders: repository,
		},
	}, Token: "secret"}
	read := func(path string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("Authorization", "Bearer secret")
		recorder := httptest.NewRecorder()
		handler.BuildHandler().ServeHTTP(recorder, request)
		return recorder
	}
	found := read("/v1/searches/search_one/orders/order_one")
	if found.Code != http.StatusOK || !strings.Contains(found.Body.String(), `"status":"confirmed"`) {
		t.Fatalf("status = %d body = %s", found.Code, found.Body)
	}
	if other := read("/v1/searches/search_two/orders/order_one"); other.Code != http.StatusNotFound {
		t.Fatalf("other search status = %d", other.Code)
	}
	if missing := read("/v1/searches/search_one/orders/order_nine"); missing.Code != http.StatusNotFound {
		t.Fatalf("missing order status = %d", missing.Code)
	}
}

func TestListStoresCarriesStreetAndCoordinates(t *testing.T) {
	latitude, longitude := -33.4090577, -70.55268
	handler := Handler{Token: "secret", Stores: []model.ListedStore{{
		ID: "www.paytowin.cl", Name: "Pay to Win", Platform: "shopify", Games: []string{"magic"},
		Locations: []model.ListedLocation{{City: "Las Condes", Street: "Av. Apoquindo 7331, Local 111", Latitude: &latitude, Longitude: &longitude}},
	}}}
	request := httptest.NewRequest(http.MethodGet, "/v1/stores", nil)
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()

	handler.BuildHandler().ServeHTTP(response, request)

	wanted := `{"stores":[{"id":"www.paytowin.cl","name":"Pay to Win","platform":"shopify","games":["magic"],` +
		`"locations":[{"city":"Las Condes","street":"Av. Apoquindo 7331, Local 111","latitude":-33.4090577,"longitude":-70.55268}]}]}` + "\n"
	if response.Code != http.StatusOK || response.Body.String() != wanted {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestCardRoutesKeepTheirFailureAnswers(t *testing.T) {
	handler := Handler{
		Searches: search.Service{CardService: search.CardService{
			Metadata:     map[model.Game]search.MetadataProvider{model.GameMagic: fakeMetadata{}},
			Autocomplete: map[model.Game]search.AutocompleteProvider{model.GameMagic: fakeMetadata{}},
		}},
		Token: "secret",
	}
	cases := []struct {
		path    string
		status  int
		message string
	}{
		{"/v1/cards/metadata?game=pokemon&name=Pikachu", http.StatusNotFound, "Card metadata is not supported for this game"},
		{"/v1/cards/autocomplete?game=pokemon&name=Pikachu", http.StatusNotFound, "Card autocomplete is not supported for this game"},
		{"/v1/cards/metadata?name=%20", http.StatusBadRequest, "Card name is required"},
		{"/v1/cards/autocomplete", http.StatusBadRequest, "Card name is required"},
	}
	for _, c := range cases {
		request := httptest.NewRequest(http.MethodGet, c.path, nil)
		request.Header.Set("Authorization", "Bearer secret")
		response := httptest.NewRecorder()

		handler.BuildHandler().ServeHTTP(response, request)

		if response.Code != c.status || !strings.Contains(response.Body.String(), c.message) {
			t.Fatalf("GET %s status=%d body=%s", c.path, response.Code, response.Body.String())
		}
	}
}

func TestInvalidSearchIDReturnsBadRequestBeforeTouchingStore(t *testing.T) {
	h := Handler{Searches: search.Service{SearchService: search.SearchService{Repository: &fakeStore{}}}, Token: "secret"}
	for _, target := range []string{
		"/v1/searches/a%2Fb",
		"/v1/searches/a%2Fb/results",
		"/v1/searches/__reserved__",
		"/v1/searches/%20",
		"/v1/searches/search_1/orders/a%2Fb",
	} {
		request := httptest.NewRequest(http.MethodGet, target, nil)
		request.Header.Set("Authorization", "Bearer secret")
		response := httptest.NewRecorder()

		h.BuildHandler().ServeHTTP(response, request)

		if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), `"code":"invalid_request"`) {
			t.Fatalf("GET %s status=%d body=%s", target, response.Code, response.Body.String())
		}
	}
}

func TestSecurityHeadersAndRequestIDSanitization(t *testing.T) {
	h := Handler{Token: "secret"}
	request := httptest.NewRequest(http.MethodGet, "/v1/supported-games", nil)
	request.Header.Set("Authorization", "Bearer secret")
	request.Header.Set("X-Request-ID", "<script>alert(1)</script>")
	response := httptest.NewRecorder()

	h.BuildHandler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	for header, want := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Cache-Control":          "no-store",
		"Referrer-Policy":        "no-referrer",
	} {
		if got := response.Header().Get(header); got != want {
			t.Fatalf("header %s = %q, want %q", header, got, want)
		}
	}
	gotID := response.Header().Get("X-Request-ID")
	if !strings.HasPrefix(gotID, "req_") || strings.Contains(gotID, "<script>") {
		t.Fatalf("unsafe X-Request-ID reflected: %q", gotID)
	}
}

func TestCardRoutesRejectInjectionPayloadsWithBadRequest(t *testing.T) {
	h := Handler{
		Searches: search.Service{
			CardService: search.CardService{
				Metadata:     map[model.Game]search.MetadataProvider{model.GameMagic: fakeMetadata{}},
				Autocomplete: map[model.Game]search.AutocompleteProvider{model.GameMagic: fakeMetadata{}},
			},
		},
		Token: "secret",
	}
	for _, path := range []string{
		"/v1/cards/metadata?name=%3Cscript%3Ealert(1)%3C%2Fscript%3E",
		"/v1/cards/autocomplete?name=%3Cscript%3Ealert(1)%3C%2Fscript%3E",
		"/v1/cards/offers?name=%3Cimg%20src=x%20onerror=alert(1)%3E",
	} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("Authorization", "Bearer secret")
		response := httptest.NewRecorder()

		h.BuildHandler().ServeHTTP(response, request)

		if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), `"code":"invalid_request"`) {
			t.Fatalf("GET %s status=%d body=%s", path, response.Code, response.Body.String())
		}
	}
}
