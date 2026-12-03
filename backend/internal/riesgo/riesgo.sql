-- Las consultas del riesgo leen la vista reporte_historico_peso (migración
-- 002): los reportes históricos válidos con su peso, incluidos los importados
-- de un dataset (migración 004). Ver backend/GUIA_RIESGO.md.
--
-- sqlc no conoce las funciones de PostGIS, así que cada parámetro lleva su
-- cast explícito; sin él se generaría como interface{}. Los filtros de tipo de
-- incidente y de periodo son opcionales: NULL = sin filtro.

-- name: ListCeldasCalor :many
-- Agrupa en metros reales: geom pasa a la proyección métrica de a_metros (UTM
-- 11N, la zona de Tijuana) y ST_SnapToGrid lleva cada punto al nodo de su
-- celda, que solo sirve de clave (celda_x, celda_y, en metros). El punto de la
-- celda es el promedio de la posición de sus reportes, no el nodo: el tamaño
-- de la celda cambia con el zoom, y con el nodo el punto saltaba de lugar al
-- acercarse o alejarse (un reporte solo quedaba hasta a 2 km de su sitio en
-- zoom 10). && sobre geography usa el índice GiST de puntos_origen.geom.
SELECT avg(ST_Y(c.g))::float8 AS latitude,
       avg(ST_X(c.g))::float8 AS longitude,
       sum(c.peso)::float8 AS peso,
       count(*)::int AS reportes,
       ST_X(c.celda)::float8 AS celda_x,
       ST_Y(c.celda)::float8 AS celda_y
FROM (
    SELECT h.geom::geometry AS g,
           ST_SnapToGrid(a_metros(h.geom::geometry),
                         sqlc.arg(tamano_celda_m)::float8 / 2,
                         sqlc.arg(tamano_celda_m)::float8 / 2,
                         sqlc.arg(tamano_celda_m)::float8,
                         sqlc.arg(tamano_celda_m)::float8) AS celda,
           h.peso
    FROM reporte_historico_peso h
    WHERE h.geom && ST_MakeEnvelope(sqlc.arg(min_lng)::float8, sqlc.arg(min_lat)::float8,
                                    sqlc.arg(max_lng)::float8, sqlc.arg(max_lat)::float8, 4326)::geography
    -- && compara cajas e incluye el borde: un área ancha se pide en tramos
    -- contiguos (riesgo.PartirArea) y un reporte justo en el borde entre dos
    -- saldría en ambos. La longitud exacta es [min, max), y solo el último
    -- tramo incluye max (max_inclusivo).
    AND ST_X(h.geom::geometry) >= sqlc.arg(min_lng)::float8
    AND (ST_X(h.geom::geometry) < sqlc.arg(max_lng)::float8
         OR (sqlc.arg(max_inclusivo)::bool AND ST_X(h.geom::geometry) = sqlc.arg(max_lng)::float8))
    -- Los bordes norte y sur de la caja en geography son arcos de círculo
    -- máximo, que en el hemisferio norte se curvan hacia el polo: && deja
    -- pasar reportes un poco al norte de max_lat. La latitud exacta es
    -- [min, max].
    AND ST_Y(h.geom::geometry) BETWEEN sqlc.arg(min_lat)::float8 AND sqlc.arg(max_lat)::float8
    AND (sqlc.narg(incidente_ids)::int[] IS NULL OR h.incidente_id = ANY(sqlc.narg(incidente_ids)::int[]))
    AND (sqlc.narg(desde)::timestamptz IS NULL OR h.created_at >= sqlc.narg(desde)::timestamptz)
    AND (sqlc.narg(hasta)::timestamptz IS NULL OR h.created_at <= sqlc.narg(hasta)::timestamptz)
) c
GROUP BY c.celda;

