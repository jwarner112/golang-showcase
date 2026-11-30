-- name: GetStaffByID :one
SELECT
    staff_id,
    first_name,
    last_name,
    email,
    username,
    last_update
FROM
    staff
WHERE
    staff_id = $1;

-- name: GetStaffSummary :one
SELECT
    COUNT(staff_id),
    MAX(last_update)::TIMESTAMP AS newest,
    MIN(last_update)::TIMESTAMP AS oldest
FROM
    staff;
