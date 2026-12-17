package customer

import "errors"

var ErrorDuplicateEmail = errors.New("customer email already exist")
var ErrorCustomerNotFound = errors.New("customer not found")
var ErrorRefreshTokenNotFound = errors.New("refresh token not found")

type Record struct {
	ID       int64
	Email    string
	Password string
	Name     string
}

type Profile struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type Plan struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
