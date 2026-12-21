-- Deshace los cambios de 009 (vinculación de usuarios a dependencias y nombres sin distinción de mayúsculas).
DROP INDEX IF EXISTS public.idx_users_dependencia_id;
ALTER TABLE ONLY public.users DROP CONSTRAINT IF EXISTS users_dependencia_id_fkey;
ALTER TABLE public.users DROP COLUMN IF EXISTS dependencia_id;

DROP INDEX IF EXISTS public.dependencias_nombre_lower_key;
ALTER TABLE ONLY public.dependencias
    ADD CONSTRAINT dependencias_nombre_key UNIQUE (nombre);

-- Deshace los cambios de 008 (tabla de dependencias y columna en reporte).
ALTER TABLE ONLY public.reporte DROP CONSTRAINT IF EXISTS reporte_dependencia_id_fkey;

DROP INDEX IF EXISTS public.idx_reporte_dependencia_id;

ALTER TABLE public.reporte DROP COLUMN IF EXISTS dependencia_id;

DROP TABLE IF EXISTS public.dependencias;

DROP SEQUENCE IF EXISTS public.dependencias_id_seq;
