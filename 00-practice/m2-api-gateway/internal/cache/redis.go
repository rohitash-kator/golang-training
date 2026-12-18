package cache

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client *redis.Client
}

func OpenRedis(ctx context.Context, rawURL string) (*RedisStore, error) {
	options, err := redis.ParseURL(rawURL)
	if err != nil {
		return nil, fmt.Errorf("parse Redis URL: %w", err)
	}

	client := redis.NewClient(options)
	if err := client.Ping(ctx).Err(); err != nil {
		pingRedisErr := fmt.Errorf("ping Redis: %w", err)
		if closeErr := client.Close(); closeErr != nil {
			closeRedisErr := fmt.Errorf("close Redis client: %w", closeErr)
			return nil, errors.Join(pingRedisErr, closeRedisErr)
		}
		return nil, pingRedisErr
	}
	return &RedisStore{client: client}, nil
}

func (r *RedisStore) Get(ctx context.Context, key string) (string, error) {
	value, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrorMiss
	}
	if err != nil {
		return "", fmt.Errorf("get Redis value: %w", err)
	}

	return value, nil
}

func (r *RedisStore) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	if err := r.client.Set(ctx, key, value, ttl).Err(); err != nil {
		return fmt.Errorf("set Redis value: %w", err)
	}

	return nil
}

func (r *RedisStore) Close() error {
	if err := r.client.Close(); err != nil {
		return fmt.Errorf("close Redis clients: %w", err)
	}

	return nil
}
