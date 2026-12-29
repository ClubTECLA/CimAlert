-- name: CreateReporte :one
INSERT INTO reporte (incidente_id, es_oficial, direccion, dependencia_id)
VALUES ($1, $2, sqlc.narg(direccion), sqlc.narg(dependencia_id))
RETURNING *;

-- name: CreateLocation :one
INSERT INTO location (reporte_id, latitude, longitude, user_id)
VALUES ($1, sqlc.arg(latitude), sqlc.arg(longitude), $2)
RETURNING *;

-- name: ListLocationsByReporteId :many
SELECT *
FROM location WHERE reporte_id = $1 ORDER BY created_at;

-- name: GetReporteById :one
-- La etiqueta del incidente se trae para armar el título (reporte.Titulo).
SELECT sqlc.embed(r), i.etiqueta AS incidente_etiqueta
FROM reporte r
JOIN incidentes i ON i.id = r.incidente_id
WHERE r.id = $1;

-- name: ListMultimediaByReporteId :many
SELECT * FROM multimedia WHERE reporte_id = $1 ORDER BY created_at;

-- name: ListTagsByReporteId :many
SELECT t.id, t.nombre, rtc.count
FROM reporte_tag_counts rtc
JOIN tags t ON t.id = rtc.tag_id
WHERE rtc.reporte_id = $1
AND rtc.count > 0
ORDER BY rtc.count DESC;

-- name: GetPuntoOrigenByReporteId :one
SELECT latitude, longitude
FROM puntos_origen WHERE reporte_id = $1;

-- name: ListReportesResumen :many
SELECT r.id, r.incidente_id, r.estado_actual, r.avistamientos, r.es_oficial, r.dependencia_id,
       p.latitude, p.longitude, r.direccion, i.etiqueta AS incidente_etiqueta, r.created_at
FROM reporte r
JOIN puntos_origen p ON p.reporte_id = r.id
JOIN incidentes i ON i.id = r.incidente_id
WHERE NOT r.es_historico
AND (sqlc.narg(min_lat)::float8 IS NULL OR p.latitude >= sqlc.narg(min_lat))
AND (sqlc.narg(max_lat)::float8 IS NULL OR p.latitude <= sqlc.narg(max_lat))
AND (sqlc.narg(min_lng)::float8 IS NULL OR p.longitude >= sqlc.narg(min_lng))
AND (sqlc.narg(max_lng)::float8 IS NULL OR p.longitude <= sqlc.narg(max_lng))
ORDER BY r.created_at;

-- name: ConfirmarReportePorUsuario :execrows
-- Une al usuario al reporte y suma un avistamiento solo si no estaba unido: el
-- UNIQUE (user_id, reporte_id) hace que cada persona cuente una vez, aunque
-- repita la petición o mande dos a la vez. Quien creó el reporte ya está unido,
-- así que no se suma a sí mismo. Devuelve 0 filas si ya estaba unido.
WITH nueva AS (
    INSERT INTO users_reports (user_id, reporte_id)
    VALUES ($1, $2)
    ON CONFLICT (user_id, reporte_id) DO NOTHING
    RETURNING reporte_id
)
UPDATE reporte
SET avistamientos = avistamientos + 1
FROM nueva
WHERE reporte.id = nueva.reporte_id;

-- name: CreateUserReporte :one
INSERT INTO users_reports (user_id, reporte_id) VALUES ($1, $2) RETURNING *;

-- name: UpdateEstadoReporte :one
UPDATE reporte
SET estado_actual = $2,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListReportesPorUbicacion :many
-- sqlc no conoce las funciones de PostGIS, así que cada parámetro lleva su
-- cast explícito; sin él se generaría como interface{}.
-- ST_DWithin usa el índice GiST de puntos_origen.geom.
SELECT r.id, r.incidente_id, r.estado_actual, r.avistamientos, r.es_oficial, r.dependencia_id,
       p.latitude, p.longitude, r.direccion, i.etiqueta AS incidente_etiqueta,
       r.created_at,
       ST_Distance(p.geom, ST_MakePoint(sqlc.arg(lng)::float8, sqlc.arg(lat)::float8)::geography)::float8 AS distancia_m
FROM reporte r
JOIN puntos_origen p ON p.reporte_id = r.id
JOIN incidentes i ON i.id = r.incidente_id
WHERE NOT r.es_historico
AND ST_DWithin(p.geom, ST_MakePoint(sqlc.arg(lng)::float8, sqlc.arg(lat)::float8)::geography, sqlc.arg(radio)::float8)
AND (sqlc.narg(incidente_ids)::int[] IS NULL OR r.incidente_id = ANY(sqlc.narg(incidente_ids)::int[]))
-- estados viaja como text[]: pgx no sabe codificar el arreglo del enum estado.
AND (sqlc.narg(estados)::text[] IS NULL OR r.estado_actual = ANY(sqlc.narg(estados)::text[]::estado[]))
AND (sqlc.narg(desde)::timestamptz IS NULL OR r.created_at >= sqlc.narg(desde)::timestamptz)
ORDER BY distancia_m
LIMIT sqlc.arg(limite)::int;

