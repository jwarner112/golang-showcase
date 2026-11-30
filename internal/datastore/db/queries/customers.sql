-- name: GetCustomerByID :one
SELECT
    customer_id,
    first_name,
    last_name,
    email,
    last_update
FROM
    customer
WHERE
    customer_id = $1;

-- name: GetCustomersSummary :one
SELECT
    COUNT(customer_id),
    MAX(last_update)::TIMESTAMP AS newest,
    MIN(last_update)::TIMESTAMP AS oldest
FROM
    customer;
