package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const ISSUER = "m1-customer-auth"
const CUSTOMER_SERVICE = "m1-customer-auth"
const GATEWAY_SERVICE = "m2-api-gateway"
const ACCESS_LIFETIME = time.Hour * 2
const REFRESH_LIFETIME = time.Hour * 24 * 30
const TOKEN_USE_ACCESS = "access"
const TOKEN_USE_REFRESH = "refresh"

var ErrorInvalidToken = errors.New("invalid token")

type Identity struct {
	CustomerID int64
	JTI        string
	ExpiresAt  time.Time
	TokenUse   string
}

type TokenPair struct {
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token"`
	TokenType        string    `json:"token_type"`
	AccessExpiresIn  int64     `json:"access_expires_in"`
	RefreshExpiresIn int64     `json:"refresh_expires_in"`
	RefreshExpiresAt time.Time `json:"-"`
}

type TokenManager struct {
	key []byte
	now func() time.Time
}

func NewTokenManager(key []byte, now func() time.Time) (*TokenManager, error) {
	if len(key) < 32 {
		return nil, errors.New("JWT signing key must contain at least 32 bytes")
	}
	if now == nil {
		now = time.Now
	}
	return &TokenManager{key: append([]byte(nil), key...), now: now}, nil
}

func (m *TokenManager) IssuePair(customerId int64) (TokenPair, error) {
	now := m.now()
	access, _, err := m.issue(customerId, TOKEN_USE_ACCESS, now.Add(ACCESS_LIFETIME))
	if err != nil {
		return TokenPair{}, err
	}
	refresh, _, err := m.issue(customerId, TOKEN_USE_REFRESH, now.Add(REFRESH_LIFETIME))
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		AccessToken:      access,
		RefreshToken:     refresh,
		TokenType:        "Bearer",
		AccessExpiresIn:  int64(ACCESS_LIFETIME.Seconds()),
		RefreshExpiresIn: int64(REFRESH_LIFETIME.Seconds()),
		RefreshExpiresAt: now.Add(REFRESH_LIFETIME),
	}, nil
}

func (m *TokenManager) issue(customerId int64, use string, expiresAt time.Time) (string, string, error) {
	randomId := make([]byte, 16)

	if _, err := rand.Read(randomId); err != nil {
		return "", "", err
	}
	jti := hex.EncodeToString(randomId)
	now := m.now()
	claims := jwt.MapClaims{
		"sub":       strconv.FormatInt(customerId, 10),
		"iss":       ISSUER,
		"aud":       []string{CUSTOMER_SERVICE, GATEWAY_SERVICE},
		"iat":       now.Unix(),
		"exp":       expiresAt.Unix(),
		"jti":       jti,
		"token_use": use,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.key)
	if err != nil {
		return "", "", err
	}
	return signed, jti, nil
}

func (m *TokenManager) Verify(rawToken string, expectedUse string) (Identity, error) {
	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(
		rawToken,
		claims,
		func(t *jwt.Token) (any, error) {
			if t.Method != jwt.SigningMethodHS256 {
				return nil, ErrorInvalidToken
			}
			return m.key, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(ISSUER),
		jwt.WithAudience(CUSTOMER_SERVICE, GATEWAY_SERVICE),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(m.now),
	)
	if err != nil || parsed == nil || !parsed.Valid {
		return Identity{}, ErrorInvalidToken
	}

	subject, err := claims.GetSubject()
	if err != nil {
		return Identity{}, ErrorInvalidToken
	}

	customerId, err := strconv.ParseInt(subject, 10, 64)
	if err != nil || customerId <= 0 {
		return Identity{}, ErrorInvalidToken
	}

	jti, ok := claims["jti"].(string)
	if !ok || jti == "" {
		return Identity{}, ErrorInvalidToken
	}

	tokenUse, ok := claims["token_use"].(string)
	if !ok || tokenUse != expectedUse {
		return Identity{}, ErrorInvalidToken
	}

	audiences, err := claims.GetAudience()
	if err != nil || !hasAudience(audiences, CUSTOMER_SERVICE) || !hasAudience(audiences, GATEWAY_SERVICE) {
		return Identity{}, ErrorInvalidToken
	}

	expiresAt, err := claims.GetExpirationTime()
	if err != nil || expiresAt == nil {
		return Identity{}, ErrorInvalidToken
	}

	return Identity{
		CustomerID: customerId,
		JTI:        jti,
		ExpiresAt:  expiresAt.Time,
		TokenUse:   tokenUse,
	}, nil
}

func hasAudience(audiences jwt.ClaimStrings, expected string) bool {
	for _, audience := range audiences {
		if audience == expected {
			return true
		}
	}
	return false
}
