-- Archivos que hay que borrar de multimedia por una cuenta ya eliminada. Se
-- escribe en la misma transacción que el borrado; se vacía después del commit
-- y, si multimedia no respondió, lo reintenta el mantenimiento.
CREATE TABLE public.archivos_por_borrar (
    path      text PRIMARY KEY,
    creado_en timestamptz NOT NULL DEFAULT now()
);