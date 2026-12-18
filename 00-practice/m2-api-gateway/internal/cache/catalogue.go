package cache

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

const CATALOGUE_KEY = "plan-catalogue:v1"

var ErrorMiss = errors.New("cache miss")

type KV interface {
	Get(context.Context, string) (string, error)
	Set(context.Context, string, string, time.Duration) error
}

type FetchFunc func(context.Context) ([]byte, error)

type Catalogue struct {
	mu       sync.Mutex
	kv       KV
	fetch    FetchFunc
	ttl      time.Duration
	maxBytes int64
}

type Plan struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func NewCatalogue(kv KV, fetch FetchFunc, ttl time.Duration, maxBytes int64) (*Catalogue, error) {
	if kv == nil || fetch == nil || ttl <= 0 || maxBytes <= 0 {
		return nil, errors.New("catalogue cache settings are invalid")
	}

	return &Catalogue{
		kv:       kv,
		fetch:    fetch,
		ttl:      ttl,
		maxBytes: maxBytes,
	}, nil
}

func (c *Catalogue) Get(ctx context.Context) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	cached, err := c.kv.Get(ctx, CATALOGUE_KEY)
	if err == nil {
		body := []byte(cached)
		if err := c.validate(body); err != nil {
			return nil, fmt.Errorf("cached catalogue is invalid: %v", err)
		}
		return body, nil
	}

	if !errors.Is(err, ErrorMiss) {
		return nil, fmt.Errorf("read catalogue cache: %w", err)
	}

	body, err := c.fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch plan catalogue: %w", err)
	}
	if err := c.validate(body); err != nil {
		return nil, fmt.Errorf("upstream catalogues is invalid: %w", err)
	}
	if err := c.kv.Set(ctx, CATALOGUE_KEY, string(body), c.ttl); err != nil {
		return nil, fmt.Errorf("cache plan catalogue: %w", err)
	}

	return body, nil
}

func (c *Catalogue) validate(body []byte) error {
	if int64(len(body)) > c.maxBytes {
		return errors.New("catalogue exceeds the configured size limit")
	}

	trimmed := bytes.TrimSpace(body)

	if len(trimmed) == 0 || trimmed[0] != '[' {
		return errors.New("catalogues must be a JSON array")
	}

	var plans []Plan

	if err := json.Unmarshal(trimmed, &plans); err != nil {
		return fmt.Errorf("decode catalogue: %w", err)
	}

	for idx, plan := range plans {
		if strings.TrimSpace(plan.ID) == "" || strings.TrimSpace(plan.Name) == "" {
			return fmt.Errorf("catalogue plan at index %d is missing an id or name", idx)
		}
	}
	return nil
}
