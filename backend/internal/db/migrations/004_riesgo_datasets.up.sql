-- Datasets históricos importados (ver backend/GUIA_RIESGO.md, "Datasets").
--
-- Cada fila de un archivo .xlsx o .csv importado se guarda como un reporte
-- histórico más (tabla reporte, es_historico = true), así que el riesgo lo lee
-- de la misma vista reporte_historico_peso de la migración 002, sin cambios.
-- dataset_historico solo recuerda de qué archivo salió cada reporte, para
-- poder listar y borrar un archivo completo por su sha256.

-- Las consultas del riesgo filtran por es_historico.
CREATE INDEX idx_reporte_es_historico ON public.reporte (es_historico);

-- Un renglón por reporte importado: si un archivo crea 20 reportes, hay 20
-- renglones con el mismo sha256. Borrar el reporte borra su renglón.
CREATE TABLE dataset_historico (
    reporte_id uuid PRIMARY KEY REFERENCES reporte(id) ON DELETE CASCADE,
    -- SHA-256 del contenido del archivo, en hexadecimal: identifica al
    -- archivo para listarlo y borrarlo, y evita importarlo dos veces.
    sha256 text NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$')
);

CREATE INDEX idx_dataset_historico_sha256 ON dataset_historico (sha256);
