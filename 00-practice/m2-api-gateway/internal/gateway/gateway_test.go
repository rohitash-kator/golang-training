package gateway

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"example.com/m2-api-gateway/internal/auth"
	"example.com/m2-api-gateway/internal/cache"
	"example.com/m2-api-gateway/internal/ratelimit"
	"github.com/golang-jwt/jwt/v5"
)

const TEST_JWT_SECRET = "m2-test-only-signing-key-with-at-least-32-bytes"

func TestProtectedRequestsRejectMissingAndTamperedTokensBeforeUpstream(t *testing.T) {
	var upstreamCalls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		upstreamCalls.Add(1)
		writer.WriteHeader(http.StatusNoContent)
	}))

	defer upstream.Close()

	router, now := newTestRouter(t, upstream.URL, nil)

	tests := []struct {
		name  string
		token string
	}{
		{name: "missing token"},
		{name: "malformed token", token: "not-a-jwt"},
		{name: "tempered token", token: signedTestToken(t, 12, now, "access") + "tempered"},
		{name: "expired token", token: signedTestTokenWithExpiry(t, 12, now, now.Add(-time.Second), "access")},
	}
	for _, test := range tests {
		req := httptest.NewRequest(http.MethodGet, "/v1/customers/me", nil)
		req.RemoteAddr = "192.0.2.1:1234"
		if test.token != "" {
			req.Header.Set("Authorization", "Bearer "+test.token)
		}
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, want %d", test.name, res.Code, http.StatusUnauthorized)
		}
		if strings.TrimSpace(res.Body.String()) != `{"error":{"code":"unauthorized","message":"authentication is required"}}` {
			t.Errorf("%s: body = %s, want the standard unauthorized response", test.name, res.Body)
		}
	}
	if upstreamCalls.Load() != 0 {
		t.Fatalf("upstream calls = %d, want 0", upstreamCalls.Load())
	}
}
func TestGatewayStringsClientIdentityHeadersAndSetsVerificationCustomerId(t *testing.T) {
	type forwardedHeaders struct {
		customerId string
		userId     string
		authUser   string
		forwarded  string
	}

	headers := make(chan forwardedHeaders, 1)
	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		headers <- forwardedHeaders{
			customerId: req.Header.Get(CUSTOMER_ID_HEADER),
			userId:     req.Header.Get(USER_ID_HEADER),
			authUser:   req.Header.Get(AUTHENTICATED_HEADER),
			forwarded:  req.Header.Get("X-Forwarded-For"),
		}
		writer.WriteHeader(http.StatusNoContent)
	}))
	defer upstream.Close()
	router, now := newTestRouter(t, upstream.URL, nil)

	req := httptest.NewRequest(http.MethodGet, "/v1/customers/me", nil)
	req.RemoteAddr = "192.0.2.10:4321"
	req.Header.Set("Authorization", "Bearer "+signedTestToken(t, 42, now, "access"))
	req.Header.Set(CUSTOMER_ID_HEADER, "999")
	req.Header.Set(USER_ID_HEADER, "999")
	req.Header.Set(AUTHENTICATED_HEADER, "attacker")
	req.Header.Set("X-Forwarded-For", "203.0.113.200")

	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	if res.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body = %s", res.Code, http.StatusNoContent, res.Body)
	}

	got := <-headers
	if got.customerId != "42" || got.userId != "" || got.authUser != "" || got.forwarded != "" {
		t.Fatalf("upstream identity headers = %+v, want only verified customer ID 42", got)
	}
}

