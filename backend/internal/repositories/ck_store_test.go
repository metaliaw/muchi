package repositories_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/cangrejometralleta/muchi-api/internal/model"
	"github.com/cangrejometralleta/muchi-api/internal/repositories"
)

type countingRepo[T any] struct {
	*memoryRepo[T]
	gets         int
	getManyCalls int
	failSaveMany error
	failGet      error
	// onGet runs inside Get, before it answers; tests use it to hold a read open.
	onGet func(id string)
}

func (r *countingRepo[T]) Get(ctx context.Context, id string) (T, error) {
	r.gets++
	if r.onGet != nil {
		r.onGet(id)
	}
	if r.failGet != nil {
		var none T
		return none, r.failGet
	}
	return r.memoryRepo.Get(ctx, id)
}

func (r *countingRepo[T]) GetMany(ctx context.Context, ids []string) ([]repositories.Keyed[T], error) {
	r.getManyCalls++
	if r.failGet != nil {
		return nil, r.failGet
	}
	return r.memoryRepo.GetMany(ctx, ids)
}

func (r *countingRepo[T]) SaveMany(ctx context.Context, items []repositories.Keyed[T]) error {
	if r.failSaveMany != nil {
		return r.failSaveMany
	}
	return r.memoryRepo.SaveMany(ctx, items)
}

type ckDatabase struct {
	shards *countingRepo[model.CKShard]
	meta   *countingRepo[model.CKMeta]
}

func newCKDatabase() ckDatabase {
	return ckDatabase{
		shards: &countingRepo[model.CKShard]{memoryRepo: newMemoryRepo[model.CKShard]()},
		meta:   &countingRepo[model.CKMeta]{memoryRepo: newMemoryRepo[model.CKMeta]()},
	}
}

func (d ckDatabase) Collections() repositories.Collections {
	return repositories.Collections{CKShards: d.shards, CKMeta: d.meta}
}

func (ckDatabase) Transact(context.Context, func(context.Context, repositories.Collections) error) error {
	return errors.New("unused")
}

func (ckDatabase) CloseStore() error { return nil }

const (
	solRing   = "ab000000-0000-0000-0000-000000000001"
	manaCrypt = "cd000000-0000-0000-0000-000000000002"
)

var today = time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)

func newCKStore(database ckDatabase, now *time.Time) *repositories.CKStore {
	return repositories.NewCKStore(database).WithClock(func() time.Time { return *now })
}

