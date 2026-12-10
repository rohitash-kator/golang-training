package utils

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const SECRET_KEY = "your-32-byte-secret-key-goes-here!"

func GenerateToken(email string, userId int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email":  email,
		"userId": userId,
		"exp":    time.Now().Add(time.Hour * 2).Unix(),
	})

	return token.SignedString([]byte(SECRET_KEY))
}

func VerifyToken(token string) (int64, error) {
	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (any, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)

		if !ok {
			return "", errors.New("Invalid JWT Singing method")
		}

		return []byte(SECRET_KEY), nil
	})

	if err != nil {
		fmt.Println(err)
		return 0, errors.New("Could not parse error")
	}

	isValidToken := parsedToken.Valid

	if !isValidToken {
		return 0, errors.New("Invalid Token!")
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)

	if !ok {
		return 0, errors.New("Invalid token claims")
	}

	// email := string(claims["email"].(string))
	userId := int64((claims["userId"]).(float64))

	return userId, nil
}