func TestGatewayStopsRepeatedRequestsAtPerUserLimitAcrossIPs(t *testing.T) {
	var upstreamCalls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		upstreamCalls.Add(1)
		writer.WriteHeader(http.StatusNoContent)
	}))
	defer upstream.Close()

	router, now := newTestRouter(t, upstream.URL, nil)
	token := signedTestToken(t, 73, now, "access")

	for requestNumber := 0; requestNumber < 32; requestNumber++ {
		req := httptest.NewRequest(http.MethodGet, "/v1/customers/me", nil)
		req.RemoteAddr = fmt.Sprintf("192.0.2.%d:1234", requestNumber)
		req.Header.Set("Authorization", "Bearer "+token)

		res := httptest.NewRecorder()

		router.ServeHTTP(res, req)

		expected := http.StatusNoContent

		if requestNumber >= 30 {
			expected = http.StatusTooManyRequests
		}
		if res.Code != expected {
			t.Fatalf("request %d status = %d, want %d; body %s", requestNumber+1, res.Code, expected, res.Body)
		}
		if expected == http.StatusTooManyRequests && res.Header().Get("Retry-After") == "" {
			t.Fatalf("request %d omitted Retry-After", requestNumber+1)
		}
		if expected == http.StatusTooManyRequests && strings.TrimSpace(res.Body.String()) != `{"error":{"code":"rate_limited","message":"request rate limit exceeded"}}` {
			t.Fatalf("request %d rate-limit body = %s", requestNumber+1, res.Body)
		}
	}
	if upstreamCalls.Load() != 30 {
		t.Fatalf("upstream calls = %d, want 30", upstreamCalls.Load())
	}
}

func TestGatewayStopsRepeatedRequestsAtPerIPLimitAcrossUsers(t *testing.T) {
	var upstreamCalls atomic.Int32

	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		upstreamCalls.Add(1)
		writer.WriteHeader(http.StatusNoContent)
	}))
	defer upstream.Close()

	router, now := newTestRouter(t, upstream.URL, nil)

	for requestNumber := 0; requestNumber < 62; requestNumber++ {
		req := httptest.NewRequest(http.MethodGet, "/v1/customers/me", nil)
		req.RemoteAddr = "198.51.100.10:1234"
		req.Header.Set("Authorization", "Bearer "+signedTestToken(t, int64(requestNumber+11), now, "access"))

		res := httptest.NewRecorder()

		router.ServeHTTP(res, req)

		expected := http.StatusNoContent

		if requestNumber >= 60 {
			expected = http.StatusTooManyRequests
		}
		if res.Code != expected {
			t.Fatalf("request %d status = %d, want %d; body = %s", requestNumber+1, res.Code, expected, res.Body)
		}
		if expected == http.StatusTooManyRequests && strings.TrimSpace(res.Body.String()) != `{"error":{"code":"rate_limited","message":"request rate limit exceeded"}}` {
			t.Fatalf("request %d, rate-limit body = %s", requestNumber+1, res.Body)
		}
		if expected == http.StatusTooManyRequests && res.Header().Get("Retry-After") == "" {
			t.Fatalf("request %d omitted Retry-After", requestNumber+1)
		}
	}
	if upstreamCalls.Load() != 60 {
		t.Fatalf("upstream calls = %d, want 60", upstreamCalls.Load())
	}
}

