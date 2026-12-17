package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"example.com/customer-auth/internal/customer"
	"example.com/customer-auth/internal/dbgen"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool    *pgxpool.Pool
	queries *dbgen.Queries
}

func OpenPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping PostgreSQl: %w", err)
	}
	return pool, nil
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool:    pool,
		queries: dbgen.New(pool),
	}
}

func (r *Repository) CreateCustomer(ctx context.Context, email string, passwordHash string, name string) (customer.Record, error) {
	row, err := r.queries.CreateCustomer(ctx, dbgen.CreateCustomerParams{
		Email:    email,
		Password: passwordHash,
		Name:     name,
	})

	if errors.Is(err, pgx.ErrNoRows) {
		return customer.Record{}, customer.ErrorDuplicateEmail
	}
	if err != nil {
		return customer.Record{}, fmt.Errorf("create customer: %w", err)
	}
	return toRecord(row), err
}

func (r *Repository) CustomerByEmail(ctx context.Context, email string) (customer.Record, error) {
	row, err := r.queries.GetCustomerByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return customer.Record{}, customer.ErrorCustomerNotFound
	}
	if err != nil {
		return customer.Record{}, fmt.Errorf("find customer by email: %w", err)
	}

	return toRecord(row), nil
}

func (r *Repository) CustomerById(ctx context.Context, id int64) (customer.Record, error) {
	row, err := r.queries.GetCustomerById(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return customer.Record{}, customer.ErrorCustomerNotFound
	}
	if err != nil {
		return customer.Record{}, fmt.Errorf("find customer by id: %w", err)
	}

	return toRecord(row), nil
}

func (r *Repository) ListSubscribedPlans(ctx context.Context, customerId int64) ([]customer.Plan, error) {
	rows, err := r.queries.ListSubscribedPlans(ctx, customerId)
	if err != nil {
		return nil, fmt.Errorf("list subscribed plans: %w", err)
	}
	plans := make([]customer.Plan, 0, len(rows))
	for _, row := range rows {
		plans = append(plans, customer.Plan{ID: row.ID, Name: row.Name})
	}
	return plans, nil
}

func (r *Repository) SaveRefreshToken(ctx context.Context, tokenHash string, customerId int64, expiresAt time.Time) error {
	query := `
	INSERT INTO refresh_tokens (token, customer_id, expires_at)
	VALUES ($1, $2, $3)
	`

	_, err := r.pool.Exec(ctx, query, tokenHash, customerId, expiresAt)
	if err != nil {
		return fmt.Errorf("save refresh token: %w", err)
	}

	return nil
}

func (r *Repository) RotateRefreshToken(ctx context.Context, oldHash string, customerId int64, newHash string, expiresAt time.Time) error {
	var rotatedCustomerId int64

	query := `
	WITH consumed AS (
		DELETE FROM refresh_tokens
		WHERE token = $1 AND customer_id = $2 AND expires_at > now()
		RETURNING customer_id
	)
	INSERT INTO refresh_tokens (token, customer_id, expires_at)
	SELECT $3, customer_id, $4 FROM consumed
	RETURNING customer_id
	`

	err := r.pool.QueryRow(ctx, query, oldHash, customerId, newHash, expiresAt).Scan(&rotatedCustomerId)
	if errors.Is(err, pgx.ErrNoRows) {
		return customer.ErrorRefreshTokenNotFound
	}

	if err != nil {
		return fmt.Errorf("rotate refresh token: %w", err)
	}
	if rotatedCustomerId != customerId {
		return customer.ErrorRefreshTokenNotFound
	}

	return nil
}

func (r *Repository) RevokeRefreshToken(ctx context.Context, tokenHash string, customerId int64) error {
	query := `
	DELETE FROM refresh_tokens
	WHERE token = $1 AND customer_id = $2
	`
	tag, err := r.pool.Exec(ctx, query, tokenHash, customerId)
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return customer.ErrorRefreshTokenNotFound
	}

	return nil
}

func (r *Repository) SeedDemo(ctx context.Context, passwordHash string) error {
	record, err := r.CustomerByEmail(ctx, "demo@test.com")
	if errors.Is(err, customer.ErrorCustomerNotFound) {
		record, err = r.CreateCustomer(ctx, "demo@test.com", passwordHash, "Demo Test Customer")
		if errors.Is(err, customer.ErrorDuplicateEmail) {
			record, err = r.CustomerByEmail(ctx, "demo@test.com")
		}
	}
	if err != nil {
		return fmt.Errorf("seed demo customer: %w", err)
	}

	err = r.queries.CreateDemoSubscription(ctx, dbgen.CreateDemoSubscriptionParams{
		CustomerID: record.ID,
		PlanID:     "demo-test-plan",
		PlanName:   "Demo Test Plan",
	})
	if err != nil {
		return fmt.Errorf("seed demo subscription: %w", err)
	}
	return nil
}

func toRecord(row dbgen.Customer) customer.Record {
	return customer.Record{
		ID:       row.ID,
		Email:    row.Email,
		Password: row.Password,
		Name:     row.Name,
	}
}
