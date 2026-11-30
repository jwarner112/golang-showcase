-- name: GetCategoryByID :one
SELECT
    category_id,
    name,
    last_update
FROM
    category
WHERE
    category_id = $1;

-- name: GetCategorySummary :one
SELECT
    COUNT(category_id),
    MAX(last_update)::TIMESTAMP AS newest,
    MIN(last_update)::TIMESTAMP AS oldest
FROM
    category;
