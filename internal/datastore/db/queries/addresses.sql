-- name: GetAddressByID :one
SELECT
    address_id,
    address,
    address2,
    district,
    city_id,
    postal_code,
    phone,
    last_update
FROM
    address
WHERE
    address_id = $1;

-- name: GetAddressSummary :one
SELECT
    COUNT(address_id),
    MAX(last_update)::TIMESTAMP AS newest,
    MIN(last_update)::TIMESTAMP AS oldest
FROM
    address;
