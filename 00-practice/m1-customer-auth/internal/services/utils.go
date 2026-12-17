package services

import (
	"crypto/sha256"
	"encoding/hex"
	"net/mail"
	"strings"

	"example.com/customer-auth/internal/customer"
)

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 254 {
		return "", ErrorInvalidInput
	}

	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return "", ErrorInvalidInput
	}

	return email, nil
}

func profileOf(record customer.Record) customer.Profile {
	return customer.Profile{
		ID:    record.ID,
		Email: record.Email,
		Name:  record.Name,
	}
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