func seeded(t *testing.T, database ckDatabase, now *time.Time, date string) *repositories.CKStore {
	t.Helper()
	store := newCKStore(database, now)
	table := map[string]model.CKPrices{solRing: {Normal: 399, Foil: 1899}, manaCrypt: {Etched: 5000}}
	if err := store.Replace(context.Background(), table, date); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestReplaceSplitsIntoShardsByPrefix(t *testing.T) {
	database, now := newCKDatabase(), today
	seeded(t, database, &now, "2026-12-23")
	if len(database.shards.items) != 256 {
		t.Fatalf("shards = %d, want 256", len(database.shards.items))
	}
	if _, found := database.shards.items["ab"].Prices[solRing]; !found {
		t.Fatalf("shard ab = %+v, want %s", database.shards.items["ab"], solRing)
	}
	if _, found := database.shards.items["cd"].Prices[manaCrypt]; !found {
		t.Fatalf("shard cd = %+v, want %s", database.shards.items["cd"], manaCrypt)
	}
	meta := database.meta.items["latest"]
	if meta.Date != "2026-12-23" || meta.Count != 2 || !meta.RefreshedAt.Equal(today) {
		t.Fatalf("meta = %+v", meta)
	}
}

func TestQuoteReturnsFormattedUSD(t *testing.T) {
	database, now := newCKDatabase(), today
	store := seeded(t, database, &now, "2026-12-23")
	cases := []struct{ id, finish, usd string }{
		{solRing, "normal", "3.99"}, {solRing, "foil", "18.99"}, {manaCrypt, "etched", "50.00"},
	}
	for _, c := range cases {
		quote, found, err := store.Quote(context.Background(), c.id, c.finish)
		if err != nil || !found || quote.USD != c.usd || quote.Date != "2026-12-23" {
			t.Errorf("Quote(%s, %s) = %+v found=%v err=%v, want %s", c.id, c.finish, quote, found, err, c.usd)
		}
	}
}

func TestQuoteMissingFinishOrIDIsNotFound(t *testing.T) {
	database, now := newCKDatabase(), today
	store := seeded(t, database, &now, "2026-12-23")
	for _, c := range []struct{ id, finish string }{
		{solRing, "etched"}, {"ef000000-0000-0000-0000-000000000009", "normal"}, {"", "normal"}, {"a", "normal"},
	} {
		if _, found, err := store.Quote(context.Background(), c.id, c.finish); found || err != nil {
			t.Errorf("Quote(%q, %s) found=%v err=%v, want not found", c.id, c.finish, found, err)
		}
	}
}

func TestQuoteHidesSnapshotOlderThanSevenDays(t *testing.T) {
	database, now := newCKDatabase(), today
	store := seeded(t, database, &now, "2026-12-15")
	if _, found, _ := store.Quote(context.Background(), solRing, "normal"); found {
		t.Fatal("an eight day old snapshot must be hidden")
	}
}

func TestQuoteShowsSnapshotOfYesterdayAndOfExactlySevenDays(t *testing.T) {
	for _, date := range []string{"2026-12-22", "2026-12-16"} {
		database, now := newCKDatabase(), today
		store := seeded(t, database, &now, date)
		quote, found, err := store.Quote(context.Background(), solRing, "normal")
		if err != nil || !found || quote.Date != date {
			t.Errorf("snapshot of %s: quote=%+v found=%v err=%v", date, quote, found, err)
		}
	}
}

func TestQuoteWithoutSnapshotIsNotFound(t *testing.T) {
	database, now := newCKDatabase(), today
	store := newCKStore(database, &now)
	if _, found, err := store.Quote(context.Background(), solRing, "normal"); found || err != nil {
		t.Fatalf("found=%v err=%v, want not found and no error", found, err)
	}
}

func TestQuoteCachesShardInMemory(t *testing.T) {
	database, now := newCKDatabase(), today
	store := seeded(t, database, &now, "2026-12-23")
	database.shards.gets = 0
	for range 3 {
		if _, found, _ := store.Quote(context.Background(), solRing, "normal"); !found {
			t.Fatal("expected a quote")
		}
	}
	if database.shards.gets != 1 {
		t.Fatalf("shard reads = %d, want 1", database.shards.gets)
	}
	now = now.Add(2 * time.Hour)
	if _, found, _ := store.Quote(context.Background(), solRing, "normal"); !found || database.shards.gets != 2 {
		t.Fatalf("after the cache lapsed: found=%v reads=%d, want 2", found, database.shards.gets)
	}
}

func TestReplaceFailureKeepsPreviousSnapshot(t *testing.T) {
	database, now := newCKDatabase(), today
	store := seeded(t, database, &now, "2026-12-22")
	database.shards.failSaveMany = errors.New("write failed")
	err := store.Replace(context.Background(), map[string]model.CKPrices{solRing: {Normal: 1}}, "2026-12-23")
	if err == nil {
		t.Fatal("a failed write must return its error")
	}
	if database.meta.items["latest"].Date != "2026-12-22" {
		t.Fatalf("meta moved to %q despite the failure", database.meta.items["latest"].Date)
	}
	quote, found, _ := store.Quote(context.Background(), solRing, "normal")
	if !found || quote.USD != "3.99" {
		t.Fatalf("previous snapshot lost: %+v found=%v", quote, found)
	}
}

// TestQuoteRemembersAFailureForAWhile A Firestore that is down must cost one failed
// read per half minute, not one per offer, or every request waits on every offer.
func TestQuoteRemembersAFailureForAWhile(t *testing.T) {
	database, now := newCKDatabase(), today
	store := seeded(t, database, &now, "2026-12-23")
	// A fresh store has an empty cache, so the reads below go to the repository.
	store = newCKStore(database, &now)
	database.meta.failGet = errors.New("firestore down")
	database.meta.gets = 0
	for range 5 {
		if _, _, err := store.Quote(context.Background(), solRing, "normal"); err == nil {
			t.Fatal("a failed read must reach the caller")
		}
	}
	if database.meta.gets != 1 {
		t.Fatalf("reads while down = %d, want 1", database.meta.gets)
	}
	database.meta.failGet = nil
	now = now.Add(31 * time.Second)
	if _, found, err := store.Quote(context.Background(), solRing, "normal"); err != nil || !found {
		t.Fatalf("after the pause: found=%v err=%v, want a retry that works", found, err)
	}
}

// TestPreloadReadsTheDistinctShardsInOneBatch A results page can hold dozens of
// offers over a few prints; one batched read warms every shard they need.
func TestPreloadReadsTheDistinctShardsInOneBatch(t *testing.T) {
	database, now := newCKDatabase(), today
	seeded(t, database, &now, "2026-12-23")
	store := newCKStore(database, &now)
	database.shards.gets, database.shards.getManyCalls = 0, 0
	if err := store.Preload(context.Background(), []string{solRing, manaCrypt, solRing}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{solRing, manaCrypt} {
		if _, found, err := store.Quote(context.Background(), id, "normal"); err != nil {
			t.Fatalf("quote %s: %v", id, err)
		} else if id == solRing && !found {
			t.Fatalf("quote %s not found", id)
		}
	}
	if database.shards.getManyCalls != 1 || database.shards.gets != 0 {
		t.Fatalf("batch reads = %d, single reads = %d, want 1 and 0", database.shards.getManyCalls, database.shards.gets)
	}
}

// TestQuoteDoesNotHoldTheLockWhileItReads One slow shard must not freeze every
// other request: the lock only guards the in-memory maps, never the Firestore read.
func TestQuoteDoesNotHoldTheLockWhileItReads(t *testing.T) {
	database, now := newCKDatabase(), today
	seeded(t, database, &now, "2026-12-23")
	store := newCKStore(database, &now)
	if _, _, err := store.Quote(context.Background(), manaCrypt, "etched"); err != nil {
		t.Fatal(err) // loads the meta and the cd shard into the cache
	}
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	database.shards.onGet = func(id string) {
		if id == "ab" {
			once.Do(func() { close(entered) })
			<-release
		}
	}
	slow := make(chan struct{})
	go func() {
		defer close(slow)
		store.Quote(context.Background(), solRing, "normal")
	}()
	<-entered
	fast := make(chan bool, 1)
	go func() {
		_, found, _ := store.Quote(context.Background(), manaCrypt, "etched")
		fast <- found
	}()
	select {
	case found := <-fast:
		if !found {
			t.Error("the cached quote was not found")
		}
	case <-time.After(2 * time.Second):
		t.Error("a cached quote waited behind a slow read")
	}
	close(release)
	<-slow
}
