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
SET nombre = COALESCE(sqlc.narg(nombre), nombre),
    esta_activa = COALESCE(sqlc.narg(esta_activa), esta_activa)
WHERE id = $1
RETURNING *;

-- name: DeleteDependencia :execrows
DELETE FROM dependencias
WHERE id = $1;

-- name: CountUsuariosByDependenciaId :one
SELECT count(*)::int
FROM users
WHERE dependencia_id = $1;
