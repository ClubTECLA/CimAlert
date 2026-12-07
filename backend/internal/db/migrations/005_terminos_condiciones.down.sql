ALTER TABLE public.users
    DROP CONSTRAINT IF EXISTS users_terminos_completos,
    DROP COLUMN IF EXISTS terminos_aceptados_at,
    DROP COLUMN IF EXISTS terminos_version;