-- name: ListReportesByUserId :many
-- Incluye los históricos: es el historial del usuario, no el mapa.
SELECT r.id, r.incidente_id, r.estado_actual, r.avistamientos, r.es_oficial, r.dependencia_id,
       p.latitude, p.longitude, r.direccion, i.etiqueta AS incidente_etiqueta, r.created_at
FROM users_reports ur
JOIN reporte r ON r.id = ur.reporte_id
JOIN puntos_origen p ON p.reporte_id = r.id
JOIN incidentes i ON i.id = r.incidente_id
WHERE ur.user_id = $1
ORDER BY r.created_at DESC
LIMIT sqlc.arg(limite)::int;
-- name: GetEstadoReporteForUpdate :one
SELECT estado_actual FROM reporte WHERE id = $1 FOR UPDATE;

-- name: UpdateHistoricoReporte :exec
UPDATE reporte
SET es_historico = $2,
    updated_at = now()
WHERE id = $1;

-- name: ListComentariosByReporteId :many
SELECT
    c.id,
    c.reporte_id,
    c.user_id,
    c.comentario,
    c.created_at,
    u.username,
    r.nombre AS rol_name
FROM
    comentarios c
    JOIN users u ON u.id = c.user_id
    JOIN roles r ON r.id = u.rol_id
WHERE
    c.reporte_id = $1
ORDER BY
    c.created_at;

-- name: LockTagsUsuario :exec
-- Serializa los reemplazos de tags de un mismo usuario en un mismo reporte:
-- sin esto, dos PUT simultáneos pueden dejar una mezcla de ambos conjuntos.
-- Es un lock de transacción (se suelta en el commit o rollback) y no bloquea
-- a otros usuarios ni al reporte. Una colisión del hash solo serializa de más.
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(reporte_id)::uuid::text || ':' || sqlc.arg(user_id)::uuid::text, 0));

-- name: GetIncidenteIdByReporteId :one
SELECT incidente_id FROM reporte WHERE id = $1;

-- name: LockTagsIncidenteCompartido :exec
-- Bloquea (compartido) los tags del catálogo del incidente hasta el fin de la
-- transacción, en orden de id. Editar el catálogo los bloquea en exclusiva
-- (ListTagsByIncidenteIdForUpdate): así una confirmación no se cruza con un
-- cambio de peso ni con el borrado de un tag, y los puntajes cuadran.
-- Varias confirmaciones a la vez no se bloquean entre sí.
SELECT id FROM tags
WHERE incidente_id = $1
ORDER BY id
FOR SHARE;

-- name: CountTagsByIncidenteId :one
-- Cuántos de los tag_ids pedidos son del catálogo del incidente: si no son
-- todos, alguno es de otro incidente o no existe.
SELECT count(*)::int
FROM tags
WHERE incidente_id = $1
AND id = ANY(sqlc.arg(tag_ids)::int[]);

-- name: DeleteTagsUsuarioNotIn :many
-- Quita los tags que el usuario había confirmado en el reporte y ya no
-- vienen en tag_ids. Con un arreglo vacío quita todos los suyos (no uno NULL:
-- con NULL no borraría nada). El trigger trg_update_tag_counts descuenta.
DELETE FROM incidente_tags
WHERE reporte_id = $1
AND added_by = $2
AND NOT (tag_id = ANY(sqlc.arg(tag_ids)::int[]))
RETURNING tag_id;

-- name: CreateTagsUsuario :many
-- Agrega los tags que el usuario aún no tenía; los que ya tenía los salta el
-- UNIQUE (reporte_id, tag_id, added_by), así que repetir la petición no
-- cambia nada. El trigger trg_update_tag_counts suma.
INSERT INTO incidente_tags (reporte_id, tag_id, added_by)
SELECT sqlc.arg(reporte_id)::uuid, t.tag_id, sqlc.arg(added_by)::uuid
FROM unnest(sqlc.arg(tag_ids)::int[]) AS t(tag_id)
ON CONFLICT (reporte_id, tag_id, added_by) DO NOTHING
RETURNING tag_id;

-- name: DeleteReporteById :one
-- Elimina el reporte; ON DELETE CASCADE borra comentarios, multimedia, tags,
-- ubicaciones, puntos_origen, conteos, score y users_reports. Los archivos
-- del servicio multimedia no: esos los borra el servicio después.
DELETE FROM reporte
WHERE id = $1
RETURNING id, incidente_id;

