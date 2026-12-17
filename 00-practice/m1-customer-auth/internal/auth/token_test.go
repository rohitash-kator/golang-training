package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const TEST_SIGNING_KEY = "test-only-signing-key-with-at-least-32-bytes"

func TestTokenVerificationRejectsTamperedExpiredAndWrongAlgorithmTokens(t *testing.T) {
	now := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	manager, err := NewTokenManager([]byte(TEST_SIGNING_KEY), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	pair, err := manager.IssuePair(42)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := manager.Verify(pair.AccessToken+"tampered", TOKEN_USE_ACCESS); !errors.Is(err, ErrorInvalidToken) {
		t.Fatalf("tampered token error = %v, want ErrorInvalidToken", err)
	}

	wrongMethod := jwt.NewWithClaims(jwt.SigningMethodHS384, jwt.MapClaims{
		"sub":       "42",
		"iss":       ISSUER,
		"aud":       []string{CUSTOMER_SERVICE, GATEWAY_SERVICE},
		"iat":       now.Unix(),
		"exp":       now.Add(time.Hour).Unix(),
		"jti":       "wrong-method",
		"token_use": TOKEN_USE_ACCESS,
	})
	wrongMethodToken, err := wrongMethod.SignedString([]byte(TEST_SIGNING_KEY))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Verify(wrongMethodToken, TOKEN_USE_ACCESS); !errors.Is(err, ErrorInvalidToken) {
		t.Fatalf("HS384 token error = %v, want ErrorInvalidToken", err)
	}

	noneToken, err := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"sub": "42", "iss": ISSUER, "aud": []string{CUSTOMER_SERVICE, GATEWAY_SERVICE},
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(), "jti": "none", "token_use": TOKEN_USE_ACCESS,
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Verify(noneToken, TOKEN_USE_ACCESS); !errors.Is(err, ErrorInvalidToken) {
		t.Fatalf("none-algorithm token error = %v, want ErrorInvalidToken", err)
	}

	now = now.Add(3 * time.Hour)
	if _, err := manager.Verify(pair.AccessToken, TOKEN_USE_ACCESS); !errors.Is(err, ErrorInvalidToken) {
		t.Fatalf("expired token error = %v, want ErrorInvalidToken", err)
	}
}

func TestTokenVerificationRequiresIssuerAudienceAndUse(t *testing.T) {
	now := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	manager, err := NewTokenManager([]byte(TEST_SIGNING_KEY), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		claims jwt.MapClaims
	}{
		{
			name: "wrong issuer",
			claims: jwt.MapClaims{
				"sub": "42", "iss": "other", "aud": []string{CUSTOMER_SERVICE, GATEWAY_SERVICE},
				"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(), "jti": "id", "token_use": TOKEN_USE_ACCESS,
			},
		},
		{
			name: "missing gateway audience",
			claims: jwt.MapClaims{
				"sub": "42", "iss": ISSUER, "aud": []string{CUSTOMER_SERVICE},
				"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(), "jti": "id", "token_use": TOKEN_USE_ACCESS,
			},
		},
		{
			name: "wrong token use",
			claims: jwt.MapClaims{
				"sub": "42", "iss": ISSUER, "aud": []string{CUSTOMER_SERVICE, GATEWAY_SERVICE},
				"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(), "jti": "id", "token_use": TOKEN_USE_REFRESH,
			},
		},
		{
			name: "missing expiration",
			claims: jwt.MapClaims{
				"sub": "42", "iss": ISSUER, "aud": []string{CUSTOMER_SERVICE, GATEWAY_SERVICE},
				"iat": now.Unix(), "jti": "id", "token_use": TOKEN_USE_ACCESS,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, test.claims).SignedString([]byte(TEST_SIGNING_KEY))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := manager.Verify(token, TOKEN_USE_ACCESS); !errors.Is(err, ErrorInvalidToken) {
				t.Fatalf("token error = %v, want ErrorInvalidToken", err)
			}
		})
	}
}
