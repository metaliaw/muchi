package handler

import (
	"math"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

type tokenBucket struct {
	mu         sync.Mutex
	burst      float64
	ratePerSec float64
	tokens     float64
	updated    time.Time
	started    bool
}

func newTokenBucket(burst int, perMinute int) *tokenBucket {
	if burst < 1 {
		burst = 1
	}
	if perMinute < 1 {
		perMinute = 1
	}
	return &tokenBucket{
		burst:      float64(burst),
		ratePerSec: float64(perMinute) / 60.0,
	}
}

func (b *tokenBucket) allow(now time.Time) (bool, int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.started {
		b.tokens = b.burst
		b.updated = now
		b.started = true
	} else if elapsed := now.Sub(b.updated).Seconds(); elapsed > 0 {
		b.tokens = math.Min(b.burst, b.tokens+elapsed*b.ratePerSec)
		b.updated = now
	}

	if b.tokens >= 1.0 {
		b.tokens -= 1.0
		return true, 0
	}
	wait := int(math.Ceil((1.0 - b.tokens) / b.ratePerSec))
	if wait < 1 {
		wait = 1
	}
	return false, wait
}

// SpikeArrestConfig Tunes per-instance token buckets across traffic tiers.
type SpikeArrestConfig struct {
	GeneralBurst int
	GeneralRPM   int
	HeavyBurst   int
	HeavyRPM     int
	WebhookBurst int
	WebhookRPM   int
	Clock        func() time.Time
}

// SpikeArrest Caps sustained and burst throughput per API instance without external state.
type SpikeArrest struct {
	general *tokenBucket
	heavy   *tokenBucket
	webhook *tokenBucket
	clock   func() time.Time
}

func readPositiveEnvInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return fallback
	}
	return val
}

// NewSpikeArrest Builds a three-tier instance rate limiter.
func NewSpikeArrest(cfg SpikeArrestConfig) *SpikeArrest {
	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}
	return &SpikeArrest{
		general: newTokenBucket(cfg.GeneralBurst, cfg.GeneralRPM),
		heavy:   newTokenBucket(cfg.HeavyBurst, cfg.HeavyRPM),
		webhook: newTokenBucket(cfg.WebhookBurst, cfg.WebhookRPM),
		clock:   clock,
	}
}

// NewDefaultSpikeArrest Reads environment overrides or falls back to safe production defaults.
func NewDefaultSpikeArrest() *SpikeArrest {
	if os.Getenv("MUCHI_SPIKE_ARREST") == "0" {
		return nil
	}
	return NewSpikeArrest(SpikeArrestConfig{
		GeneralBurst: readPositiveEnvInt("MUCHI_SPIKE_GENERAL_BURST", 300),
		GeneralRPM:   readPositiveEnvInt("MUCHI_SPIKE_GENERAL_RPM", 600),
		HeavyBurst:   readPositiveEnvInt("MUCHI_SPIKE_HEAVY_BURST", 25),
		HeavyRPM:     readPositiveEnvInt("MUCHI_SPIKE_HEAVY_RPM", 60),
		WebhookBurst: readPositiveEnvInt("MUCHI_SPIKE_WEBHOOK_BURST", 30),
		WebhookRPM:   readPositiveEnvInt("MUCHI_SPIKE_WEBHOOK_RPM", 60),
	})
}

func (s *SpikeArrest) allowGeneral() (bool, int) {
	if s == nil {
		return true, 0
	}
	return s.general.allow(s.clock())
}

func (s *SpikeArrest) allowHeavy() (bool, int) {
	if s == nil {
		return true, 0
	}
	return s.heavy.allow(s.clock())
}

func (s *SpikeArrest) allowWebhook() (bool, int) {
	if s == nil {
		return true, 0
	}
	return s.webhook.allow(s.clock())
}

func (a Handler) guardGeneral(next http.Handler) http.Handler {
	if a.SpikeArrest == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ok, wait := a.SpikeArrest.allowGeneral(); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(wait))
			a.reportDescription(w, r, errRateLimited, nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a Handler) requireHeavyQuota(w http.ResponseWriter, r *http.Request) bool {
	if ok, wait := a.SpikeArrest.allowHeavy(); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(wait))
		a.reportDescription(w, r, errRateLimited, nil)
		return false
	}
	return true
}

func (a Handler) requireWebhookQuota(w http.ResponseWriter, r *http.Request) bool {
	if ok, wait := a.SpikeArrest.allowWebhook(); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(wait))
		a.reportDescription(w, r, errRateLimited, nil)
		return false
	}
	return true
}
