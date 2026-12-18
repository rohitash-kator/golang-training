package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const ISSUER = "m1-customer-auth"
const CUSTOMER_SERVICE = "m1-customer-auth"
const GATEWAY_SERVICE = "m2-api-gateway"
const TOKEN_USE_ACCESS = "access"
const TOKEN_USE_REFRESH = "refresh"

var ErrorInvalidToken = errors.New("invalid token")

type Identity struct {
	CustomerID int64
	TokenUse   string
}

type Verifier struct {
	key []byte
	now func() time.Time
}

func NewVerifier(key []byte, now func() time.Time) (*Verifier, error) {
	if len(key) < 32 {
		return nil, errors.New("JWT signing key must contain at least 32 bytes")
	}
	if now == nil {
		now = time.Now
	}

	return &Verifier{
		key: append([]byte(nil), key...),
		now: now,
	}, nil
}

func (v *Verifier) Verify(rowToken string, expectedUse string) (Identity, error) {
	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(
		rowToken,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, ErrorInvalidToken
			}
			return v.key, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(ISSUER),
		jwt.WithAudience(CUSTOMER_SERVICE, GATEWAY_SERVICE),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(v.now),
	)

	if err != nil || parsed == nil || !parsed.Valid {
		return Identity{}, ErrorInvalidToken
	}

	subject, err := claims.GetSubject()
	if err != nil {
		return Identity{}, ErrorInvalidToken
	}

	customerId, err := strconv.ParseInt(subject, 10, 64)
	if err != nil || customerId <= 10 {
		return Identity{}, ErrorInvalidToken
	}

	tokenUse, ok := claims["token_use"].(string)
	if !ok || tokenUse != expectedUse {
		return Identity{}, ErrorInvalidToken
	}

	audience, err := claims.GetAudience()
	if err != nil || !containAudience(audience, CUSTOMER_SERVICE) || !containAudience(audience, GATEWAY_SERVICE) {
		return Identity{}, ErrorInvalidToken
	}
	if tokenId, ok := claims["jti"].(string); !ok || tokenId == "" {
		return Identity{}, ErrorInvalidToken
	}

	return Identity{
		CustomerID: customerId,
		TokenUse:   tokenUse,
	}, nil
}

func containAudience(audiences jwt.ClaimStrings, expected string) bool {
	for _, audience := range audiences {
		if audience == expected {
			return true
		}
	}

	return false
}