-- name: ListZonasRiesgo :many
-- Zonas = grupos de reportes históricos cercanos entre sí (DBSCAN). Un reporte
-- forma zona si tiene al menos min_puntos reportes a menos de eps_m metros
-- (contándose a sí mismo); los demás quedan como ruido (zona NULL) y no se
-- devuelven. ST_ClusterDBSCAN solo acepta geometry: se trabaja en UTM 11N
-- (proyección métrica de a_metros) para que eps_m y radio_m sean metros reales. Los argumentos van
-- por posición porque sqlc no entiende la notación eps := ...
WITH puntos AS (
    SELECT h.colonia, h.peso, a_metros(h.geom::geometry) AS g
    FROM reporte_historico_peso h
    WHERE (sqlc.narg(incidente_ids)::int[] IS NULL OR h.incidente_id = ANY(sqlc.narg(incidente_ids)::int[]))
    AND (sqlc.narg(desde)::timestamptz IS NULL OR h.created_at >= sqlc.narg(desde)::timestamptz)
    AND (sqlc.narg(hasta)::timestamptz IS NULL OR h.created_at <= sqlc.narg(hasta)::timestamptz)
),
agrupados AS (
    SELECT p.colonia, p.peso, p.g,
           ST_ClusterDBSCAN(p.g, sqlc.arg(eps_m)::float8, sqlc.arg(min_puntos)::int) OVER () AS zona
    FROM puntos p
),
centros AS (
    SELECT a.zona, ST_Centroid(ST_Collect(a.g)) AS centro
    FROM agrupados a
    WHERE a.zona IS NOT NULL
    GROUP BY a.zona
)
SELECT ST_Y(ST_Transform(c.centro, 4326))::float8 AS latitude,
       ST_X(ST_Transform(c.centro, 4326))::float8 AS longitude,
       -- El 90 % de los reportes de la zona queda dentro del círculo: un
       -- reporte aislado en el borde no la infla.
       (percentile_cont(0.9) WITHIN GROUP (ORDER BY ST_Distance(c.centro, a.g)))::float8 AS radio_m,
       -- La colonia más frecuente de la zona (mode ignora los NULL). Si ningún
       -- reporte tiene colonia queda '' (sqlc genera string, que no acepta
       -- NULL); el nombre final lo decide el servicio.
       COALESCE(mode() WITHIN GROUP (ORDER BY a.colonia), '')::text AS colonia,
       count(*)::int AS reportes,
       sum(a.peso)::float8 AS peso
FROM agrupados a
JOIN centros c ON c.zona = a.zona
GROUP BY a.zona, c.centro
ORDER BY peso DESC, a.zona
LIMIT sqlc.arg(limite)::int;

-- name: ListColoniasHistorico :many
-- Pestaña Histórico: colonias con más peso en el periodo. Los reportes sin
-- colonia no entran en esta lista, pero sí en el mapa, las zonas y los totales.
SELECT h.colonia::text AS colonia,
       count(*)::int AS reportes,
       sum(h.peso)::float8 AS peso
FROM reporte_historico_peso h
WHERE h.colonia IS NOT NULL
AND (sqlc.narg(incidente_ids)::int[] IS NULL OR h.incidente_id = ANY(sqlc.narg(incidente_ids)::int[]))
AND (sqlc.narg(desde)::timestamptz IS NULL OR h.created_at >= sqlc.narg(desde)::timestamptz)
AND (sqlc.narg(hasta)::timestamptz IS NULL OR h.created_at <= sqlc.narg(hasta)::timestamptz)
GROUP BY h.colonia
ORDER BY peso DESC, colonia
LIMIT sqlc.arg(limite)::int;

-- name: ListConteoCategorias :many
-- Barras de "Incidentes por categoría". La suma de total es total_historicos.
SELECT h.incidente_id,
       count(*)::int AS total
FROM reporte_historico_peso h
WHERE (sqlc.narg(incidente_ids)::int[] IS NULL OR h.incidente_id = ANY(sqlc.narg(incidente_ids)::int[]))
AND (sqlc.narg(desde)::timestamptz IS NULL OR h.created_at >= sqlc.narg(desde)::timestamptz)
AND (sqlc.narg(hasta)::timestamptz IS NULL OR h.created_at <= sqlc.narg(hasta)::timestamptz)
GROUP BY h.incidente_id
ORDER BY total DESC, h.incidente_id;

-- name: ListCategoriasCatalogo :many
-- Catálogo para reconocer la categoría de cada fila al importar un dataset.
SELECT i.id, i.nombre, i.etiqueta
FROM incidentes i
ORDER BY i.id;

-- name: BloquearDataset :exec
-- Serializa las importaciones del mismo archivo hasta el fin de la
-- transacción: sha256 no es único (un renglón por reporte), así que sin esto
-- dos importaciones simultáneas del mismo archivo pasarían las dos.
SELECT pg_advisory_xact_lock(hashtext(sqlc.arg(sha256)::text));

