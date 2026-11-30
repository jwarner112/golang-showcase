-- name: GetActorByID :one
SELECT
    actor_id,
    first_name,
    last_name,
    last_update
FROM
    actor
WHERE
    actor_id = $1;

-- name: GetActorSummary :one
SELECT
    COUNT(actor_id),
    MAX(last_update)::TIMESTAMP AS newest,
    MIN(last_update)::TIMESTAMP AS oldest
FROM
    actor;
