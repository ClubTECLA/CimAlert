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

-- name: CountGerentesByDependenciaId :one
-- Cuenta los usuarios de una dependencia cuyo rol puede gestionar reportes
-- (cualquier rol que no sea ciudadano). Se usa para evitar dejar una
-- dependencia sin gerentes al cambiar el rol de su último gerente.
SELECT count(*)::int
FROM users u
JOIN roles r ON r.id = u.rol_id
WHERE u.dependencia_id = $1
AND r.nombre <> 'ciudadano';

-- name: CountOtrosGerentesElegiblesByDependenciaId :one
-- Cuenta los gerentes elegibles (no suspendidos, rol gestor) de una
-- dependencia, excluyendo al usuario dado. Se usa al degradar un gerente para
-- saber si queda al menos otro gerente que pueda gestionar los reportes.
SELECT count(*)::int
FROM users u
JOIN roles r ON r.id = u.rol_id
WHERE u.dependencia_id = $1
AND u.id <> $2
AND r.nombre <> 'ciudadano'
AND u.state IS DISTINCT FROM 'Suspendido';

-- name: GetRolNombreDeUsuario :one
SELECT r.nombre
FROM users u
JOIN roles r ON r.id = u.rol_id
WHERE u.id = $1;

-- name: AsignarDependenciaUsuario :one
UPDATE users
SET dependencia_id = $1, updated_at = now()
WHERE id = $2
RETURNING id, email, phone, username, rol_id, password_hash, created_at, updated_at, password_changed_at, state, terminos_version, terminos_aceptados_at, dependencia_id;

-- name: DesasignarDependenciaUsuario :one
UPDATE users
SET dependencia_id = NULL, updated_at = now()
WHERE id = $1
RETURNING id, email, phone, username, rol_id, password_hash, created_at, updated_at, password_changed_at, state, terminos_version, terminos_aceptados_at, dependencia_id;
