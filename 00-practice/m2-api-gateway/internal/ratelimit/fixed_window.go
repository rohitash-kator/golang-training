package ratelimit

import (
	"errors"
	"sync"
	"time"
)

const MAX_ENTRIES = 10_000

type window struct {
	count   int
	resetAt time.Time
}

type FixedWindow struct {
	mu         sync.Mutex
	entries    map[string]window
	limit      int
	duration   time.Duration
	maxEntries int
	now        func() time.Time
}

func NewFixedWindow(limit int, duration time.Duration, maxEntries int, now func() time.Time) (*FixedWindow, error) {
	if limit <= 0 || duration <= 0 || maxEntries <= 0 {
		return nil, errors.New("rate limiter settings must be positive")
	}

	if now == nil {
		now = time.Now
	}

	return &FixedWindow{
		entries:    make(map[string]window),
		limit:      limit,
		duration:   duration,
		maxEntries: maxEntries,
		now:        now,
	}, nil
}

func (fw *FixedWindow) Allow(key string) (bool, time.Duration) {
	now := fw.now()
	windowStart := now.Truncate(fw.duration)

	fw.mu.Lock()
	defer fw.mu.Unlock()

	for existingKey, entry := range fw.entries {
		if !now.Before(entry.resetAt) {
			delete(fw.entries, existingKey)
		}
	}

	entry, exists := fw.entries[key]

	if !exists {
		if len(fw.entries) >= fw.maxEntries {
			return false, fw.duration
		}
		entry = window{resetAt: windowStart.Add(fw.duration)}
	}
	if entry.count >= fw.limit {
		return false, entry.resetAt.Sub(now)
	}
	entry.count += 1
	fw.entries[key] = entry
	return true, 0
}
