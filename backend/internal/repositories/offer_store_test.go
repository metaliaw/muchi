package repositories_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cangrejometralleta/muchi-api/internal/model"
	"github.com/cangrejometralleta/muchi-api/internal/repositories"
	"github.com/cangrejometralleta/muchi-api/internal/search"
)

type memoryRepo[T any] struct {
	items map[string]T
}

func newMemoryRepo[T any]() *memoryRepo[T] {
	return &memoryRepo[T]{items: map[string]T{}}
}

func (r *memoryRepo[T]) Create(_ context.Context, id string, value T) error {
	r.items[id] = value
	return nil
}

func (r *memoryRepo[T]) Get(_ context.Context, id string) (T, error) {
	value, found := r.items[id]
	if !found {
		var zero T
		return zero, repositories.ErrMissing
	}
	return value, nil
}

func (r *memoryRepo[T]) Update(_ context.Context, id string, change func(T) (T, error)) (T, error) {
	value, err := r.Get(context.Background(), id)
	if err != nil {
		return value, err
	}
	changed, err := change(value)
	if err != nil {
		return value, err
	}
	r.items[id] = changed
	return changed, nil
}

func (r *memoryRepo[T]) Save(_ context.Context, id string, value T) error {
	r.items[id] = value
	return nil
}

func (r *memoryRepo[T]) GetMany(_ context.Context, ids []string) ([]repositories.Keyed[T], error) {
	found := make([]repositories.Keyed[T], 0, len(ids))
	for _, id := range ids {
		if value, ok := r.items[id]; ok {
			found = append(found, repositories.Keyed[T]{ID: id, Value: value})
		}
	}
	return found, nil
}

func (r *memoryRepo[T]) SaveMany(_ context.Context, items []repositories.Keyed[T]) error {
	for _, item := range items {
		r.items[item.ID] = item.Value
	}
	return nil
}

func (r *memoryRepo[T]) Delete(_ context.Context, id string) error {
	delete(r.items, id)
	return nil
}

func (r *memoryRepo[T]) List(context.Context, repositories.Query) ([]T, error) {
	return nil, nil
}

type offerDatabase struct {
	offers *memoryRepo[repositories.Snapshot]
	cache  *memoryRepo[repositories.Entry]
}

func (d offerDatabase) Collections() repositories.Collections {
	return repositories.Collections{Offers: d.offers, OfferCache: d.cache}
}

func (offerDatabase) Transact(context.Context, func(context.Context, repositories.Collections) error) error {
	return errors.New("unused")
}

func (offerDatabase) CloseStore() error { return nil }

// TestIndexOffersStoresSnapshotsWithoutCachingQuery Proves partial search
// offers become readable by id while leaving the incomplete query uncached.
func TestIndexOffersStoresSnapshotsWithoutCachingQuery(t *testing.T) {
	offers := newMemoryRepo[repositories.Snapshot]()
	cache := newMemoryRepo[repositories.Entry]()
	store := repositories.NewOfferStore(offerDatabase{offers: offers, cache: cache})

	wanted := model.Offer{ID: "scry:sol-ring", CardName: "Sol Ring", PriceAmount: "1500", PriceCurrency: "CLP"}
	if err := store.IndexOffers(context.Background(), []model.Offer{wanted}, time.Hour); err != nil {
		t.Fatal(err)
	}
	if len(cache.items) != 0 {
		t.Fatalf("offer_cache populated on partial index: %d", len(cache.items))
	}
	got, err := store.GetOffer(context.Background(), wanted.ID)
	if err != nil || got.ID != wanted.ID || got.CardName != wanted.CardName {
		t.Fatalf("GetOffer() = %+v err=%v", got, err)
	}

	if err := store.IndexOffers(context.Background(), []model.Offer{{ID: "scry:expired"}}, -time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetOffer(context.Background(), "scry:expired"); !errors.Is(err, search.ErrNotFound) {
		t.Fatalf("expired offer err=%v, want ErrNotFound", err)
	}
}
