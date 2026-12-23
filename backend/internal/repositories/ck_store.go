package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/cangrejometralleta/muchi-api/internal/model"
)

const (
	// CKMaxAge is how old the data may be before offers stop showing a Card Kingdom price.
	CKMaxAge = 7 * 24 * time.Hour

	ckMetaID   = "latest"
	ckCacheTTL = time.Hour
	// ckFailureTTL is how long a failed read is remembered, so a Firestore that is
	// down costs one failed read per pause and not one per offer.
	ckFailureTTL  = 30 * time.Second
	ckPrefixLen   = 2
	ckShardsCount = 256
	// ckWriteChunk keeps one Firestore batch well under its size limit.
	ckWriteChunk = 64
	ckDateLayout = "2006-01-02"
)

// CKStore keeps the daily Card Kingdom snapshot and answers prices by Scryfall id.
type CKStore struct {
	collections Collections
	now         func() time.Time

	mu     sync.Mutex
	meta   cachedMeta
	shards map[string]cachedShard
}

type cachedMeta struct {
	value    model.CKMeta
	found    bool
	err      error
	loadedAt time.Time
	loaded   bool
}

type cachedShard struct {
	value    model.CKShard
	found    bool
	err      error
	loadedAt time.Time
}

// fresh says a cached answer can still be used: a failure is kept for a short
// pause, an answer for the cache time.
func fresh(err error, loadedAt, now time.Time) bool {
	if err != nil {
		return now.Sub(loadedAt) < ckFailureTTL
	}
	return now.Sub(loadedAt) < ckCacheTTL
}

// NewCKStore reads and writes the snapshot through the Database's Collections.
func NewCKStore(database Database) *CKStore {
	return &CKStore{collections: database.Collections(), now: time.Now, shards: map[string]cachedShard{}}
}

// WithClock replaces the clock, so tests can move time.
func (s *CKStore) WithClock(now func() time.Time) *CKStore {
	s.now = now
	return s
}

// Replace stores a whole snapshot: every shard first, the meta last. A failure
// before the meta leaves the previous meta pointing at readable data.
func (s *CKStore) Replace(ctx context.Context, table map[string]model.CKPrices, date string) error {
	shards := make(map[string]map[string]model.CKPrices, ckShardsCount)
	for value := range ckShardsCount {
		shards[fmt.Sprintf("%02x", value)] = map[string]model.CKPrices{}
	}
	count := 0
	for id, prices := range table {
		prefix := ckPrefix(id)
		if _, known := shards[prefix]; !known {
			continue
		}
		shards[prefix][id] = prices
		count++
	}
	records := make([]Keyed[model.CKShard], 0, len(shards))
	for prefix, prices := range shards {
		records = append(records, Keyed[model.CKShard]{ID: prefix, Value: model.CKShard{Date: date, Prices: prices}})
	}
	for start := 0; start < len(records); start += ckWriteChunk {
		if err := s.collections.CKShards.SaveMany(ctx, records[start:min(start+ckWriteChunk, len(records))]); err != nil {
			return fmt.Errorf("save price shards: %w", err)
		}
	}
	meta := model.CKMeta{Date: date, Count: count, RefreshedAt: s.now().UTC()}
	if err := s.collections.CKMeta.Save(ctx, ckMetaID, meta); err != nil {
		return fmt.Errorf("save price meta: %w", err)
	}
	s.forget()
	return nil
}

// Quote answers the Card Kingdom price of one print and finish ("normal",
// "foil" or "etched"). It answers not found, without an error, when there is no
// snapshot, the snapshot is older than CKMaxAge, or the print has no such price.
func (s *CKStore) Quote(ctx context.Context, scryfallID, finishKey string) (model.CKQuote, bool, error) {
	id := strings.ToLower(scryfallID)
	if len(id) < ckPrefixLen {
		return model.CKQuote{}, false, nil
	}
	meta, found, err := s.readMeta(ctx)
	if err != nil || !found || s.lapsed(meta.Date) {
		return model.CKQuote{}, false, err
	}
	shard, found, err := s.readShard(ctx, ckPrefix(id))
	if err != nil || !found {
		return model.CKQuote{}, false, err
	}
	prices, known := shard.Prices[id]
	cents := 0
	if known {
		switch finishKey {
		case "foil":
			cents = prices.Foil
		case "etched":
			cents = prices.Etched
		default:
			cents = prices.Normal
		}
	}
	if cents <= 0 {
		return model.CKQuote{}, false, nil
	}
	return model.CKQuote{USD: fmt.Sprintf("%d.%02d", cents/100, cents%100), Date: shard.Date}, true, nil
}

