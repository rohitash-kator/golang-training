package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/m2-api-gateway/internal/auth"
	"example.com/m2-api-gateway/internal/cache"
	"example.com/m2-api-gateway/internal/config"
	"example.com/m2-api-gateway/internal/gateway"
	"example.com/m2-api-gateway/internal/ratelimit"
)

const IP_REQUEST_PER_MINUTE = 60
const USER_REQUEST_PER_MINUTE = 30
const MAX_CATALOGUE_BYTES = 1 << 20
const REQUEST_BODY_LIMIT = 1 << 20
const UPSTREAM_TIMEOUT = time.Second * 5

func main() {
	if err := run(); err != nil {
		slog.Error("gateway stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	settings, err := config.Load()
	if err != nil {
		return err
	}

	now := time.Now
	verifier, err := auth.NewVerifier(settings.JWTSecret, now)
	if err != nil {
		return err
	}

	ipLimiter, err := ratelimit.NewFixedWindow(IP_REQUEST_PER_MINUTE, time.Minute, ratelimit.MAX_ENTRIES, now)
	if err != nil {
		return err
	}

	userLimiter, err := ratelimit.NewFixedWindow(USER_REQUEST_PER_MINUTE, time.Minute, ratelimit.MAX_ENTRIES, now)
	if err != nil {
		return err
	}

	startupCtx, startupCancel := context.WithTimeout(context.Background(), UPSTREAM_TIMEOUT)
	redisStore, err := cache.OpenRedis(startupCtx, settings.RedisURL)
	startupCancel()
	if err != nil {
		return err
	}
	defer func() {
		if err := redisStore.Close(); err != nil {
			logger.Error("close Redis connection", "error", err)
		}
	}()

	upstreamClient := &http.Client{Timeout: UPSTREAM_TIMEOUT}
	catalogueCache, err := cache.NewCatalogue(
		redisStore,
		func(ctx context.Context) ([]byte, error) {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, settings.PlanCatalogueURL.JoinPath("/v1/plans").String(), nil)
			if err != nil {
				return nil, fmt.Errorf("create catalogue request: %w", err)
			}

			res, err := upstreamClient.Do(req)
			if err != nil {
				return nil, fmt.Errorf("request plan catalogue: %w", err)
			}

			defer func() {
				if err := res.Body.Close(); err != nil {
					logger.Error("close catalogue response", "error", err)
				}
			}()

			if res.StatusCode < http.StatusOK || res.StatusCode > http.StatusMultipleChoices {
				return nil, fmt.Errorf("catalogue service returned HTTP %d", res.StatusCode)
			}
			body, err := io.ReadAll(io.LimitReader(res.Body, MAX_CATALOGUE_BYTES))
			if err != nil {
				return nil, fmt.Errorf("read catalogue response: %w", err)
			}
			return body, nil
		},
		time.Minute,
		MAX_CATALOGUE_BYTES,
	)
	if err != nil {
		return err
	}

	handler, err := gateway.New(gateway.Config{
		CustomerServiceURL: settings.CustomerServiceURL,
		UpstreamTimeout:    UPSTREAM_TIMEOUT,
		MaxBodyBytes:       REQUEST_BODY_LIMIT,
		Logger:             logger,
	},
		verifier,
		ipLimiter,
		userLimiter,
		catalogueCache,
	)

	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:              settings.ListenAddress,
		Handler:           handler.Router(),
		ReadHeaderTimeout: time.Second * 5,
		ReadTimeout:       time.Second * 10,
		WriteTimeout:      time.Second * 10,
		IdleTimeout:       time.Second * 60,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("gateway listening", "address", server.Addr)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	select {
	case err := <-serverErrors:
		return fmt.Errorf("serve gateway: %w", err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Second*10)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shut down gateway: %w", err)
		}
		return nil
	}
}
