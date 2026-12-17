package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/customer-auth/internal/auth"
	"example.com/customer-auth/internal/config"
	"example.com/customer-auth/internal/httpapi"
	"example.com/customer-auth/internal/repository/postgres"
	"example.com/customer-auth/internal/services"
)

func main() {
	if err := run(); err != nil {
		slog.Error("customer service stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.LoadAPI()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	startupContext, cancelStartup := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelStartup()

	pool, err := postgres.OpenPool(startupContext, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	tokenManager, err := auth.NewTokenManager(cfg.JWTSecret, time.Now)
	if err != nil {
		return fmt.Errorf("create token manager: %w", err)
	}

	repository := postgres.New(pool)
	authService := services.NewAuthService(repository, tokenManager)
	customerService := services.NewCustomerService(repository)
	handler := httpapi.New(authService, customerService, tokenManager, config.MAX_REQUEST_BODY_BYTES, slog.Default())

	server := &http.Server{
		Addr:              cfg.ListenAddress,
		Handler:           handler.Router(),
		ReadHeaderTimeout: time.Second * 5,
		ReadTimeout:       time.Second * 10,
		WriteTimeout:      time.Second * 10,
		IdleTimeout:       time.Second * 60,
	}

	serverContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve customer API: %w", err)
	case <-serverContext.Done():
		shutdownContext, cancelShutdown := context.WithTimeout(context.Background(), time.Second*5)
		defer cancelShutdown()
		if err := server.Shutdown(shutdownContext); err != nil {
			return fmt.Errorf("shut down customer API: %w", err)
		}
		if err := <-serverErrors; err != nil && errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("customer API stopped unexpectedly: %w", err)
		}
		return nil
	}
}
