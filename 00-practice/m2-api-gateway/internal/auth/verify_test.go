package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const VERIFIER_TEST_SECRET = "m2-test-only-signing-key-with-at-least-32-bytes"

func TestVerifierRequiresExpectedClaimsAndTokenUse(t *testing.T) {
	now := time.Date(2026, 12, 18, 8, 30, 0, 0, time.UTC)
	verifier, err := NewVerifier([]byte(VERIFIER_TEST_SECRET), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	valid := testToken(t, jwt.SigningMethodHS256, map[string]any{
		"sub":       "42",
		"iss":       ISSUER,
		"aud":       []string{CUSTOMER_SERVICE, GATEWAY_SERVICE},
		"exp":       now.Add(time.Hour).Unix(),
		"jti":       "test-token",
		"token_use": TOKEN_USE_ACCESS,
	})
	identity, err := verifier.Verify(valid, TOKEN_USE_ACCESS)
	if err != nil || identity.CustomerID != 42 || identity.TokenUse != TOKEN_USE_ACCESS {
		t.Fatalf("verified identity = %+v, error %v", identity, err)
	}

	tests := []struct {
		name   string
		claims map[string]any
		method jwt.SigningMethod
	}{
		{
			name: "wrong issuer",
			claims: map[string]any{
				"sub":       "42",
				"iss":       "ISSUER",
				"aud":       []string{CUSTOMER_SERVICE, GATEWAY_SERVICE},
				"exp":       now.Add(time.Hour).Unix(),
				"jti":       "test-token",
				"token_use": TOKEN_USE_ACCESS,
			},
			method: jwt.SigningMethodHS256,
		},
		{
			name: "missing gateway audience",
			claims: map[string]any{
				"sub":       "42",
				"iss":       ISSUER,
				"aud":       []string{CUSTOMER_SERVICE},
				"exp":       now.Add(time.Hour).Unix(),
				"jti":       "test-token",
				"token_use": TOKEN_USE_ACCESS,
			},
			method: jwt.SigningMethodHS256,
		},
		{
			name: "refresh token",
			claims: map[string]any{
				"sub":       "42",
				"iss":       ISSUER,
				"aud":       []string{CUSTOMER_SERVICE, GATEWAY_SERVICE},
				"exp":       now.Add(time.Hour).Unix(),
				"jti":       "test-token",
				"token_use": TOKEN_USE_REFRESH,
			},
			method: jwt.SigningMethodHS256,
		},
		{
			name: "alternate signing algorithm",
			claims: map[string]any{
				"sub":       "42",
				"iss":       ISSUER,
				"aud":       []string{CUSTOMER_SERVICE, GATEWAY_SERVICE},
				"exp":       now.Add(time.Hour).Unix(),
				"jti":       "test-token",
				"token_use": TOKEN_USE_ACCESS,
			},
			method: jwt.SigningMethodHS384,
		},
		{
			name: "expired token",
			claims: map[string]any{
				"sub":       "42",
				"iss":       ISSUER,
				"aud":       []string{CUSTOMER_SERVICE, GATEWAY_SERVICE},
				"exp":       now.Add(-time.Second).Unix(),
				"jti":       "test-token",
				"token_use": TOKEN_USE_ACCESS,
			},
			method: jwt.SigningMethodHS256,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			raw := testToken(t, test.method, test.claims)
			if _, err := verifier.Verify(raw, TOKEN_USE_ACCESS); err == nil {
				t.Fatal("invalid token was accepted")
			}
		})
	}
	noneToken, err := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"sub":       "42",
		"iss":       ISSUER,
		"aud":       []string{CUSTOMER_SERVICE, GATEWAY_SERVICE},
		"exp":       now.Add(time.Hour).Unix(),
		"jti":       "test-token",
		"token_use": TOKEN_USE_ACCESS,
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verifier.Verify(noneToken, TOKEN_USE_ACCESS); err == nil {
		t.Fatal("none-algorithm token was accepted")
	}
}

func testToken(t *testing.T, method jwt.SigningMethod, claims map[string]any) string {
	t.Helper()
	raw, err := jwt.NewWithClaims(method, jwt.MapClaims(claims)).SignedString([]byte(VERIFIER_TEST_SECRET))
	if err != nil {
		t.Fatalf("sign test token: %v", err)
	}

	return raw
}
