package cache

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const TEST_CATALOGUE = `[{"id":"demo-plan","name":"Demo Plan"}]`

func TestCatalogueCacheUsesTTLAndRefreshesAfterExpiry(t *testing.T) {
	now := time.Date(2026, 12, 18, 11, 20, 0, 0, time.UTC)
	store := newMemoryKV(func() time.Time { return now })
	var calls atomic.Int32

	fetch := func(context.Context) ([]byte, error) {
		calls.Add(1)
		return []byte(TEST_CATALOGUE), nil
	}

	catalogue, err := NewCatalogue(store, fetch, time.Minute, 1<<20)
	if err != nil {
		t.Fatal(err)
	}

	for range 2 {
		body, err := catalogue.Get(context.Background())

		if err != nil || string(body) != TEST_CATALOGUE {
			t.Fatalf("catalogue response = %q, error = %v", body, err)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("fetch count before expiry = %d, want 1", calls.Load())
	}

	now = now.Add(time.Minute + time.Nanosecond)
	if _, err := catalogue.Get(context.Background()); err != nil {
		t.Fatal(err)
	}

	if calls.Load() != 2 {
		t.Fatalf("fetch count after expiry = %d, want 2", calls.Load())
	}

}

func TestCatalogueCacheSerializesConcurrentMisses(t *testing.T) {
	store := newMemoryKV(time.Now)
	started := make(chan struct{})
	release := make(chan struct{})

	var calls atomic.Int32

	fetch := func(context.Context) ([]byte, error) {
		if calls.Add(1) == 1 {
			close(started)
		}
		<-release
		return []byte(TEST_CATALOGUE), nil
	}

	catalogue, err := NewCatalogue(store, fetch, time.Minute, 1<<20)
	if err != nil {
		t.Fatal(err)
	}

	const REQUEST_COUNT = 20
	var wait sync.WaitGroup
	errorsFound := make(chan error, REQUEST_COUNT)
	for range REQUEST_COUNT {
		wait.Add(1)
		go func() {
			defer wait.Done()
			if _, err := catalogue.Get(context.Background()); err != nil {
				errorsFound <- err
			}
		}()

	}

	<-started
	close(release)
	wait.Wait()
	close(errorsFound)
	for err := range errorsFound {
		t.Error(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("upstream fetch count = %d, want 1", calls.Load())
	}
}

func TestCatalogueCacheDoesNotServeStaleDataWhenRefreshFails(t *testing.T) {
	now := time.Date(2026, 12, 18, 11, 20, 0, 0, time.UTC)
	store := newMemoryKV(func() time.Time { return now })
	fetchFails := false
	fetch := func(context.Context) ([]byte, error) {
		if fetchFails {
			return nil, errors.New("upstream unavailable")
		}
		return []byte(TEST_CATALOGUE), nil
	}

	catalogue, err := NewCatalogue(store, fetch, time.Minute, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := catalogue.Get(context.Background()); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute + time.Nanosecond)
	fetchFails = true
	if body, err := catalogue.Get(context.Background()); err == nil || body != nil {
		t.Fatalf("expired cache returned body %q; error %v, want upstream error and no stale body", body, err)
	}
}

func TestCatalogueCacheEnforcesResponseSize(t *testing.T) {
	catalogue, err := NewCatalogue(newMemoryKV(time.Now), func(context.Context) ([]byte, error) {
		return []byte(TEST_CATALOGUE), nil
	}, time.Minute, 8)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := catalogue.Get(context.Background()); err == nil {
		t.Fatalf("oversized catalogue was accepted")
	}
}

func TestCatalogueCacheRejectsInvalidCatalogueShape(t *testing.T) {
	for _, res := range []string{`null`, `{"id":"demo-plan","name":"Demo Plan"}`, `[{"id":"","name":"Demo Plan"}]`, `[{"id":"demo-plan","name":""}]`} {
		t.Run(res, func(t *testing.T) {
			catalogue, err := NewCatalogue(
				newMemoryKV(time.Now),
				func(context.Context) ([]byte, error) {
					return []byte(res), nil
				},
				time.Minute, 1<<20,
			)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := catalogue.Get(context.Background()); err == nil {
				t.Fatal("invalid catalogue shape was accepted")
			}
		})
	}
}

type memoryKVEntry struct {
	value     string
	expiresAt time.Time
}

type memoryKV struct {
	mu      sync.Mutex
	entries map[string]memoryKVEntry
	now     func() time.Time
}

func newMemoryKV(now func() time.Time) *memoryKV {
	return &memoryKV{
		entries: make(map[string]memoryKVEntry),
		now:     now,
	}
}

func (m *memoryKV) Get(_ context.Context, key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	entry, ok := m.entries[key]
	if !ok || !m.now().Before(entry.expiresAt) {
		return "", ErrorMiss
	}

	return entry.value, nil
}

func (m *memoryKV) Set(_ context.Context, key string, value string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.entries[key] = memoryKVEntry{value: value, expiresAt: m.now().Add(ttl)}
	return nil
}
