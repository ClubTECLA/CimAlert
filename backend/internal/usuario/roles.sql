-- name: GetDefaultRole :one
SELECT * FROM roles
WHERE nombre = 'ciudadano';

-- name: ListRoles :many
SELECT id, nombre
FROM roles
ORDER BY id;

-- name: GetRolByNombre :one
SELECT id, nombre FROM roles WHERE nombre = $1;

-- name: GetRolByID :one
SELECT id, nombre
FROM roles
WHERE id = $1;

-- name: CreateRole :one
INSERT INTO roles (nombre)
VALUES ($1)
RETURNING id, nombre;

-- name: UpdateRole :one
UPDATE roles
SET nombre = $2
WHERE id = $1
RETURNING id, nombre;

-- name: DeleteRole :execrows
DELETE FROM roles
WHERE id = $1;

-- name: GetRolByIDForUpdate :one
SELECT id, nombre
FROM roles
WHERE id = $1
FOR UPDATE;

-- name: RoleHasUsers :one
SELECT EXISTS (
    SELECT 1
    FROM users
    WHERE rol_id = $1
);