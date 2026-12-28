-- Deshace los cambios de 010. Los iconos subidos se pierden.
ALTER TABLE public.incidentes DROP COLUMN IF EXISTS icono;
DROP TABLE IF EXISTS public.iconos;
