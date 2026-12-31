-- name: GetPlanet :one
SELECT * FROM planets
WHERE id = $1 LIMIT 1;
-- name: ListPlanets :many
SELECT * FROM planets
ORDER BY distance_from_sun;
-- name: CreatePlanet :one
INSERT INTO planets (
    diameter, distance_from_sun, average_surface_temperature, composition
) VALUES (
$1, $2, $3, $4
)
RETURNING *;
-- name: UpdatePlanet :exec
UPDATE planets
set diameter = $2,
    distance_from_sun = $3,
    average_surface_temperature = $4,
    composition = $5
WHERE id = $1
RETURNING *;
-- name: DeletePlanet :exec
DELETE FROM planets
WHERE id = $1;