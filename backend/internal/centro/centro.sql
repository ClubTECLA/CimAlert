-- name: ListTiposCentro :many
SELECT * FROM tipos_centro
ORDER BY nombre;

-- name: GetTipoCentroById :one
SELECT * FROM tipos_centro
WHERE id = $1;

-- name: CreateTipoCentro :one
INSERT INTO tipos_centro (nombre)
VALUES (sqlc.arg(nombre))
RETURNING *;

-- name: ListCentros :many
SELECT id, tipo_centro, nombre, descripcion, image_path,
       latitude, longitude, capacidad, cantidad, activo, created_at
FROM centros
WHERE activo OR sqlc.arg(incluir_inactivos)::boolean
ORDER BY nombre;

-- name: GetCentroById :one
SELECT id, tipo_centro, nombre, descripcion, image_path,
       latitude, longitude, capacidad, cantidad, activo, created_at
FROM centros
WHERE id = $1;

-- name: CreateCentro :one
INSERT INTO centros (
    tipo_centro, nombre, descripcion, image_path,
    latitude, longitude, capacidad, cantidad, activo
)
VALUES (
    sqlc.arg(tipo_centro), sqlc.arg(nombre), sqlc.narg(descripcion), sqlc.narg(image_path),
    sqlc.arg(latitude), sqlc.arg(longitude), sqlc.narg(capacidad), sqlc.narg(cantidad),
    sqlc.arg(activo)::boolean
)
RETURNING id, tipo_centro, nombre, descripcion, image_path,
          latitude, longitude, capacidad, cantidad, activo, created_at;


-- name: ListCentrosEnArea :many
-- Solo activos, igual que la lista del mapa. Mismas columnas que ListCentros.
SELECT id, tipo_centro, nombre, descripcion, image_path,
       latitude, longitude, capacidad, cantidad, activo, created_at
FROM centros
WHERE activo
AND ST_Covers(ST_GeomFromGeoJSON(sqlc.arg(poligono)::text)::geography, geom)
ORDER BY nombre;

-- name: UpdateOcupacionCentro :one
-- Lo que llega en NULL conserva su valor. centros_cantidad_check valida la
-- pareja que queda guardada, también si solo cambia uno de los dos.
UPDATE centros
SET capacidad = COALESCE(sqlc.narg(capacidad), capacidad),
    cantidad = COALESCE(sqlc.narg(cantidad), cantidad)
WHERE id = $1
RETURNING id, tipo_centro, nombre, descripcion, image_path,
          latitude, longitude, capacidad, cantidad, activo, created_at;

-- name: DeleteCentro :one
-- Devuelve la fila borrada para dejar sus datos en el historial.
DELETE FROM centros
WHERE id = $1
RETURNING id, tipo_centro, nombre, descripcion, image_path,
          latitude, longitude, capacidad, cantidad, activo, created_at;
