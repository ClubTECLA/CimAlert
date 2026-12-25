-- Consultas para el catálogo de motivos de denuncia y las denuncias
-- de comentarios y multimedia.

-- name: ListMotivosDenuncia :many
SELECT id, nombre, descripcion, esta_activo, created_at, updated_at
FROM motivos_denuncia
WHERE esta_activo OR sqlc.arg(incluir_inactivos)::boolean
ORDER BY nombre;

-- name: GetMotivoDenunciaById :one
SELECT id, nombre, descripcion, esta_activo, created_at, updated_at
FROM motivos_denuncia
WHERE id = $1;

-- name: CreateMotivoDenuncia :one
INSERT INTO motivos_denuncia (nombre, descripcion)
VALUES (sqlc.arg(nombre), sqlc.narg(descripcion))
RETURNING id, nombre, descripcion, esta_activo, created_at, updated_at;

-- name: UpdateMotivoDenuncia :one
UPDATE motivos_denuncia
SET nombre = COALESCE(sqlc.narg(nombre), nombre),
    descripcion = COALESCE(sqlc.narg(descripcion), descripcion),
    esta_activo = COALESCE(sqlc.narg(esta_activo)::boolean, esta_activo),
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING id, nombre, descripcion, esta_activo, created_at, updated_at;

-- name: DeleteMotivoDenuncia :one
DELETE FROM motivos_denuncia
WHERE id = $1
RETURNING nombre;

-- name: LockMotivosDenunciaActivos :many
-- De los ids dados, los que existen y están activos, bloqueados hasta el final
-- de la transacción: nadie los desactiva ni los borra mientras se registra la
-- denuncia. En orden de id, para que dos denuncias no se esperen entre sí.
SELECT id
FROM motivos_denuncia
WHERE id = ANY(sqlc.arg(motivo_ids)::int[]) AND esta_activo
ORDER BY id
FOR SHARE;

-- name: LockReporteParaDenuncia :one
-- Impide que borren el reporte mientras se registra la denuncia. Va antes que
-- el contenido, en el mismo orden que el borrado de un reporte.
SELECT id FROM reporte WHERE id = $1 FOR KEY SHARE;

-- name: LockComentarioParaDenuncia :one
SELECT id
FROM comentarios
WHERE id = sqlc.arg(comentario_id) AND reporte_id = sqlc.arg(reporte_id)
FOR KEY SHARE;

-- name: LockMultimediaParaDenuncia :one
SELECT id
FROM multimedia
WHERE id = sqlc.arg(multimedia_id) AND reporte_id = sqlc.arg(reporte_id)
FOR KEY SHARE;

-- name: CreateComentarioDenuncia :one
-- Sin filas si el usuario ya había denunciado este contenido; si otra petición
-- suya lo está haciendo a la vez, espera a que termine.
INSERT INTO comentario_denuncias (comentario_id, reporte_id, user_id, detalle)
VALUES (sqlc.arg(comentario_id), sqlc.arg(reporte_id), sqlc.arg(user_id), NULLIF(sqlc.narg(detalle)::text, ''))
ON CONFLICT (comentario_id, user_id) DO NOTHING
RETURNING id, comentario_id, reporte_id, user_id, detalle, created_at;

-- name: GetComentarioDenunciaForUpdate :one
SELECT id, comentario_id, reporte_id, user_id, detalle, created_at
FROM comentario_denuncias
WHERE comentario_id = sqlc.arg(comentario_id) AND user_id = sqlc.arg(user_id)
FOR UPDATE;

-- name: UpdateComentarioDenunciaDetalle :one
-- Un detalle vacío borra el que había.
UPDATE comentario_denuncias SET detalle = NULLIF(sqlc.arg(detalle)::text, '')
WHERE id = sqlc.arg(id)
RETURNING detalle;

-- name: CreateComentarioDenunciaMotivos :many
-- Devuelve solo los motivos que la denuncia no tenía.
INSERT INTO comentario_denuncia_motivos (denuncia_id, motivo_id)
SELECT sqlc.arg(denuncia_id), unnest(sqlc.arg(motivo_ids)::int[])
ON CONFLICT (denuncia_id, motivo_id) DO NOTHING
RETURNING motivo_id;

-- name: ListMotivosDeDenunciaComentario :many
SELECT m.id, m.nombre
FROM comentario_denuncia_motivos dm
JOIN motivos_denuncia m ON m.id = dm.motivo_id
WHERE dm.denuncia_id = sqlc.arg(denuncia_id)
ORDER BY m.nombre;

-- name: CreateMultimediaDenuncia :one
-- Sin filas si el usuario ya había denunciado este contenido; si otra petición
-- suya lo está haciendo a la vez, espera a que termine.
INSERT INTO multimedia_denuncias (multimedia_id, reporte_id, user_id, detalle)
VALUES (sqlc.arg(multimedia_id), sqlc.arg(reporte_id), sqlc.arg(user_id), NULLIF(sqlc.narg(detalle)::text, ''))
ON CONFLICT (multimedia_id, user_id) DO NOTHING
RETURNING id, multimedia_id, reporte_id, user_id, detalle, created_at;

-- name: GetMultimediaDenunciaForUpdate :one
SELECT id, multimedia_id, reporte_id, user_id, detalle, created_at
FROM multimedia_denuncias
WHERE multimedia_id = sqlc.arg(multimedia_id) AND user_id = sqlc.arg(user_id)
FOR UPDATE;

-- name: UpdateMultimediaDenunciaDetalle :one
-- Un detalle vacío borra el que había.
UPDATE multimedia_denuncias SET detalle = NULLIF(sqlc.arg(detalle)::text, '')
WHERE id = sqlc.arg(id)
RETURNING detalle;

-- name: CreateMultimediaDenunciaMotivos :many
-- Devuelve solo los motivos que la denuncia no tenía.
INSERT INTO multimedia_denuncia_motivos (denuncia_id, motivo_id)
SELECT sqlc.arg(denuncia_id), unnest(sqlc.arg(motivo_ids)::int[])
ON CONFLICT (denuncia_id, motivo_id) DO NOTHING
RETURNING motivo_id;

-- name: ListMotivosDeDenunciaMultimedia :many
SELECT m.id, m.nombre
FROM multimedia_denuncia_motivos dm
JOIN motivos_denuncia m ON m.id = dm.motivo_id
WHERE dm.denuncia_id = sqlc.arg(denuncia_id)
ORDER BY m.nombre;
