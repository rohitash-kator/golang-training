package services

import (
	"context"
	"time"

	"example.com/customer-auth/internal/customer"
)

type Store interface {
	CreateCustomer(context.Context, string, string, string) (customer.Record, error)
	CustomerByEmail(context.Context, string) (customer.Record, error)
	CustomerById(context.Context, int64) (customer.Record, error)
	ListSubscribedPlans(context.Context, int64) ([]customer.Plan, error)
	SaveRefreshToken(context.Context, string, int64, time.Time) error
	RotateRefreshToken(context.Context, string, int64, string, time.Time) error
	RevokeRefreshToken(context.Context, string, int64) error
}
