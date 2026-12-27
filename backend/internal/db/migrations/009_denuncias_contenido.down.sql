-- Revierte 009_denuncias_contenido.up.sql.
-- Orden seguro: primero las tablas hijas, luego las denuncias, luego el catálogo.

DROP TABLE IF EXISTS public.comentario_denuncia_motivos;

DROP TABLE IF EXISTS public.multimedia_denuncia_motivos;

DROP TABLE IF EXISTS public.comentario_denuncias;

DROP TABLE IF EXISTS public.multimedia_denuncias;

DROP TABLE IF EXISTS public.motivos_denuncia;

DROP SEQUENCE IF EXISTS public.comentario_denuncias_id_seq;

DROP SEQUENCE IF EXISTS public.multimedia_denuncias_id_seq;

DROP SEQUENCE IF EXISTS public.motivos_denuncia_id_seq;
