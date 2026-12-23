package muchiapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cangrejometralleta/muchi-api/internal/application"
	"github.com/cangrejometralleta/muchi-api/internal/config"
	"github.com/cangrejometralleta/muchi-api/internal/hosting"
	"github.com/cangrejometralleta/muchi-api/internal/model"
	"github.com/cangrejometralleta/muchi-api/internal/search"
)

type entryVault struct {
	application.Vault
	owner        string
	failure      error
	releaseAge   time.Duration
	releaseLimit int
}

func (v *entryVault) ClaimSearchItem(_ context.Context, owner string, _ time.Duration) (model.Item, error) {
	v.owner = owner
	if v.failure != nil {
		return model.Item{}, v.failure
	}
	return model.Item{}, search.ErrNotFound
}
func (v *entryVault) CountWaitingItems(context.Context, int) (int, error) { return 2, v.failure }
func (v *entryVault) ReleaseExpiredOrders(_ context.Context, age time.Duration, limit int) (int, error) {
	v.releaseAge, v.releaseLimit = age, limit
	return 4, v.failure
}

type ckSource struct {
	table map[string]model.CKPrices
	date  string
	err   error
}

func (s ckSource) FetchCKTable(context.Context) (map[string]model.CKPrices, string, error) {
	return s.table, s.date, s.err
}

type ckSnapshot struct {
	calls int
	table map[string]model.CKPrices
	date  string
}

func (s *ckSnapshot) Replace(_ context.Context, table map[string]model.CKPrices, date string) error {
	s.calls++
	s.table, s.date = table, date
	return nil
}

func (s *ckSnapshot) Quote(context.Context, string, string) (model.CKQuote, bool, error) {
	return model.CKQuote{}, false, nil
}

func ckEntry(t *testing.T, runtime application.Runtime) *httptest.ResponseRecorder {
	t.Helper()
	previous := ckHost
	t.Cleanup(func() { ckHost = previous })
	operations := application.BuildOperations(runtime, config.Config{}, nil)
	ckHost = &hosting.Loader{Build: func(context.Context) (hosting.Instance, error) {
		return hosting.Instance{Operations: operations}, nil
	}}
	response := httptest.NewRecorder()
	RefreshCKPrices(response, httptest.NewRequest(http.MethodPost, "/", nil))
	return response
}

func TestCKPricesEntryStoresTheSnapshotAndReportsTheCount(t *testing.T) {
	snapshot := &ckSnapshot{}
	source := ckSource{table: map[string]model.CKPrices{"ab1": {Normal: 399}, "cd2": {Foil: 1899}}, date: "2026-12-23"}
	response := ckEntry(t, application.Runtime{Vault: &entryVault{}, CKSource: source, CKPrices: snapshot})
	if response.Code != http.StatusOK || response.Body.String() != `{"prices":2}` {
		t.Fatalf("status=%d body=%s", response.Code, response.Body)
	}
	if snapshot.calls != 1 || snapshot.date != "2026-12-23" || len(snapshot.table) != 2 {
		t.Fatalf("snapshot calls=%d date=%q table=%v", snapshot.calls, snapshot.date, snapshot.table)
	}
}

func TestCKPricesEntryKeepsThePreviousSnapshotWhenTheDownloadFails(t *testing.T) {
	snapshot := &ckSnapshot{}
	source := ckSource{err: errors.New("mtgjson unavailable")}
	response := ckEntry(t, application.Runtime{Vault: &entryVault{}, CKSource: source, CKPrices: snapshot})
	if response.Code != http.StatusInternalServerError || snapshot.calls != 0 {
		t.Fatalf("status=%d calls=%d", response.Code, snapshot.calls)
	}
}

func TestCKPricesEntryNeverReplacesTheSnapshotWithAnEmptyTable(t *testing.T) {
	snapshot := &ckSnapshot{}
	source := ckSource{table: map[string]model.CKPrices{}, date: "2026-12-23"}
	response := ckEntry(t, application.Runtime{Vault: &entryVault{}, CKSource: source, CKPrices: snapshot})
	if response.Code != http.StatusInternalServerError || snapshot.calls != 0 {
		t.Fatalf("status=%d calls=%d", response.Code, snapshot.calls)
	}
}

func TestCKPricesEntryWithoutSourceIsUnavailable(t *testing.T) {
	response := ckEntry(t, application.Runtime{Vault: &entryVault{}})
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d", response.Code)
	}
}

