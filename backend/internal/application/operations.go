package application

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/cangrejometralleta/muchi-api/internal/config"
	"github.com/cangrejometralleta/muchi-api/internal/handler"
	"github.com/cangrejometralleta/muchi-api/internal/reconcile"
	"github.com/cangrejometralleta/muchi-api/internal/search"
	"github.com/cangrejometralleta/muchi-api/internal/stores/commerce"
)

var ErrDispatcherMissing = errors.New("sweep needs a task queue")

// ErrCKPricesMissing says the Card Kingdom refresh has no source or no place to keep the table.
var ErrCKPricesMissing = errors.New("ck-prices needs a source and a snapshot")

// ErrCKTableEmpty refuses to replace the snapshot with nothing: an empty
// download is a broken download, not a Card Kingdom with no prices.
var ErrCKTableEmpty = errors.New("downloaded Card Kingdom table is empty")

// Operations Is the application surface shared by HTTP, task and command hosts.
type Operations struct {
	API      http.Handler
	worker   search.Worker
	sweeper  reconcile.Sweeper
	releaser reconcile.Releaser
	ckSource CKSource
	ckStore  CKSnapshot
}

func BuildOperations(runtime Runtime, settings config.Config, logger *slog.Logger) Operations {
	api := handler.Handler{
		Searches: runtime.Service, Health: runtime.Vault, Token: settings.APIToken,
		AdminToken: settings.AdminToken, Logger: logger, SupportedGames: runtime.SupportedGames, Stores: runtime.Stores,
		Inventories: runtime.Inventories, OrderWebhook: commerce.OrderWebhook{},
		HealthCheckTimeout: settings.HealthCheckTimeout,
		CKPrices:           runtime.CKPrices,
		OrderWebhookSecret: settings.OrderWebhookSecret,
		SpikeArrest:        handler.NewDefaultSpikeArrest(),
	}
	return Operations{
		API: api.BuildHandler(), worker: BuildSearchWorker(runtime, settings),
		sweeper:  reconcile.Sweeper{Items: runtime.Vault, Queue: runtime.Queue, Logger: logger, MaxWakes: settings.SweepMaxWakes},
		ckSource: runtime.CKSource, ckStore: runtime.CKPrices,
		releaser: reconcile.Releaser{Orders: runtime.Vault, Logger: logger, MaxAge: settings.OrderPendingTTL, MaxReleases: settings.OrderReleaseMaxWakes},
	}
}

func (o Operations) ProcessSearch(ctx context.Context, owner string) error {
	worker := o.worker
	if owner != "" {
		worker.Owner = owner
	}
	return worker.ProcessNext(ctx)
}

func (o Operations) WorkSearches(ctx context.Context) error {
	return o.worker.RunWorker(ctx)
}

func (o Operations) SweepQueue(ctx context.Context) (int, error) {
	if o.sweeper.Queue == nil {
		return 0, ErrDispatcherMissing
	}
	return o.sweeper.SweepQueue(ctx)
}

// RefreshCKPrices Downloads today's Card Kingdom table and replaces the stored
// snapshot with it, answering how many prints it holds. Any failure leaves the
// previous snapshot in place.
func (o Operations) RefreshCKPrices(ctx context.Context) (int, error) {
	if o.ckSource == nil || o.ckStore == nil {
		return 0, ErrCKPricesMissing
	}
	table, date, err := o.ckSource.FetchCKTable(ctx)
	if err != nil {
		return 0, err
	}
	if len(table) == 0 {
		return 0, ErrCKTableEmpty
	}
	if err := o.ckStore.Replace(ctx, table, date); err != nil {
		return 0, err
	}
	return len(table), nil
}

func (o Operations) ReleaseOrders(ctx context.Context) (int, error) {
	return o.releaser.ReleaseOrders(ctx)
}
