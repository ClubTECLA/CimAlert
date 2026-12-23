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

-- name: DeleteMotivoDenuncia :execrows
DELETE FROM motivos_denuncia
WHERE id = $1;

-- name: ListMotivosDenunciaByIds :many
SELECT id, nombre, descripcion, esta_activo, created_at, updated_at
FROM motivos_denuncia
WHERE id = ANY(sqlc.arg(motivo_ids)::int[]);

-- name: GetComentarioPertenecienteAReporte :one
SELECT c.id, c.reporte_id
FROM comentarios c
WHERE c.id = sqlc.arg(comentario_id)
  AND c.reporte_id = sqlc.arg(reporte_id);

-- name: GetComentarioDenunciaByUsuario :one
SELECT id, comentario_id, reporte_id, user_id, detalle, created_at
FROM comentario_denuncias
WHERE comentario_id = sqlc.arg(comentario_id)
  AND user_id = sqlc.arg(user_id);

-- name: CreateComentarioDenuncia :one
INSERT INTO comentario_denuncias (comentario_id, reporte_id, user_id, detalle)
VALUES (sqlc.arg(comentario_id), sqlc.arg(reporte_id), sqlc.arg(user_id), sqlc.narg(detalle))
RETURNING id, comentario_id, reporte_id, user_id, detalle, created_at;

-- name: CreateComentarioDenunciaMotivos :exec
INSERT INTO comentario_denuncia_motivos (denuncia_id, motivo_id)
SELECT sqlc.arg(denuncia_id), unnest(sqlc.arg(motivo_ids)::int[])
ON CONFLICT (denuncia_id, motivo_id) DO NOTHING;

-- name: ListMotivosDeDenunciaComentario :many
SELECT m.id, m.nombre, m.descripcion, m.esta_activo, m.created_at, m.updated_at
FROM comentario_denuncia_motivos cdm
JOIN motivos_denuncia m ON m.id = cdm.motivo_id
WHERE cdm.denuncia_id = sqlc.arg(denuncia_id)
ORDER BY m.nombre;

-- name: GetMultimediaDenunciaByUsuario :one
-- Reusa GetMultimediaDeReporte de multimedia.sql para validar pertenencia.
SELECT id, multimedia_id, reporte_id, user_id, detalle, created_at
FROM multimedia_denuncias
WHERE multimedia_id = sqlc.arg(multimedia_id)
  AND user_id = sqlc.arg(user_id);

-- name: CreateMultimediaDenuncia :one
INSERT INTO multimedia_denuncias (multimedia_id, reporte_id, user_id, detalle)
VALUES (sqlc.arg(multimedia_id), sqlc.arg(reporte_id), sqlc.arg(user_id), sqlc.narg(detalle))
RETURNING id, multimedia_id, reporte_id, user_id, detalle, created_at;

-- name: CreateMultimediaDenunciaMotivos :exec
INSERT INTO multimedia_denuncia_motivos (denuncia_id, motivo_id)
SELECT sqlc.arg(denuncia_id), unnest(sqlc.arg(motivo_ids)::int[])
ON CONFLICT (denuncia_id, motivo_id) DO NOTHING;

-- name: ListMotivosDeDenunciaMultimedia :many
SELECT m.id, m.nombre, m.descripcion, m.esta_activo, m.created_at, m.updated_at
FROM multimedia_denuncia_motivos cdm
JOIN motivos_denuncia m ON m.id = cdm.motivo_id
WHERE cdm.denuncia_id = sqlc.arg(denuncia_id)
ORDER BY m.nombre;