type entryQueue struct {
	application.Dispatcher
	wakes int
}

func (q *entryQueue) WakeWorker(context.Context, string) error { q.wakes++; return nil }

func TestCloudTaskKeepsItsOwnerAndDeliveryStatuses(t *testing.T) {
	previous := taskHost
	t.Cleanup(func() { taskHost = previous })
	vault := &entryVault{}
	operations := application.BuildOperations(application.Runtime{Vault: vault}, config.Config{WorkerID: "fallback"}, nil)
	taskHost = &hosting.Loader{Build: func(context.Context) (hosting.Instance, error) {
		return hosting.Instance{Operations: operations}, nil
	}}
	request := httptest.NewRequest(http.MethodPost, "/", nil)
	request.Header.Set("X-CloudTasks-TaskName", "projects/test/tasks/one")
	response := httptest.NewRecorder()
	ProcessSearch(response, request)
	if response.Code != http.StatusNoContent || vault.owner != "projects/test/tasks/one" {
		t.Fatalf("status=%d owner=%q", response.Code, vault.owner)
	}
	vault.failure = errors.New("database unavailable")
	response = httptest.NewRecorder()
	ProcessSearch(response, request)
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("failure status=%d", response.Code)
	}
}

func TestSchedulerEntriesKeepResponseAndPolicy(t *testing.T) {
	previousSweep, previousRelease := sweepHost, releaseHost
	t.Cleanup(func() { sweepHost, releaseHost = previousSweep, previousRelease })
	vault, queue := &entryVault{}, &entryQueue{}
	operations := application.BuildOperations(application.Runtime{Vault: vault, Queue: queue}, config.Config{
		SweepMaxWakes: 3, OrderPendingTTL: 24 * time.Hour, OrderReleaseMaxWakes: 8,
	}, nil)
	loader := &hosting.Loader{Build: func(context.Context) (hosting.Instance, error) {
		return hosting.Instance{Operations: operations}, nil
	}}
	sweepHost, releaseHost = loader, loader
	request := httptest.NewRequest(http.MethodPost, "/", nil)
	response := httptest.NewRecorder()
	SweepQueue(response, request)
	if response.Code != http.StatusOK || response.Body.String() != `{"woken":2}` || queue.wakes != 2 {
		t.Fatalf("sweep status=%d body=%s wakes=%d", response.Code, response.Body, queue.wakes)
	}
	response = httptest.NewRecorder()
	ReleaseOrders(response, request)
	if response.Code != http.StatusOK || response.Body.String() != `{"released":4}` ||
		vault.releaseAge != 24*time.Hour || vault.releaseLimit != 8 {
		t.Fatalf("release status=%d body=%s age=%s limit=%d", response.Code, response.Body, vault.releaseAge, vault.releaseLimit)
	}
	vault.failure = errors.New("database unavailable")
	for _, entry := range []func(http.ResponseWriter, *http.Request){SweepQueue, ReleaseOrders} {
		response = httptest.NewRecorder()
		entry(response, request)
		if response.Code != http.StatusInternalServerError {
			t.Fatalf("failure status=%d", response.Code)
		}
	}
}

func TestCloudEntryRetriesTransientStartupFailure(t *testing.T) {
	previous := apiHost
	t.Cleanup(func() { apiHost = previous })
	attempts := 0
	apiHost = &hosting.Loader{Build: func(context.Context) (hosting.Instance, error) {
		attempts++
		if attempts == 1 {
			return hosting.Instance{}, errors.New("startup unavailable")
		}
		return hosting.Instance{Operations: application.Operations{API: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})}}, nil
	}}
	for _, status := range []int{http.StatusServiceUnavailable, http.StatusOK} {
		response := httptest.NewRecorder()
		ServeAPI(response, httptest.NewRequest(http.MethodGet, "/v1/health", nil))
		if response.Code != status {
			t.Fatalf("status=%d want=%d", response.Code, status)
		}
	}
}

func TestSweepWithoutDispatchKeepsUnavailableStatus(t *testing.T) {
	previous := sweepHost
	t.Cleanup(func() { sweepHost = previous })
	operations := application.BuildOperations(application.Runtime{}, config.Config{}, nil)
	sweepHost = &hosting.Loader{Build: func(context.Context) (hosting.Instance, error) {
		return hosting.Instance{Operations: operations}, nil
	}}
	response := httptest.NewRecorder()
	SweepQueue(response, httptest.NewRequest(http.MethodPost, "/", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d", response.Code)
	}
}
