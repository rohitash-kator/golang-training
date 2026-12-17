package services

import "errors"

var ErrorInvalidInput = errors.New("invalid input")
var ErrorInvalidCredentials = errors.New("invalid credentials")
var ErrorUnauthorized = errors.New("unauthorized")
