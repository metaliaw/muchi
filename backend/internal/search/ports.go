package search

import (
	"context"
	"time"

	"github.com/cangrejometralleta/muchi-api/internal/model"
)

// TaskQueue Dispatches Card Work through https://cloud.google.com/tasks/docs/reference/rest.
type TaskQueue interface {
	DispatchSearch(context.Context, model.Job) error
}

// Provider Searches one Game through its configured external Catalog.
type Provider interface {
	Search(context.Context, model.CardQuery) ([]model.Offer, error)
	SourceName() string
}

// OfferSource Finds Offers in one directly configured Store.
type OfferSource interface {
	FindOffers(context.Context, model.CardQuery) ([]model.Offer, error)
	// SourceName Lets a Failure Say which Source Failed.
	SourceName() string
}

// MetadataProvider Resolves presentation Metadata without exposing its external Source.
type MetadataProvider interface {
	CardMetadata(context.Context, model.CardMetadataRequest) (model.CardMetadata, error)
}

// AutocompleteProvider Suggests card Names written in one Language.
type AutocompleteProvider interface {
	Autocomplete(context.Context, string, string) ([]string, error)
}

// NameProvider Reads a Card Name Written in any Language as the Canonical one.
// A Name the Catalog does not Know Answers model.ErrCardNotFound.
type NameProvider interface {
	CanonicalName(ctx context.Context, name, language string) (string, error)
}

// PrintLibrary Lists the Printings of a Card, each with its Image.
type PrintLibrary interface {
	CardPrints(context.Context, string) ([]model.CardPrint, error)
}

// SetLibrary Lists the Sets one Game Has Released.
type SetLibrary interface {
	GameSets(context.Context) ([]string, error)
}

// StockChecker Verifies availability using https://schema.org/availability.
type StockChecker interface {
	CheckStock(context.Context, model.Offer) (model.StockReading, error)
}

// CheckoutLinker Builds a URL that Fills one Store's Cart and Opens its Checkout.
type CheckoutLinker interface {
	CheckoutLink(domain string, lines []model.CartLine) (string, bool)
}

// CartQuoter Asks a Store's own Cart what the Lines would Cost with Shipping.
// A Store it cannot Ask Answers offer.ErrNoQuote.
type CartQuoter interface {
	QuoteCart(ctx context.Context, domain string, lines []model.CartLine, address model.ShippingAddress) (model.CartQuote, error)
}

// OrderPlacer Checks a Cart out at the Store it Belongs to, for real. A Store
// that cannot yet Answers model.ErrOrderNotSupported.
type OrderPlacer interface {
	PlaceOrder(ctx context.Context, domain string, lines []model.CartLine, address model.ShippingAddress) (model.Order, error)
}

// OfferCache Reuses Offers under https://www.rfc-editor.org/rfc/rfc9111.html.
type OfferCache interface {
	LoadOffers(context.Context, string) ([]model.Offer, bool, error)
	SaveOffers(context.Context, string, []model.Offer, time.Duration) error
}

// OfferReader Reads the latest Offer Snapshot stored under one stable Offer Id.
type OfferReader interface {
	GetOffer(context.Context, string) (model.Offer, error)
}

// OfferIndexer Stores independent Offer Snapshots so partial Searches stay readable by Id.
type OfferIndexer interface {
	IndexOffers(context.Context, []model.Offer, time.Duration) error
}

// HealthStore Reports health through https://github.com/cangrejometralleta/muchi-api/blob/main/openapi.yaml.
type HealthStore interface {
	CheckHealth(context.Context) error
	ListSourceHealth(context.Context) ([]model.SourceHealth, error)
}
