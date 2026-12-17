package httpapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/customer-auth/internal/auth"
	"example.com/customer-auth/internal/customer"
	"example.com/customer-auth/internal/services"
)

const TEST_SINGING_KEY = "test-only-signing-key-with-at-least-32-bytes"

func TestProtectedCustomerRoutesUseOnlyVerifiedTokenIdentity(t *testing.T) {
	now := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	tokens, err := auth.NewTokenManager([]byte(TEST_SINGING_KEY), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	pair, err := tokens.IssuePair(7)
	if err != nil {
		t.Fatal(err)
	}
	customerService := &fakeCustomerService{
		profile: customer.Profile{ID: 7, Email: "seven@example.test", Name: "Seven"},
		plans:   []customer.Plan{{ID: "demo-plan", Name: "Demo Plan"}},
	}
	handler := New(&fakeAuthService{}, customerService, tokens, 1<<20, slog.New(slog.NewTextHandler(io.Discard, nil)))
	router := handler.Router()

	for _, path := range []string{"/v1/customers/me", "/v1/customers/me/subscriptions"} {
		response := request(router, http.MethodGet, path, "", nil)
		assertUnauthorized(t, response)
	}
	if customerService.calls != 0 {
		t.Fatalf("customer service calls without token = %d, want 0", customerService.calls)
	}

	profileResponse := request(router, http.MethodGet, "/v1/customers/me?customerId=99", pair.AccessToken, nil)
	if profileResponse.Code != http.StatusOK {
		fmt.Println("Profile response:", profileResponse.Body.String())
		fmt.Println("Pair:", pair)
		t.Fatalf("profile status = %d, want 200: %s", profileResponse.Code, profileResponse.Body.String())
	}
	if customerService.lastCustomerID != 7 {
		t.Fatalf("profile customer ID = %d, want token subject 7", customerService.lastCustomerID)
	}

	plansResponse := request(router, http.MethodGet, "/v1/customers/me/subscriptions", pair.AccessToken, nil)
	if plansResponse.Code != http.StatusOK || !strings.Contains(plansResponse.Body.String(), `"demo-plan"`) {
		t.Fatalf("subscriptions response = %d %s", plansResponse.Code, plansResponse.Body.String())
	}
	if customerService.lastCustomerID != 7 {
		t.Fatalf("subscription customer ID = %d, want token subject 7", customerService.lastCustomerID)
	}

	for _, token := range []string{pair.AccessToken + "tampered"} {
		for _, path := range []string{"/v1/customers/me", "/v1/customers/me/subscriptions"} {
			response := request(router, http.MethodGet, path, token, nil)
			assertUnauthorized(t, response)
		}
	}
	now = now.Add(3 * time.Hour)
	for _, path := range []string{"/v1/customers/me", "/v1/customers/me/subscriptions"} {
		response := request(router, http.MethodGet, path, pair.AccessToken, nil)
		assertUnauthorized(t, response)
	}
	if customerService.calls != 2 {
		t.Fatalf("customer service calls after invalid tokens = %d, want only 2 valid requests", customerService.calls)
	}
}

func TestSignupRejectsMalformedAndOversizedBodies(t *testing.T) {
	tokens, err := auth.NewTokenManager([]byte(TEST_SINGING_KEY), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	authService := &fakeAuthService{}
	handler := New(authService, &fakeCustomerService{}, tokens, 128, slog.New(slog.NewTextHandler(io.Discard, nil)))
	router := handler.Router()

	for _, body := range []string{
		`{"email":"a@example.test","password":"long-password","name":"A","unexpected":true}`,
		`{"email":"a@example.test","password":"long-password","name":"A"} trailing`,
		strings.Repeat("x", 129),
	} {
		response := request(router, http.MethodPost, "/v1/customers", "", strings.NewReader(body))
		if response.Code != http.StatusBadRequest {
			t.Fatalf("malformed body status = %d, want 400: %s", response.Code, response.Body.String())
		}
	}
	if authService.calls != 0 {
		t.Fatalf("signup service calls = %d, want 0", authService.calls)
	}
}

func TestSignupReturnsCreatedProfile(t *testing.T) {
	tokens, err := auth.NewTokenManager([]byte(TEST_SINGING_KEY), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	authService := &fakeAuthService{profile: customer.Profile{ID: 1, Email: "one@example.test", Name: "One"}}
	handler := New(authService, &fakeCustomerService{}, tokens, 1<<20, slog.New(slog.NewTextHandler(io.Discard, nil)))
	response := request(
		handler.Router(),
		http.MethodPost,
		"/v1/customers",
		"",
		strings.NewReader(`{"email":"one@example.test","password":"valid-password","name":"One"}`),
	)
	if response.Code != http.StatusCreated || !strings.Contains(response.Body.String(), `"one@example.test"`) {
		t.Fatalf("signup response = %d %s", response.Code, response.Body.String())
	}
}

func TestLoginFailureIsGeneric(t *testing.T) {
	tokens, err := auth.NewTokenManager([]byte(TEST_SINGING_KEY), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	authService := &fakeAuthService{loginErr: services.ErrorInvalidCredentials}
	handler := New(authService, &fakeCustomerService{}, tokens, 1<<20, slog.New(slog.NewTextHandler(io.Discard, nil)))
	response := request(
		handler.Router(),
		http.MethodPost,
		"/v1/sessions",
		"",
		strings.NewReader(`{"email":"unknown@example.test","password":"wrong-password"}`),
	)
	if response.Code != http.StatusUnauthorized || response.Body.String() != "{\"error\":{\"code\":\"invalid_credentials\",\"message\":\"email or password is incorrect\"}}" {
		t.Fatalf("login failure response = %d %s", response.Code, response.Body.String())
	}
}

func request(router http.Handler, method, path, token string, body io.Reader) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, body)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	request.Header.Set("X-User-ID", "999")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func assertUnauthorized(t *testing.T, response *httptest.ResponseRecorder) {
	t.Helper()
	expected := "{\"error\":{\"code\":\"unauthorized\",\"message\":\"authentication is required\"}}"
	if response.Code != http.StatusUnauthorized || response.Body.String() != expected {
		t.Fatalf("unauthorized response = %d %s", response.Code, response.Body.String())
	}
}

type fakeAuthService struct {
	profile  customer.Profile
	loginErr error
	calls    int
}

func (service *fakeAuthService) Signup(_ context.Context, email, _, name string) (customer.Profile, error) {
	service.calls++
	return customer.Profile{ID: 1, Email: email, Name: name}, nil
}

func (service *fakeAuthService) Login(context.Context, string, string) (auth.TokenPair, error) {
	return auth.TokenPair{}, service.loginErr
}

func (service *fakeAuthService) Refresh(context.Context, string) (auth.TokenPair, error) {
	return auth.TokenPair{}, errors.New("unexpected refresh call")
}

func (service *fakeAuthService) Logout(context.Context, int64, string) error {
	return errors.New("unexpected logout call")
}

type fakeCustomerService struct {
	profile        customer.Profile
	plans          []customer.Plan
	calls          int
	lastCustomerID int64
}

func (service *fakeCustomerService) Profile(_ context.Context, customerID int64) (customer.Profile, error) {
	service.calls++
	service.lastCustomerID = customerID
	return service.profile, nil
}

func (service *fakeCustomerService) Subscriptions(_ context.Context, customerID int64) ([]customer.Plan, error) {
	service.calls++
	service.lastCustomerID = customerID
	return service.plans, nil
}
