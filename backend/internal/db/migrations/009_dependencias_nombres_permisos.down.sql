DROP INDEX IF EXISTS public.idx_users_dependencia_id;
ALTER TABLE ONLY public.users DROP CONSTRAINT IF EXISTS users_dependencia_id_fkey;
ALTER TABLE public.users DROP COLUMN IF EXISTS dependencia_id;

DROP INDEX IF EXISTS public.dependencias_nombre_lower_key;
ALTER TABLE ONLY public.dependencias
    ADD CONSTRAINT dependencias_nombre_key UNIQUE (nombre);
