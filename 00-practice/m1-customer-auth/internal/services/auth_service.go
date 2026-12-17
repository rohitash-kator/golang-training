package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"example.com/customer-auth/internal/auth"
	"example.com/customer-auth/internal/customer"
)

type AuthService struct {
	store  Store
	tokens *auth.TokenManager
}

func NewAuthService(store Store, tokens *auth.TokenManager) *AuthService {
	return &AuthService{store: store, tokens: tokens}
}

func (service *AuthService) Signup(ctx context.Context, email string, password string, name string) (customer.Profile, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return customer.Profile{}, err
	}

	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 80 {
		return customer.Profile{}, ErrorInvalidInput
	}
	if len(password) < 12 || len(password) > 72 {
		return customer.Profile{}, ErrorInvalidInput
	}

	hashedPassword, err := auth.HashPassword(password)
	if err != nil {
		return customer.Profile{}, fmt.Errorf("hash customer password: %w", err)
	}

	record, err := service.store.CreateCustomer(ctx, email, hashedPassword, name)
	if err != nil {
		return customer.Profile{}, err
	}

	return profileOf(record), nil
}

func (service *AuthService) Login(ctx context.Context, email string, password string) (auth.TokenPair, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return auth.TokenPair{}, ErrorInvalidCredentials
	}

	record, err := service.store.CustomerByEmail(ctx, email)
	if errors.Is(err, customer.ErrorCustomerNotFound) {
		return auth.TokenPair{}, ErrorInvalidCredentials
	}
	if err != nil {
		return auth.TokenPair{}, ErrorInvalidCredentials
	}

	if !auth.VerifyPassword(record.Password, password) {
		return auth.TokenPair{}, ErrorInvalidCredentials
	}

	return service.issuePair(ctx, record.ID)
}

func (service *AuthService) Refresh(ctx context.Context, rawRefreshToken string) (auth.TokenPair, error) {
	identity, err := service.tokens.Verify(rawRefreshToken, auth.TOKEN_USE_REFRESH)
	if err != nil {
		return auth.TokenPair{}, ErrorUnauthorized
	}
	pair, err := service.tokens.IssuePair(identity.CustomerID)
	if err != nil {
		return auth.TokenPair{}, fmt.Errorf("issue refreshed tokens: %w", err)
	}

	err = service.store.RotateRefreshToken(ctx, hashToken(rawRefreshToken), identity.CustomerID, hashToken(pair.RefreshToken), pair.RefreshExpiresAt)
	if errors.Is(err, customer.ErrorCustomerNotFound) || errors.Is(err, customer.ErrorRefreshTokenNotFound) {
		return auth.TokenPair{}, ErrorUnauthorized
	}
	if err != nil {
		return auth.TokenPair{}, fmt.Errorf("rotate refresh token: %w", err)
	}
	return pair, nil
}

func (service *AuthService) Logout(ctx context.Context, accessCustomerId int64, rawRefreshToken string) error {
	identity, err := service.tokens.Verify(rawRefreshToken, auth.TOKEN_USE_REFRESH)
	if err != nil || identity.CustomerID != accessCustomerId {
		return ErrorUnauthorized
	}
	err = service.store.RevokeRefreshToken(ctx, hashToken(rawRefreshToken), accessCustomerId)
	if errors.Is(err, customer.ErrorRefreshTokenNotFound) {
		return ErrorUnauthorized
	}
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

func (service *AuthService) issuePair(ctx context.Context, customerId int64) (auth.TokenPair, error) {
	pair, err := service.tokens.IssuePair(customerId)
	if err != nil {
		return auth.TokenPair{}, fmt.Errorf("issue tokens: %w", err)
	}
	if err := service.store.SaveRefreshToken(ctx, hashToken(pair.RefreshToken), customerId, pair.RefreshExpiresAt); err != nil {
		return auth.TokenPair{}, fmt.Errorf("persist refresh token: %w", err)
	}
	return pair, nil
}
