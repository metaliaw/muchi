package application

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/cangrejometralleta/muchi-api/internal/config"
	"github.com/cangrejometralleta/muchi-api/internal/model"
	"github.com/cangrejometralleta/muchi-api/internal/reconcile"
	"github.com/cangrejometralleta/muchi-api/internal/search"
	"github.com/cangrejometralleta/muchi-api/internal/sources/fetch"
	"github.com/cangrejometralleta/muchi-api/internal/sources/mtgjson"
	"github.com/cangrejometralleta/muchi-api/internal/stores/commerce"
	"github.com/cangrejometralleta/muchi-api/internal/stores/directory"
	"github.com/cangrejometralleta/muchi-api/internal/stores/moxfield"
)

// ckDownloadTimeout bounds each MTGJSON download; the 15 MB table takes seconds.
const ckDownloadTimeout = 120 * time.Second

// Vault Names every Role the one persistence Object Plays for a Runtime: it
// Keeps the Searches and their Items, Caches the Offers, Places and Moves the
// Orders, Answers for its own Health, Counts the Work that Waits and Paces the
// Traffic toward each Source.
//
// The Roles are Listed apart because they are Independent: the Composition Root
// Joins them in one Object, while the Runtime Exposes only Ports.
type Vault interface {
	search.SearchRepository
	search.OfferCache
	moxfield.InventoryCache
	search.OfferReader
	search.OfferIndexer
	search.HealthStore
	search.OrderRepository
	reconcile.WaitingCounter
	fetch.TrafficGate
	reconcile.Expirer
}

// Dispatcher Carries Work to a Worker that Runs somewhere else, and Adds a Turn
// when a silent one Spent it.
type Dispatcher interface {
	search.TaskQueue
	reconcile.Waker
}

type Runtime struct {
	Service        search.Service
	Vault          Vault
	Queue          Dispatcher
	SupportedGames []model.GameSupport
	Stores         []model.ListedStore
	Inventories    moxfield.Shelf
	// CKSource downloads the daily Card Kingdom table; CKPrices keeps and reads it.
	// Either can be nil: the refresh then answers unavailable and offers carry no
	// Card Kingdom price.
	CKSource CKSource
	CKPrices CKSnapshot
}

// CKSource Downloads the Card Kingdom prices by Scryfall id, and the day they are from.
type CKSource interface {
	FetchCKTable(ctx context.Context) (map[string]model.CKPrices, string, error)
}

// CKSnapshot Keeps the daily Card Kingdom table and answers one price from it.
type CKSnapshot interface {
	Replace(ctx context.Context, table map[string]model.CKPrices, date string) error
	Quote(ctx context.Context, scryfallID, finishKey string) (model.CKQuote, bool, error)
}

// Dependencies Supplies the Ports every host Composes before entering the application.
type Dependencies struct {
	Vault Vault
	Queue Dispatcher
	// CKPrices is the stored Card Kingdom snapshot; nil leaves offers without one.
	CKPrices CKSnapshot
	// CKSource overrides the MTGJSON download, for hosts that need to.
	CKSource CKSource
}

// BuildRuntime Composes the same application with the host's chosen Ports.
func BuildRuntime(config config.Config, logger *slog.Logger, dependencies Dependencies) (Runtime, error) {
	vault := dependencies.Vault
	if vault == nil {
		return Runtime{}, errors.New("runtime needs persistence")
	}
	storeConfig, err := directory.LoadStoreConfig(config.StoresPath, logger)
	if err != nil {
		return Runtime{}, err
	}
	fetcher := buildSourceClient(config, vault, logger)
	shops := commerce.Shops{
		Config: storeConfig, Fetcher: fetcher, Sessions: fetcher,
		BuyerName: config.OrderBuyerName, BuyerEmail: config.OrderBuyerEmail,
	}
	supportedGames := directory.SupportedGames(storeConfig)
	listedStores := directory.ListedStores(storeConfig)
	builder := Builder{Shops: shops, Cache: vault, TTL: config.InventoryCacheTTL, Logger: logger}
	sourcesByGame := builder.SourcesByGame()
	inventories := CollectInventories(sourcesByGame)
	// The Shelf Checks its own Stock: a List has no Product Page to Visit.
	shops.Lists = inventories
	service := search.Service{
		SearchService: search.SearchService{
			MaxCards:    config.MaxCardsPerSearch,
			MaxQuantity: config.MaxQuantityPerCard,
		},
		CardService: search.CardService{
			Metadata:     builder.MetadataProviders(),
			Autocomplete: builder.AutocompleteProviders(),
			Names:        builder.NameProviders(),
			Languages:    gameLanguages(directory.SupportedLanguages(storeConfig)),
		},
		OfferService: search.OfferService{
			Providers:         builder.Providers(),
			PrintsByGame:      builder.PrintLibraries(),
			SetsByGame:        builder.SetLibraries(),
			SourcesByGame:     sourcesByGame,
			Cache:             vault,
			Offers:            vault,
			OfferIndex:        vault,
			CacheNamespace:    search.HashPayload([]any{"search-providers-v9", storeConfig}) + ":",
			CacheTTL:          config.OfferCacheTTL,
			EmptyCacheTTL:     config.OfferCacheEmptyTTL,
			SuspiciousPercent: config.SuspiciousPricePercent,
			StoreLocations:    builder.StoreLocations(),
			SinglesOnly:       builder.SinglesOnly(),
			SealedOnly:        builder.SealedOnly(),
		},
		StockService:    search.StockService{Stocks: shops},
		CheckoutService: search.CheckoutService{Checkouts: shops, Quotes: shops},
		OrderService:    search.OrderService{Orders: vault, Orderer: shops, Checkouts: shops},
	}.WithRepository(vault)
	service.Tasks = dependencies.Queue
	var ckSource CKSource = dependencies.CKSource
	if ckSource == nil {
		ckSource = mtgjson.Client{
			HTTP:           &http.Client{Timeout: ckDownloadTimeout},
			PricesURL:      mtgjson.PricesURL,
			IdentifiersURL: mtgjson.IdentifiersURL,
		}
	}
	return Runtime{
		Service: service, Vault: vault, Queue: dependencies.Queue,
		SupportedGames: supportedGames, Stores: listedStores, Inventories: inventories,
		CKSource: ckSource, CKPrices: dependencies.CKPrices,
	}, nil
}

// gameLanguages Types the Keys the Directory Reads as Text.
func gameLanguages(declared map[string][]string) map[model.Game][]string {
	languages := make(map[model.Game][]string, len(declared))
	for key, codes := range declared {
		languages[model.Game(key)] = codes
	}
	return languages
}

func buildSourceClient(config config.Config, gate fetch.TrafficGate, logger *slog.Logger) fetch.Client {
	return fetch.Client{
		HTTP:         &http.Client{Timeout: config.HTTPTimeout},
		Gate:         gate,
		Logger:       logger,
		UserAgent:    fetch.UserAgent,
		MaxAttempts:  config.SourceMaxAttempts,
		BaseDelay:    config.SourceRetryBaseDelay,
		MaxBodyBytes: config.SourceMaxBodyBytes,
	}
}