func TestGatewayMapsUpstreamFailures(t *testing.T) {
	tests := []struct {
		name       string
		transport  http.RoundTripper
		wantStatus int
		wantBody   string
	}{
		{
			name: "unavailable",
			transport: roundTripperFunc(func(*http.Request) (*http.Response, error) {
				return nil, errors.New("connection refused")
			}),
			wantStatus: http.StatusBadGateway,
			wantBody:   `{"error":{"code":"upstream_error","message":"upstream service is unavailable"}}`,
		},
		{
			name: "timeout",
			transport: roundTripperFunc(func(*http.Request) (*http.Response, error) {
				return nil, context.DeadlineExceeded
			}),
			wantStatus: http.StatusGatewayTimeout,
			wantBody:   `{"error":{"code":"upstream_timeout","message":"upstream service timed out"}}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router, now := newTestRouter(t, "http://customer.invalid", test.transport)
			req := httptest.NewRequest(http.MethodGet, "/v1/customers/me", nil)
			req.RemoteAddr = "192.0.2.9:1234"
			req.Header.Set("Authorization", "Bearer "+signedTestToken(t, 11, now, "access"))

			res := httptest.NewRecorder()

			router.ServeHTTP(res, req)
			if res.Code != test.wantStatus || strings.TrimSpace(res.Body.String()) != test.wantBody {
				t.Fatalf("response = (%d, %s), want (%d, %s)", res.Code, res.Body, test.wantStatus, test.wantBody)
			}
		})
	}
}

func TestGatewayRejectsOversizedRequestBeforeUpstream(t *testing.T) {
	var upstreamCalls atomic.Int32

	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		upstreamCalls.Add(1)
		writer.WriteHeader(http.StatusCreated)
	}))
	defer upstream.Close()

	router, _ := newTestRouter(t, upstream.URL, nil)

	req := httptest.NewRequest(http.MethodPost, "/v1/customers", strings.NewReader(strings.Repeat("x", 1<<20+1)))
	req.RemoteAddr = "192.0.2.20:1234"

	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d; body = %s", res.Code, http.StatusRequestEntityTooLarge, res.Body)
	}
	if strings.TrimSpace(res.Body.String()) != `{"error":{"code":"request_too_large","message":"request body exceeds the allowed size"}}` {
		t.Fatalf("oversized request body = %s", res.Body)
	}
	if upstreamCalls.Load() != 0 {
		t.Fatalf("upstream calls = %d, want 0", upstreamCalls.Load())
	}
}

func TestGatewayCachesProtectedPlanCatalogue(t *testing.T) {
	var catalogueCalls atomic.Int32

	catalogueUpstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/v1/plans" {
			t.Errorf("catalogue path = %q, want /v1/plans", request.URL.Path)
		}
		catalogueCalls.Add(1)
		writer.Header().Set("Content-Type", "application/json")
		if _, err := writer.Write([]byte(`[{"id":"demo-plan","name":"Demo Plan"}]`)); err != nil {
			t.Errorf("writer catalogue response: %v", err)
		}
	}))
	defer catalogueUpstream.Close()

	now := time.Date(2026, 12, 18, 16, 0, 0, 0, time.UTC)

	customerCalls := atomic.Int32{}
	customerUpstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		customerCalls.Add(1)
		writer.WriteHeader(http.StatusNoContent)
	}))
	defer customerUpstream.Close()

	kv := newGatewayTestKV(func() time.Time { return now })
	catalogueCache, err := cache.NewCatalogue(kv,
		func(ctx context.Context) ([]byte, error) {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, catalogueUpstream.URL+"/v1/plans", nil)
			if err != nil {
				return nil, err
			}

			res, err := http.DefaultClient.Do(req)
			if err != nil {
				return nil, err
			}
			defer func() {
				if err := res.Body.Close(); err != nil {
					t.Errorf("close catalogue response: %v", err)
				}
			}()

			if res.StatusCode != http.StatusOK {
				return nil, fmt.Errorf("catalogue returned %d", res.StatusCode)
			}

			body, err := io.ReadAll(res.Body)
			if err != nil {
				return nil, err
			}
			return body, nil
		},
		time.Minute,
		1<<20)

	if err != nil {
		t.Fatal(err)
	}

	handler := newGatewayHandler(t, customerUpstream.URL, nil, now, catalogueCache)
	router := handler.Router()
	token := signedTestToken(t, 15, now, "access")

	for range 2 {
		req := httptest.NewRequest(http.MethodGet, "/v1/plans", nil)
		req.RemoteAddr = "191.0.2.29:1234"
		req.Header.Set("Authorization", "Bearer "+token)

		res := httptest.NewRecorder()

		router.ServeHTTP(res, req)
		if res.Code != http.StatusOK || strings.TrimSpace(res.Body.String()) != `[{"id":"demo-plan","name":"Demo Plan"}]` {
			t.Fatalf("catalogue response = (%d, %s)", res.Code, res.Body)
		}
	}
	if catalogueCalls.Load() != 1 || customerCalls.Load() != 0 {
		t.Fatalf("catalogue upstream calls = %d, customer calls = %d; want 1 and 0", catalogueCalls.Load(), customerCalls.Load())
	}
}

func TestGatewayMapsCatalogueFailures(t *testing.T) {
	tests := []struct {
		name       string
		fetchErr   error
		wantStatus int
		wantBody   string
	}{
		{
			name:       "unavailable",
			fetchErr:   errors.New("catalogue unavailable"),
			wantStatus: http.StatusBadGateway,
			wantBody:   `{"error":{"code":"upstream_error","message":"upstream service is unavailable"}}`,
		},
		{
			name:       "timeout",
			fetchErr:   context.DeadlineExceeded,
			wantStatus: http.StatusGatewayTimeout,
			wantBody:   `{"error":{"code":"upstream_timeout","message":"upstream service timed out"}}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			now := time.Date(2026, 12, 18, 16, 0, 0, 0, time.UTC)
			catalogue, err := cache.NewCatalogue(newGatewayTestKV(
				func() time.Time { return now }),
				func(context.Context) ([]byte, error) { return nil, test.fetchErr },
				time.Minute,
				1<<20,
			)

			if err != nil {
				t.Fatal(err)
			}

			handler := newGatewayHandler(t, "http://customer.invalid", nil, now, catalogue)

			req := httptest.NewRequest(http.MethodGet, "/v1/plans", nil)
			req.RemoteAddr = "192.0.2.31:1234"
			req.Header.Set("Authorization", "Bearer "+signedTestToken(t, 31, now, "access"))

			res := httptest.NewRecorder()

			router := handler.Router()
			router.ServeHTTP(res, req)

			if res.Code != test.wantStatus || strings.TrimSpace(res.Body.String()) != test.wantBody {
				t.Fatalf("response = (%d, %s), want (%d, %s)", res.Code, res.Body, test.wantStatus, test.wantBody)
			}
		})
	}
}

