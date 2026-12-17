DROP TRIGGER IF EXISTS trg_quitar_confirmaciones_de_tag ON public.tags;
DROP FUNCTION IF EXISTS public.quitar_confirmaciones_de_tag();
DROP INDEX IF EXISTS public.idx_reporte_tag_counts_tag_id;
ALTER TABLE public.incidentes DROP COLUMN IF EXISTS version_tags;
ALTER TABLE public.tags DROP CONSTRAINT IF EXISTS tags_peso_rango;
-- Falla si algún puntaje ya no cabe en INTEGER: mejor que truncarlo.
ALTER TABLE public.reportes_scores
    ALTER COLUMN total_score TYPE integer;

-- Vuelve a la versión del baseline (sin COALESCE).
CREATE OR REPLACE FUNCTION public.update_tag_counts() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    v_reporte_id UUID;
    v_tag_id INTEGER;
    v_peso INTEGER;
    v_delta INTEGER;
BEGIN
    IF TG_OP = 'INSERT' THEN
        v_reporte_id := NEW.reporte_id;
        v_tag_id := NEW.tag_id;
        v_delta := 1;
    ELSIF TG_OP = 'DELETE' THEN
        v_reporte_id := OLD.reporte_id;
        v_tag_id := OLD.tag_id;
        v_delta := -1;
    END IF;

    -- Actualiza (o crea) el conteo del tag en ese reporte
    INSERT INTO reporte_tag_counts (reporte_id, tag_id, count)
    VALUES (v_reporte_id, v_tag_id, GREATEST(v_delta, 0))
    ON CONFLICT (reporte_id, tag_id)
    DO UPDATE SET count = reporte_tag_counts.count + v_delta;

    -- Limpieza: si el conteo llega a 0, borra la fila
    DELETE FROM reporte_tag_counts
    WHERE reporte_id = v_reporte_id
      AND tag_id = v_tag_id
      AND count <= 0;

    -- Obtiene el peso del tag para actualizar el score total del reporte
    SELECT peso INTO v_peso FROM tags WHERE id = v_tag_id;

    INSERT INTO reportes_scores (reporte_id, total_score)
    VALUES (v_reporte_id, GREATEST(v_peso * v_delta, 0))
    ON CONFLICT (reporte_id)
    DO UPDATE SET total_score = reportes_scores.total_score + (v_peso * v_delta);

    RETURN NULL;
END;
$$;
