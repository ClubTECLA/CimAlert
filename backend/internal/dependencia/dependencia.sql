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
-- Cuenta los usuarios activos de una dependencia cuyo rol puede gestionar
-- reportes (cualquier rol que no sea ciudadano). Un suspendido no cuenta: no
-- puede entrar a gestionarlos. Se usa para no dejar una dependencia sin
-- gerentes; hay que llamar antes a LockDependencias, para que dos bajas a la
-- vez no cuenten lo mismo.
SELECT count(*)::int
FROM users u
JOIN roles r ON r.id = u.rol_id
WHERE u.dependencia_id = $1
AND r.nombre <> 'ciudadano'
AND u.state IS DISTINCT FROM 'Suspendido';

-- name: TieneReportesAbiertos :one
-- Un reporte abierto todavía se puede gestionar: no está resuelto, descartado
-- ni en el histórico.
SELECT EXISTS (
    SELECT 1 FROM reporte
    WHERE dependencia_id = $1
    AND NOT es_historico
    AND estado_actual NOT IN ('Resuelto', 'Descartado')
);

-- name: LockDependencias :exec
-- Bloquea las dependencias hasta el final de la transacción, para que sus
-- usuarios y su estado activo no cambien entre el chequeo y la escritura. En
-- orden de id, para que dos transacciones con las mismas filas no se esperen
-- entre sí. Si también se bloquea un usuario, va antes que la dependencia; si
-- también se bloquea un reporte de la dependencia, va después.
SELECT id FROM dependencias
WHERE id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY id
FOR NO KEY UPDATE;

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
