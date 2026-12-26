-- name: CreateMultimedia :one
INSERT INTO multimedia (reporte_id, path, user_id)
VALUES ($1, $2, $3)
RETURNING *;

-- name: EsCreadorDeReporte :one
-- users_reports une al reporte a quien lo creó y a quien lo confirmó: los dos
-- pueden subir un archivo. Quien confirma un duplicado adjunta así su foto.
SELECT EXISTS (
    SELECT 1 FROM users_reports WHERE user_id = $1 AND reporte_id = $2
);

-- name: GetMultimediaDeReporte :one
SELECT * FROM multimedia WHERE id = $1 AND reporte_id = $2;

-- name: DeleteMultimediaDeReporte :one
DELETE FROM multimedia WHERE id = $1 AND reporte_id = $2
RETURNING *;
