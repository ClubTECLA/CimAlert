-- Antes de esta migración no había reportes importados: se borran (con ellos
-- se van su location, puntos_origen y renglón de dataset_historico).
DELETE FROM reporte WHERE id IN (SELECT reporte_id FROM dataset_historico);
DROP TABLE IF EXISTS dataset_historico;
DROP INDEX IF EXISTS idx_reporte_es_historico;