func newTestRouter(t *testing.T, customerURL string, transport http.RoundTripper) (http.Handler, time.Time) {
	t.Helper()
	now := time.Date(2026, 12, 18, 16, 0, 0, 0, time.UTC)
	handler := newGatewayHandler(t, customerURL, transport, now, nil)
	return handler.Router(), now
}

func newGatewayHandler(t *testing.T, customerURL string, transport http.RoundTripper, now time.Time, catalogue *cache.Catalogue) *Handler {
	t.Helper()
	target, err := url.Parse(customerURL)
	if err != nil {
		t.Fatal(err)
	}

	if catalogue == nil {
		catalogue, err = cache.NewCatalogue(
			newGatewayTestKV(func() time.Time { return now }),
			func(context.Context) ([]byte, error) {
				return []byte(`[{"id":"demo-plan","name":"Demo Plan"}]`), nil
			},
			time.Minute,
			1<<20,
		)
		if err != nil {
			t.Fatal(err)
		}
	}
	verifier, err := auth.NewVerifier([]byte(TEST_JWT_SECRET), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	ipLimiter, err := ratelimit.NewFixedWindow(60, time.Minute, ratelimit.MAX_ENTRIES, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	userLimiter, err := ratelimit.NewFixedWindow(30, time.Minute, ratelimit.MAX_ENTRIES, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	handler, err := New(
		Config{
			CustomerServiceURL: target,
			UpstreamTimeout:    time.Second * 5,
			MaxBodyBytes:       1 << 20,
			Transport:          transport,
		},
		verifier, ipLimiter, userLimiter, catalogue)

	if err != nil {
		t.Fatal(err)
	}

	return handler
}

func signedTestToken(t *testing.T, customerId int64, now time.Time, tokenUse string) string {
	t.Helper()
	return signedTestTokenWithExpiry(t, customerId, now, now.Add(time.Hour), tokenUse)
}

func signedTestTokenWithExpiry(t *testing.T, customerId int64, now time.Time, expiresAt time.Time, tokenUse string) string {
	t.Helper()
	claims := jwt.MapClaims{
		"sub":       strconv.FormatInt(customerId, 10),
		"iss":       auth.ISSUER,
		"aud":       []string{auth.CUSTOMER_SERVICE, auth.GATEWAY_SERVICE},
		"iat":       now.Unix(),
		"exp":       expiresAt.Unix(),
		"jti":       fmt.Sprintf("test-token-%d", customerId),
		"token_use": tokenUse,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(TEST_JWT_SECRET))
	if err != nil {
		t.Fatal(err)
	}

	return signed
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type gatewayTestKVEntry struct {
	value     string
	expiresAt time.Time
}

type gatewayTestKV struct {
	mu      sync.Mutex
	entries map[string]gatewayTestKVEntry
	now     func() time.Time
}

func newGatewayTestKV(now func() time.Time) *gatewayTestKV {
	return &gatewayTestKV{entries: make(map[string]gatewayTestKVEntry), now: now}
}

func (m *gatewayTestKV) Get(_ context.Context, key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	entry, ok := m.entries[key]
	if !ok || !m.now().Before(entry.expiresAt) {
		delete(m.entries, key)
		return "", cache.ErrorMiss
	}
	return entry.value, nil
}

func (m *gatewayTestKV) Set(_ context.Context, key string, value string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.entries[key] = gatewayTestKVEntry{value: value, expiresAt: m.now().Add(ttl)}

	return nil
}
