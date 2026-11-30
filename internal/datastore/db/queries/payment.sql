-- name: GetPaymentByID :one
SELECT
    payment_id,
    amount,
    payment_date
FROM
    payment
WHERE
    payment_id = $1;

-- name: GetPaymentsSummary :one
SELECT
    COUNT(payment_id),
    MAX(payment_date)::TIMESTAMP AS newest,
    MIN(payment_date)::TIMESTAMP AS oldest
FROM
    payment;
