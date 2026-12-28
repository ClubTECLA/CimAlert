-- Sin la imagen: el catálogo se pide completo y cada imagen va en su propia ruta.
-- name: ListIconos :many
SELECT clave, nombre, (imagen IS NOT NULL)::boolean AS subido
FROM iconos
ORDER BY subido, created_at, nombre;

-- name: CreateIcono :exec
INSERT INTO iconos (clave, nombre, imagen)
VALUES ($1, $2, $3);

-- name: GetImagenIcono :one
SELECT imagen FROM iconos
WHERE clave = $1 AND imagen IS NOT NULL;