-- name: ListReportesEnArea :many
-- sqlc no conoce PostGIS: el polígono viaja como texto GeoJSON y se convierte en el servidor.
-- ST_Covers sobre geography aprovecha el índice GiST de puntos_origen.geom.
-- Mismas columnas que ListReportesResumen para reutilizar el resumen del mapa.
SELECT r.id, r.incidente_id, r.estado_actual, r.avistamientos, r.es_oficial, r.dependencia_id,
       p.latitude, p.longitude, r.direccion, i.etiqueta AS incidente_etiqueta, r.created_at
FROM reporte r
JOIN puntos_origen p ON p.reporte_id = r.id
JOIN incidentes i ON i.id = r.incidente_id
WHERE NOT r.es_historico
AND ST_Covers(ST_GeomFromGeoJSON(sqlc.arg(poligono)::text)::geography, p.geom)
ORDER BY r.created_at;

-- name: ListReportesExportar :many
-- Lo que se exporta desde el panel web. Sin datos de usuarios, comentarios ni
-- multimedia: el archivo sale del sistema. Los históricos incluyen los
-- importados de un dataset, así que solo entran si se piden.
SELECT r.id, r.created_at, i.etiqueta AS categoria, r.estado_actual, r.direccion,
       p.latitude, p.longitude, r.avistamientos, r.es_oficial, r.es_historico
FROM reporte r
JOIN puntos_origen p ON p.reporte_id = r.id
JOIN incidentes i ON i.id = r.incidente_id
WHERE (sqlc.arg(incluir_historicos)::bool OR NOT r.es_historico)
AND (NOT sqlc.arg(solo_oficiales)::bool OR r.es_oficial)
AND (sqlc.narg(incidente_ids)::int[] IS NULL OR r.incidente_id = ANY(sqlc.narg(incidente_ids)::int[]))
AND (sqlc.narg(excluir_incidente_ids)::int[] IS NULL OR r.incidente_id <> ALL(sqlc.narg(excluir_incidente_ids)::int[]))
-- estados viaja como text[]: pgx no sabe codificar el arreglo del enum estado.
AND (sqlc.narg(estados)::text[] IS NULL OR r.estado_actual = ANY(sqlc.narg(estados)::text[]::estado[]))
AND (sqlc.narg(desde)::timestamptz IS NULL OR r.created_at >= sqlc.narg(desde)::timestamptz)
AND (sqlc.narg(hasta)::timestamptz IS NULL OR r.created_at <= sqlc.narg(hasta)::timestamptz)
ORDER BY r.created_at DESC, r.id
LIMIT sqlc.arg(limite)::int;

-- name: ExisteReporte :one
SELECT EXISTS (SELECT 1 FROM reporte WHERE id = $1);

-- name: UpdateDependenciaReporte :one
UPDATE reporte
SET dependencia_id = sqlc.narg(dependencia_id),
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DesasignarReportesAbiertosPorDependencia :exec
-- Cuando el último usuario que puede gestionar una dependencia deja de serlo
-- (p. ej. su rol pasa a ciudadano), los reportes abiertos de esa dependencia se
-- quedan sin dependencia asignada para que no queden "atrapados" sin quien los
-- gestione. Los cerrados la conservan: es quién los atendió.
UPDATE reporte
SET dependencia_id = NULL, updated_at = now()
WHERE dependencia_id = $1
AND NOT es_historico
AND estado_actual NOT IN ('Resuelto', 'Descartado');

-- name: GetDependenciaById :one
SELECT id, nombre, esta_activa
FROM dependencias
WHERE id = $1;

-- name: GetReporteForUpdate :one
SELECT *
FROM reporte
WHERE id = $1
FOR UPDATE;

-- name: GetDependenciaActivaById :one
SELECT id, nombre, esta_activa
FROM dependencias
WHERE id = $1 AND esta_activa;

-- name: LockDependenciaById :one
-- Bloquea la fila de la dependencia durante la transacción para que el
-- administrador no pueda desactivarla entre el chequeo y la asignación.
SELECT id, nombre, esta_activa
FROM dependencias
WHERE id = $1
FOR UPDATE;

-- name: GetDependenciaIdByUserId :one
SELECT dependencia_id
FROM users
WHERE id = $1;

-- name: GetDependenciaIdByReporteId :one
SELECT dependencia_id
FROM reporte
WHERE id = $1;

-- name: GetReporteExportarById :one
SELECT r.id, r.created_at, i.etiqueta AS categoria, r.estado_actual, r.direccion,
       p.latitude, p.longitude, r.avistamientos, r.es_oficial, r.es_historico
FROM reporte r
JOIN puntos_origen p ON p.reporte_id = r.id
JOIN incidentes i ON i.id = r.incidente_id
WHERE r.id = $1;