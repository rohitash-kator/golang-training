package ratelimit

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestFixedWindowLimitResetAndBoundedEntries(t *testing.T) {
	now := time.Date(2026, 12, 17, 16, 30, 0, 0, time.UTC)
	limiter, err := NewFixedWindow(2, time.Minute, 1, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}

	for range 2 {
		allowed, _ := limiter.Allow(("first"))
		if !allowed {
			t.Fatalf("request below the limit was rejected")
		}
	}

	allowed, retryAfter := limiter.Allow("first")
	if allowed || retryAfter <= 0 {
		t.Fatalf("limit result (%v, %v), want a positive retry delay", allowed, retryAfter)
	}
	if allowed, _ := limiter.Allow("second"); allowed {
		t.Fatalf("new key was accepted while the limiter was at capacity")
	}

	now = now.Add(time.Minute)
	if allowed, _ := limiter.Allow("second"); !allowed {
		t.Fatalf("expired entry was not evicted")
	}
}

func TestFixedWindowConcurrentAccess(t *testing.T) {
	now := time.Date(2026, 12, 17, 16, 30, 0, 0, time.UTC)
	limiter, err := NewFixedWindow(100, time.Minute, 100, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}

	var wait sync.WaitGroup
	var allowed atomic.Int32
	for range 100 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			if accepted, _ := limiter.Allow("shared-user"); accepted {
				allowed.Add(1)
			}
		}()
	}

	wait.Wait()
	if allowed.Load() != 100 {
		t.Fatalf("concurrent accepted requests = %d, want 100", allowed.Load())
	}
	if allowed, _ := limiter.Allow("shared-user"); allowed {
		t.Fatalf("request beyond the concurrent limit was allowed")
	}
}