func ckPrefix(id string) string {
	id = strings.ToLower(id)
	if len(id) < ckPrefixLen {
		return ""
	}
	return id[:ckPrefixLen]
}

// lapsed says the data is older than CKMaxAge. A date nobody can read counts as lapsed.
func (s *CKStore) lapsed(date string) bool {
	day, err := time.Parse(ckDateLayout, date)
	return err != nil || s.now().UTC().Sub(day) > CKMaxAge+24*time.Hour
}

// readMeta Reads the meta through the cache. The lock only guards the maps: the
// Firestore read happens outside it, so one slow read never freezes the others.
func (s *CKStore) readMeta(ctx context.Context) (model.CKMeta, bool, error) {
	s.mu.Lock()
	cached := s.meta
	s.mu.Unlock()
	if cached.loaded && fresh(cached.err, cached.loadedAt, s.now()) {
		return cached.value, cached.found, cached.err
	}
	value, err := s.collections.CKMeta.Get(ctx, ckMetaID)
	entry := cachedMeta{value: value, found: true, err: err, loadedAt: s.now(), loaded: true}
	if errors.Is(err, ErrMissing) {
		entry = cachedMeta{loadedAt: s.now(), loaded: true}
		err = nil
	}
	s.mu.Lock()
	s.meta = entry
	s.mu.Unlock()
	return entry.value, entry.found && err == nil, err
}

func (s *CKStore) readShard(ctx context.Context, prefix string) (model.CKShard, bool, error) {
	s.mu.Lock()
	cached, held := s.shards[prefix]
	s.mu.Unlock()
	if held && fresh(cached.err, cached.loadedAt, s.now()) {
		return cached.value, cached.found, cached.err
	}
	value, err := s.collections.CKShards.Get(ctx, prefix)
	entry := cachedShard{value: value, found: true, err: err, loadedAt: s.now()}
	if errors.Is(err, ErrMissing) {
		entry = cachedShard{loadedAt: s.now()}
		err = nil
	}
	s.mu.Lock()
	s.shards[prefix] = entry
	s.mu.Unlock()
	return entry.value, entry.found && err == nil, err
}

// Preload Warms the cache with the shards of these prints in one batched read, so a
// page of offers costs one round trip and not one per shard. A failure is remembered
// like any other and returned; Quote still answers from whatever was cached.
func (s *CKStore) Preload(ctx context.Context, ids []string) error {
	wanted := map[string]bool{}
	s.mu.Lock()
	for _, id := range ids {
		prefix := ckPrefix(id)
		if prefix == "" || wanted[prefix] {
			continue
		}
		if cached, held := s.shards[prefix]; held && fresh(cached.err, cached.loadedAt, s.now()) {
			continue
		}
		wanted[prefix] = true
	}
	s.mu.Unlock()
	if len(wanted) == 0 {
		return nil
	}
	prefixes := make([]string, 0, len(wanted))
	for prefix := range wanted {
		prefixes = append(prefixes, prefix)
	}
	records, err := s.collections.CKShards.GetMany(ctx, prefixes)
	loadedAt := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		for _, prefix := range prefixes {
			s.shards[prefix] = cachedShard{err: err, loadedAt: loadedAt}
		}
		return err
	}
	for _, prefix := range prefixes {
		s.shards[prefix] = cachedShard{loadedAt: loadedAt}
	}
	for _, record := range records {
		s.shards[record.ID] = cachedShard{value: record.Value, found: true, loadedAt: loadedAt}
	}
	return nil
}

func (s *CKStore) forget() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.meta = cachedMeta{}
	s.shards = map[string]cachedShard{}
}
