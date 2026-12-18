-- Editar los tags del catálogo de un incidente (PUT /incidentes/{id}).
--
-- 1. update_tag_counts() no hace nada al quitar una confirmación de un tag
--    que ya no existe. Pasa cuando el tag se borra directo en la base y sus
--    filas de incidente_tags caen por el ON DELETE CASCADE: antes el peso
--    salía NULL (total_score + NULL rompía el NOT NULL) y, si el cascade ya
--    había borrado la fila de reporte_tag_counts, el trigger la reinsertaba
--    con un tag_id que ya no existe (rompía la FK). Ahora es como restar 0.
--    El backend borra primero las filas de incidente_tags y después el tag,
--    así que por la API el tag siempre existe y el puntaje baja bien.
-- 2. Antes de borrar un tag, un trigger quita sus confirmaciones de los
--    reportes (incidente_tags) mientras el tag todavía existe, así que
--    update_tag_counts() descuenta el conteo y el puntaje con su peso real
--    también cuando el tag se borra directo en la base.
-- 3. Índice por tag_id en reporte_tag_counts: su PK empieza por reporte_id,
--    y al recalcular puntajes o borrar un tag se buscan los reportes que lo
--    tienen.
-- 4. El puntaje no puede desbordarse: el peso de un tag queda entre 1 y 1000
--    (igual que valida el servicio), total_score pasa a BIGINT y el trigger
--    suma en BIGINT. Con count INTEGER, un reporte tendría que tener unos 4
--    millones de tags con peso 1000 para pasar del límite de BIGINT. Antes
--    un peso grande o un recálculo podían pasar del límite de INTEGER y
--    hacer fallar la confirmación o el PUT completo.
--    Antes no había CHECK, así que puede haber pesos fuera de rango: se
--    ajustan al límite más cercano (menos de 1 -> 1, más de 1000 -> 1000) y
--    se recalcula el puntaje de los reportes que tienen esos tags. El peso
--    original queda en tags_peso_antes_007, y el down lo devuelve y
--    recalcula. Si después cambia el peso de ese tag (por la API o directo
--    en la base), un trigger borra su fila: el down ya no lo toca, aunque
--    el peso vuelva al valor ajustado.
-- 5. incidentes.version_tags: sube cada vez que cambia el catálogo de tags.
--    El PUT que manda tags debe traer la versión que leyó y, si ya no es la
--    actual, responde 409 sin tocar nada: así un PUT hecho sobre un catálogo
--    viejo (otro admin lo cambió, o es un reintento) no borra ni edita tags
--    que el admin no vio.
--    Los incidentes que ya existen empiezan en los segundos desde
--    2026-01-01, no en 0: si la migración se baja y se vuelve a aplicar, la
--    versión de cada incidente queda por encima de cualquiera que se haya
--    leído antes, y un PUT armado antes de eso responde 409. Los incidentes
--    nuevos empiezan en 0. INTEGER alcanza hasta 2094.
ALTER TABLE public.incidentes
    ADD COLUMN version_tags integer DEFAULT 0 NOT NULL;

UPDATE public.incidentes
SET version_tags = floor(extract(epoch FROM now() - timestamptz '2026-01-01 00:00:00+00'))::integer;

ALTER TABLE public.reportes_scores
    ALTER COLUMN total_score TYPE bigint;

-- Los pesos que se van a ajustar, con su valor original, para que el down
-- los pueda devolver. Si el tag se borra, su fila ya no hace falta.
CREATE TABLE public.tags_peso_antes_007 (
    tag_id integer PRIMARY KEY REFERENCES public.tags (id) ON DELETE CASCADE,
    peso_original integer NOT NULL,
    peso_ajustado integer NOT NULL
);
INSERT INTO public.tags_peso_antes_007 (tag_id, peso_original, peso_ajustado)
SELECT id, peso, LEAST(GREATEST(peso, 1), 1000)
FROM public.tags
WHERE peso NOT BETWEEN 1 AND 1000;

-- Primero los puntajes, ya con el peso ajustado de cada tag; después los
-- pesos. Así basta una consulta para cada cosa.
UPDATE public.reportes_scores rs
SET total_score = s.total
FROM (
    SELECT rtc.reporte_id,
           SUM(LEAST(GREATEST(t.peso, 1), 1000)::bigint * rtc.count)::bigint AS total
    FROM public.reporte_tag_counts rtc
    JOIN public.tags t ON t.id = rtc.tag_id
    WHERE rtc.reporte_id IN (
        SELECT rtc2.reporte_id
        FROM public.reporte_tag_counts rtc2
        JOIN public.tags t2 ON t2.id = rtc2.tag_id
        WHERE t2.peso NOT BETWEEN 1 AND 1000
    )
    GROUP BY rtc.reporte_id
) s
WHERE rs.reporte_id = s.reporte_id;

UPDATE public.tags
SET peso = LEAST(GREATEST(peso, 1), 1000)
WHERE peso NOT BETWEEN 1 AND 1000;

ALTER TABLE public.tags
    ADD CONSTRAINT tags_peso_rango CHECK (peso BETWEEN 1 AND 1000);

-- Cualquier cambio de peso posterior a la migración le quita al down el
-- derecho de devolver el peso original de ese tag. Se crea después del
-- ajuste de arriba para que ese UPDATE no borre las filas recién guardadas.
CREATE FUNCTION public.olvidar_peso_antes_007() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    DELETE FROM tags_peso_antes_007 WHERE tag_id = NEW.id;
    RETURN NULL;
END;
$$;

CREATE TRIGGER trg_olvidar_peso_antes_007 AFTER UPDATE OF peso ON public.tags
    FOR EACH ROW WHEN (NEW.peso IS DISTINCT FROM OLD.peso)
    EXECUTE FUNCTION public.olvidar_peso_antes_007();

CREATE OR REPLACE FUNCTION public.update_tag_counts() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    v_reporte_id UUID;
    v_tag_id INTEGER;
    -- BIGINT: v_peso * v_delta y la suma con total_score se hacen en BIGINT.
    v_peso BIGINT;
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
        -- El tag ya no existe: no hay conteo ni peso que descontar, y
        -- reinsertar en reporte_tag_counts rompería la FK. Con
        -- trg_quitar_confirmaciones_de_tag no debería pasar; queda de respaldo.
        IF NOT EXISTS (SELECT 1 FROM tags WHERE id = v_tag_id) THEN
            RETURN NULL;
        END IF;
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

-- Corre antes del DELETE del tag: el tag sigue visible para
-- update_tag_counts(), que descuenta con su peso. Después, el ON DELETE
-- CASCADE ya no encuentra filas que borrar.
CREATE FUNCTION public.quitar_confirmaciones_de_tag() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    DELETE FROM incidente_tags WHERE tag_id = OLD.id;
    RETURN OLD;
END;
$$;

CREATE TRIGGER trg_quitar_confirmaciones_de_tag BEFORE DELETE ON public.tags
    FOR EACH ROW EXECUTE FUNCTION public.quitar_confirmaciones_de_tag();

CREATE INDEX idx_reporte_tag_counts_tag_id ON public.reporte_tag_counts USING btree (tag_id);
