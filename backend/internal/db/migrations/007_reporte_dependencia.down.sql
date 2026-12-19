ALTER TABLE ONLY public.reporte DROP CONSTRAINT IF EXISTS reporte_dependencia_id_fkey;

DROP INDEX IF EXISTS public.idx_reporte_dependencia_id;

ALTER TABLE public.reporte DROP COLUMN IF EXISTS dependencia_id;

DROP TABLE IF EXISTS public.dependencias;

DROP SEQUENCE IF EXISTS public.dependencias_id_seq;
