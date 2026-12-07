-- Constancia de que el usuario aceptó los Términos y Condiciones: qué versión
-- y cuándo. NULL en ambas = nunca ha aceptado (usuarios anteriores a esta
-- migración), y la app le pide aceptar tras iniciar sesión.
ALTER TABLE public.users
    ADD COLUMN terminos_version text,
    ADD COLUMN terminos_aceptados_at timestamptz,
    ADD CONSTRAINT users_terminos_completos CHECK (
        (terminos_version IS NULL) = (terminos_aceptados_at IS NULL)
    );