-- name: ExisteDataset :one
SELECT EXISTS (SELECT 1 FROM dataset_historico WHERE sha256 = sqlc.arg(sha256)::text);

-- name: CreateReportesHistoricos :exec
-- Una fila por reporte, en una sola sentencia. Los ids los genera Go para
-- enlazar después location y dataset_historico sin depender del orden de
-- RETURNING. direccion '' = sin colonia (text[] no lleva NULL en sqlc).
INSERT INTO reporte (id, incidente_id, direccion, avistamientos, es_historico, es_oficial, estado_actual, created_at)
SELECT u.id, u.incidente_id, NULLIF(u.direccion, ''), u.avistamientos, true, true, 'Verificado', u.created_at
FROM (
    -- Varios unnest en el SELECT avanzan juntos (todos los arreglos miden lo
    -- mismo); sqlc no reconoce unnest con varios arreglos en el FROM.
    SELECT unnest(sqlc.arg(ids)::uuid[]) AS id,
           unnest(sqlc.arg(incidente_ids)::int[]) AS incidente_id,
           unnest(sqlc.arg(direcciones)::text[]) AS direccion,
           unnest(sqlc.arg(avistamientos)::int[]) AS avistamientos,
           unnest(sqlc.arg(fechas)::timestamptz[]) AS created_at
) u;

-- name: CreateLocationsHistoricas :exec
-- El trigger trg_update_puntos_origen crea el puntos_origen de cada reporte.
INSERT INTO location (reporte_id, latitude, longitude, user_id)
SELECT u.reporte_id, u.latitude, u.longitude, sqlc.arg(user_id)::uuid
FROM (
    SELECT unnest(sqlc.arg(reporte_ids)::uuid[]) AS reporte_id,
           unnest(sqlc.arg(latitudes)::float8[]) AS latitude,
           unnest(sqlc.arg(longitudes)::float8[]) AS longitude
) u;

-- name: CreateDatasetHistorico :exec
INSERT INTO dataset_historico (reporte_id, sha256)
SELECT unnest(sqlc.arg(reporte_ids)::uuid[]), sqlc.arg(sha256)::text;

-- name: ListDatasetsHistoricos :many
-- Un renglón por archivo importado, con cuántos de sus reportes siguen ahí.
SELECT d.sha256, count(*)::int AS reportes
FROM dataset_historico d
GROUP BY d.sha256
ORDER BY d.sha256;

-- name: DeleteDatasetHistorico :execrows
-- Borra los reportes del archivo en una sola sentencia; su location,
-- puntos_origen y renglón de dataset_historico se van con ellos (ON DELETE
-- CASCADE). 0 filas = no existe.
DELETE FROM reporte
WHERE id IN (SELECT reporte_id FROM dataset_historico WHERE sha256 = sqlc.arg(sha256)::text);

-- name: ListExportarHistorico :many
-- Lo que se exporta: los reportes históricos con las columnas del formato de
-- importación (sin personas afectadas ni fallecidos: los reportes de la app no
-- los tienen) más el origen y el sha256 del archivo si es importado. Mismo
-- filtro que el resumen.
SELECT (CASE WHEN d.reporte_id IS NULL THEN 'Reporte' ELSE 'Importado' END)::text AS origen,
       COALESCE(d.sha256, '')::text AS dataset,
       COALESCE(h.colonia, '')::text AS colonia,
       ST_Y(h.geom::geometry)::float8 AS latitude,
       ST_X(h.geom::geometry)::float8 AS longitude,
       h.created_at,
       i.etiqueta::text AS categoria
FROM reporte_historico_peso h
JOIN incidentes i ON i.id = h.incidente_id
LEFT JOIN dataset_historico d ON d.reporte_id = h.reporte_id
WHERE (sqlc.narg(incidente_ids)::int[] IS NULL OR h.incidente_id = ANY(sqlc.narg(incidente_ids)::int[]))
AND (sqlc.narg(desde)::timestamptz IS NULL OR h.created_at >= sqlc.narg(desde)::timestamptz)
AND (sqlc.narg(hasta)::timestamptz IS NULL OR h.created_at <= sqlc.narg(hasta)::timestamptz)
ORDER BY h.created_at, origen, latitude, longitude;
