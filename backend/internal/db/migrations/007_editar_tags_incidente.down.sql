DROP TRIGGER IF EXISTS trg_quitar_confirmaciones_de_tag ON public.tags;
DROP TRIGGER IF EXISTS trg_olvidar_peso_antes_007 ON public.tags;
DROP FUNCTION IF EXISTS public.olvidar_peso_antes_007();
DROP FUNCTION IF EXISTS public.quitar_confirmaciones_de_tag();
DROP INDEX IF EXISTS public.idx_reporte_tag_counts_tag_id;
ALTER TABLE public.incidentes DROP COLUMN IF EXISTS version_tags;
ALTER TABLE public.tags DROP CONSTRAINT IF EXISTS tags_peso_rango;

-- Devuelve los pesos que el up ajustó y recalcula el puntaje de los reportes
-- que tienen esos tags, todavía en BIGINT. Los tags cuyo peso cambió después
-- ya no tienen fila (trg_olvidar_peso_antes_007); la condición sobre el peso
-- ajustado queda como respaldo.
UPDATE public.tags t
SET peso = a.peso_original
FROM public.tags_peso_antes_007 a
WHERE t.id = a.tag_id AND t.peso = a.peso_ajustado;

UPDATE public.reportes_scores rs
SET total_score = s.total
FROM (
    SELECT rtc.reporte_id, SUM(t.peso::bigint * rtc.count)::bigint AS total
    FROM public.reporte_tag_counts rtc
    JOIN public.tags t ON t.id = rtc.tag_id
    WHERE rtc.reporte_id IN (
        SELECT reporte_id FROM public.reporte_tag_counts
        WHERE tag_id IN (SELECT tag_id FROM public.tags_peso_antes_007)
    )
    GROUP BY rtc.reporte_id
) s
WHERE rs.reporte_id = s.reporte_id;

DROP TABLE public.tags_peso_antes_007;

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
