-- name: CreateCustomer :one
INSERT INTO customers (email, password, name)
VALUES ($1, $2, $3)
ON CONFLICT (email) DO NOTHING
RETURNING id, email, password, name, created_at;

-- name: GetCustomerByEmail :one
SELECT id, email, password, name, created_at
FROM customers
WHERE email = $1;

-- name: GetCustomerById :one
SELECT id, email, password, name, created_at
FROM customers
WHERE id = $1;

-- name: ListSubscribedPlans :many
SELECT plan_id AS id, plan_name AS name
FROM customer_subscriptions
WHERE customer_id = $1
ORDER BY plan_id;

-- name: CreateDemoSubscription :exec
INSERT INTO customer_subscriptions (customer_id, plan_id, plan_name)
VALUES ($1, $2, $3)
ON CONFLICT (customer_id, plan_id) DO NOTHING;