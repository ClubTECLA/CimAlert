-- name: GetDefaultRole :one
SELECT * FROM roles
WHERE nombre = 'ciudadano';

-- name: ListRoles :many
SELECT id, nombre
FROM roles
ORDER BY id;

-- name: GetRolByNombre :one
SELECT id, nombre FROM roles WHERE nombre = $1;