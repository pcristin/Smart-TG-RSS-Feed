package refresh

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRefresh_OnlyOneWorkerRunsForConcurrentRequests(t *testing.T) {
	ctx := context.Background()
	store := newMemoryStore()
	var syncCalls atomic.Int32

	svc := NewService(3*time.Hour, store, func(ctx context.Context) error {
		syncCalls.Add(1)
		time.Sleep(100 * time.Millisecond)
		return nil
	})

	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.EnsureFresh(ctx); err != nil {
				t.Errorf("ensure fresh: %v", err)
			}
		}()
	}
	wg.Wait()

	if got := syncCalls.Load(); got != 1 {
		t.Fatalf("expected one sync call, got %d", got)
	}
}

type memoryStore struct {
	mu          sync.Mutex
	lastRefresh time.Time
}

func newMemoryStore() *memoryStore {
	return &memoryStore{}
}

func (m *memoryStore) LastRefresh(context.Context) (time.Time, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.lastRefresh, nil
}

func (m *memoryStore) SetLastRefresh(_ context.Context, ts time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastRefresh = ts
	return nil
}
