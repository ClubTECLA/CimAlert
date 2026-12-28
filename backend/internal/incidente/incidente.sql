-- name: CreateIncidente :one
INSERT INTO incidentes (nombre, etiqueta, tiempo_limite, radio, esta_activo, color, icono)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateIncidente :one
UPDATE incidentes
SET
    etiqueta = $2,
    tiempo_limite = $3,
    radio = $4,
    esta_activo = $5,
    color = $6,
    icono = $7
WHERE id = $1
RETURNING *;

-- name: CreateTag :one
INSERT INTO tags (incidente_id, nombre, peso)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetIncidenteById :one
SELECT * FROM incidentes WHERE id = $1;

-- Sube la versión del catálogo de tags del incidente. Va en la misma
-- transacción que el cambio, con el incidente bloqueado.
-- name: IncrementarVersionTags :one
UPDATE incidentes
SET version_tags = version_tags + 1
WHERE id = $1
RETURNING version_tags;

-- name: GetIncidenteByIdForUpdate :one
SELECT * FROM incidentes WHERE id = $1 FOR UPDATE;

-- Los inactivos solo se incluyen si se piden (p. ej. para una pantalla de
-- administración).
-- name: ListIncidentes :many
SELECT * FROM incidentes
WHERE esta_activo OR sqlc.arg(incluir_inactivos)::boolean
ORDER BY nombre;

-- name: ListTagsByIncidenteId :many
SELECT * FROM tags
WHERE incidente_id = $1
ORDER BY id;

-- Los tags de varios incidentes en una sola consulta, para no hacer una por
-- incidente al listar.
-- name: ListTagsByIncidenteIds :many
SELECT * FROM tags
WHERE incidente_id = ANY(sqlc.arg(incidente_ids)::int[])
ORDER BY incidente_id, id;

-- Los tags del incidente, bloqueados hasta el fin de la transacción y en
-- orden de id. Las confirmaciones de tags en reportes toman un FOR SHARE
-- sobre los mismos tags (LockTagsIncidenteCompartido), así que mientras se
-- edita el catálogo ninguna confirmación de esos tags entra a medias: la que
-- llegó antes ya está confirmada y se ve, y la que llega después espera y ve
-- el catálogo nuevo (pesos nuevos, tags eliminados).
-- name: ListTagsByIncidenteIdForUpdate :many
SELECT * FROM tags
WHERE incidente_id = $1
ORDER BY id
FOR UPDATE;

-- Los reportes que tienen confirmado alguno de los tags, para avisar por
-- SSE que cambiaron.
-- name: ListReportesByTagIds :many
SELECT DISTINCT reporte_id FROM reporte_tag_counts
WHERE tag_id = ANY(sqlc.arg(tag_ids)::int[]);

-- El incidente_id en el WHERE evita editar un tag de otro incidente aunque
-- el servicio ya lo haya comprobado.
-- name: UpdateTag :one
UPDATE tags
SET nombre = sqlc.arg(nombre), peso = sqlc.arg(peso)
WHERE id = sqlc.arg(id) AND incidente_id = sqlc.arg(incidente_id)
RETURNING *;

-- Quita de todos los reportes las confirmaciones de los tags que se van a
-- borrar del catálogo. Va antes de DeleteTags: así el trigger
-- trg_update_tag_counts todavía encuentra el peso del tag y descuenta bien el
-- conteo y el puntaje de cada reporte. Devuelve el reporte de cada fila
-- borrada, para saber a cuántos reportes afectó.
-- name: DeleteIncidenteTagsByTagIds :many
DELETE FROM incidente_tags
WHERE tag_id = ANY(sqlc.arg(tag_ids)::int[])
RETURNING reporte_id;

-- name: DeleteTags :exec
DELETE FROM tags
WHERE incidente_id = sqlc.arg(incidente_id)
AND id = ANY(sqlc.arg(tag_ids)::int[]);

-- Recalcula desde cero el puntaje de los reportes que tienen alguno de los
-- tags dados, con el peso actual de cada tag. Se usa después de cambiar el
-- peso de un tag: el trigger suma y resta con el peso del momento, así que
-- sin esto quitar una confirmación hecha con el peso anterior descuadraría el
-- puntaje. Devuelve cuántos reportes se recalcularon. Debe correr con los
-- tags bloqueados (ListTagsByIncidenteIdForUpdate), para que ninguna
-- confirmación sume o reste mientras tanto. El producto se hace en BIGINT:
-- peso * count en INTEGER se desbordaría antes de sumar.
-- name: RecalcularScoresPorTags :execrows
UPDATE reportes_scores rs
SET total_score = s.total
FROM (
    SELECT rtc.reporte_id, SUM(t.peso::bigint * rtc.count)::bigint AS total
    FROM reporte_tag_counts rtc
    JOIN tags t ON t.id = rtc.tag_id
    WHERE rtc.reporte_id IN (
        SELECT reporte_id FROM reporte_tag_counts
        WHERE tag_id = ANY(sqlc.arg(tag_ids)::int[])
    )
    GROUP BY rtc.reporte_id
) s
WHERE rs.reporte_id = s.reporte_id;
