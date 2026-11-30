-- name: GetFilmByID :one
SELECT
    film_id,
    title,
    description,
    release_year,
    rating,
    last_update
FROM
    film
WHERE
    film_id = $1;

-- name: GetFilmsSummary :one
SELECT
    COUNT(film_id),
    MAX(last_update)::TIMESTAMP AS newest,
    MIN(last_update)::TIMESTAMP AS oldest
FROM
    film;
