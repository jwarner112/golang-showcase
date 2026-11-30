-- name: GetStoreByID :one
SELECT
    store_id,
    last_update
FROM
    store
WHERE
    store_id = $1;

-- name: GetStoresSummary :one
SELECT
    COUNT(store_id),
    MAX(last_update)::TIMESTAMP AS newest,
    MIN(last_update)::TIMESTAMP AS oldest
FROM
    store;
