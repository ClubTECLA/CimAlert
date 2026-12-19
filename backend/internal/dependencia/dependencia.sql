-- name: ListDependencias :many
SELECT *
FROM dependencias
WHERE esta_activa OR sqlc.arg(incluir_inactivas)::boolean
ORDER BY nombre;

-- name: GetDependenciaPorId :one
SELECT *
FROM dependencias
WHERE id = $1;

-- name: CreateDependencia :one
INSERT INTO dependencias (nombre)
VALUES (sqlc.arg(nombre))
RETURNING *;

-- name: UpdateDependencia :one
UPDATE dependencias
SET nombre = sqlc.arg(nombre),
    esta_activa = sqlc.arg(esta_activa)
WHERE id = $1
RETURNING *;

-- name: DeleteDependencia :exec
DELETE FROM dependencias
WHERE id = $1;
