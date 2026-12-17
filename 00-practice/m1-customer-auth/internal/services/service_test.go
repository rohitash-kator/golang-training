package services

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"example.com/customer-auth/internal/auth"
	"example.com/customer-auth/internal/customer"
)

const TEST_SINGING_KEY = "test-only-signing-key-with-at-least-32-bytes"

func TestSignUpLoginProfileSubscriptionsAndRefreshRotation(t *testing.T) {
	now := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	tokens, err := auth.NewTokenManager([]byte(TEST_SINGING_KEY), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	store := newMemoryStore()
	authService := NewAuthService(store, tokens)
	customerService := NewCustomerService(store)

	profile, err := authService.Signup(context.Background(), " Demo@Example.Test ", "test-password-123", "Demo")
	if err != nil {
		t.Fatal(err)
	}
	if profile.Email != "demo@example.test" || profile.ID != 1 {
		t.Fatalf("signup profile = %#v", profile)
	}
	store.seedSubscription(profile.ID, customer.Plan{ID: "demo-plan", Name: "Demo Plan"})
	record := store.customers[profile.ID]
	if record.Password == "test-password-123" || !auth.VerifyPassword(record.Password, "test-password-123") {
		t.Fatal("signup did not persist a valid password hash")
	}

	if _, err := authService.Signup(context.Background(), "demo@example.test", "test-password-456", "Duplicate"); !errors.Is(err, customer.ErrorDuplicateEmail) {
		t.Fatalf("duplicate signup error = %v, want duplicate email", err)
	}
	if _, err := authService.Signup(context.Background(), "bad", "test-password-123", "Demo"); !errors.Is(err, ErrorInvalidInput) {
		t.Fatalf("invalid signup error = %v, want invalid input", err)
	}
	if _, err := authService.Signup(context.Background(), "second@example.test", string(make([]byte, 73)), "Demo"); !errors.Is(err, ErrorInvalidInput) {
		t.Fatalf("oversized password error = %v, want invalid input", err)
	}

	if _, err := authService.Login(context.Background(), "unknown@example.test", "test-password-123"); !errors.Is(err, ErrorInvalidCredentials) {
		t.Fatalf("unknown login error = %v, want generic invalid credentials", err)
	}
	if _, err := authService.Login(context.Background(), profile.Email, "wrong-password-123"); !errors.Is(err, ErrorInvalidCredentials) {
		t.Fatalf("wrong password error = %v, want generic invalid credentials", err)
	}

	pair, err := authService.Login(context.Background(), profile.Email, "test-password-123")
	if err != nil {
		t.Fatal(err)
	}
	identity, err := tokens.Verify(pair.AccessToken, auth.TOKEN_USE_ACCESS)
	if err != nil || identity.CustomerID != profile.ID {
		t.Fatalf("access identity = %#v, error = %v", identity, err)
	}

	plans, err := customerService.Subscriptions(context.Background(), profile.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 || plans[0] != (customer.Plan{ID: "demo-plan", Name: "Demo Plan"}) {
		t.Fatalf("subscriptions = %#v", plans)
	}
	otherProfile, err := customerService.Profile(context.Background(), 999)
	if !errors.Is(err, customer.ErrorCustomerNotFound) || otherProfile.ID != 0 {
		t.Fatalf("other customer profile = %#v, error = %v", otherProfile, err)
	}

	rotated, err := authService.Refresh(context.Background(), pair.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := authService.Refresh(context.Background(), pair.RefreshToken); !errors.Is(err, ErrorUnauthorized) {
		t.Fatalf("replayed refresh error = %v, want unauthorized", err)
	}
	if err := authService.Logout(context.Background(), profile.ID, rotated.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if _, err := authService.Refresh(context.Background(), rotated.RefreshToken); !errors.Is(err, ErrorUnauthorized) {
		t.Fatalf("revoked refresh error = %v, want unauthorized", err)
	}
}

func TestLogoutCannotRevokeAnotherCustomersRefreshToken(t *testing.T) {
	now := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	tokens, err := auth.NewTokenManager([]byte(TEST_SINGING_KEY), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	store := newMemoryStore()
	authService := NewAuthService(store, tokens)
	first, err := authService.Signup(context.Background(), "first@example.test", "first-password-123", "First")
	if err != nil {
		t.Fatal(err)
	}
	second, err := authService.Signup(context.Background(), "second@example.test", "second-password-123", "Second")
	if err != nil {
		t.Fatal(err)
	}
	secondPair, err := authService.Login(context.Background(), second.Email, "second-password-123")
	if err != nil {
		t.Fatal(err)
	}
	if err := authService.Logout(context.Background(), first.ID, secondPair.RefreshToken); !errors.Is(err, ErrorUnauthorized) {
		t.Fatalf("cross-customer logout error = %v, want unauthorized", err)
	}
}

type memoryStore struct {
	mu            sync.Mutex
	nextID        int64
	customers     map[int64]customer.Record
	byEmail       map[string]int64
	plans         map[int64][]customer.Plan
	refreshTokens map[string]int64
}

func newMemoryStore() *memoryStore {
	return &memoryStore{
		customers:     make(map[int64]customer.Record),
		byEmail:       make(map[string]int64),
		plans:         make(map[int64][]customer.Plan),
		refreshTokens: make(map[string]int64),
	}
}

func (s *memoryStore) CreateCustomer(_ context.Context, email, passwordHash, name string) (customer.Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.byEmail[email]; exists {
		return customer.Record{}, customer.ErrorDuplicateEmail
	}
	s.nextID++
	record := customer.Record{ID: s.nextID, Email: email, Password: passwordHash, Name: name}
	s.customers[record.ID] = record
	s.byEmail[email] = record.ID
	return record, nil
}

func (s *memoryStore) CustomerByEmail(_ context.Context, email string) (customer.Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.byEmail[email]
	if !ok {
		return customer.Record{}, customer.ErrorCustomerNotFound
	}
	return s.customers[id], nil
}

func (s *memoryStore) CustomerById(_ context.Context, id int64) (customer.Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	record, ok := s.customers[id]
	if !ok {
		return customer.Record{}, customer.ErrorCustomerNotFound
	}
	return record, nil
}

func (s *memoryStore) ListSubscribedPlans(_ context.Context, customerID int64) ([]customer.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.customers[customerID]; !ok {
		return nil, customer.ErrorCustomerNotFound
	}
	return append([]customer.Plan(nil), s.plans[customerID]...), nil
}

func (s *memoryStore) SaveRefreshToken(_ context.Context, tokenHash string, customerID int64, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshTokens[tokenHash] = customerID
	return nil
}

func (s *memoryStore) RotateRefreshToken(_ context.Context, oldHash string, customerID int64, newHash string, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refreshTokens[oldHash] != customerID {
		return customer.ErrorRefreshTokenNotFound
	}
	delete(s.refreshTokens, oldHash)
	s.refreshTokens[newHash] = customerID
	return nil
}

func (s *memoryStore) RevokeRefreshToken(_ context.Context, tokenHash string, customerID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refreshTokens[tokenHash] != customerID {
		return customer.ErrorRefreshTokenNotFound
	}
	delete(s.refreshTokens, tokenHash)
	return nil
}

func (s *memoryStore) seedSubscription(customerID int64, plan customer.Plan) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.plans[customerID] = append(s.plans[customerID], plan)
}
