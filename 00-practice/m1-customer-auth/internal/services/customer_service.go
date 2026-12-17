package services

import (
	"context"

	"example.com/customer-auth/internal/customer"
)

type CustomerService struct {
	store Store
}

func NewCustomerService(store Store) *CustomerService {
	return &CustomerService{store: store}
}

func (service *CustomerService) Profile(ctx context.Context, customerId int64) (customer.Profile, error) {
	record, err := service.store.CustomerById(ctx, customerId)
	if err != nil {
		return customer.Profile{}, err
	}

	return profileOf(record), nil
}

func (service *CustomerService) Subscriptions(ctx context.Context, customerId int64) ([]customer.Plan, error) {
	plans, err := service.store.ListSubscribedPlans(ctx, customerId)
	if err != nil {
		return nil, err
	}
	return plans, nil
}
