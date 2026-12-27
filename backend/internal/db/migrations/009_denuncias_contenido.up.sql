-- Denuncias de comentarios y multimedia, con catálogo de motivos administrable.
--
-- Diseño:
--  * motivos_denuncia: catálogo de motivos (nombre único sin distinguir mayúsculas,
--    activo/inactivo).
--  * comentario_denuncias / multimedia_denuncias: una denuncia por usuario y
--    contenido (comentario o archivo multimedia). El detalle opcional tiene
--    máximo 500 caracteres.
--  * comentario_denuncia_motivos / multimedia_denuncia_motivos: permite registrar
--    más de un motivo por denuncia. La PK (denuncia_id, motivo_id) evita volver a
--    registrar el mismo motivo para la misma denuncia (anti-spam por motivo).

-- Catálogo de motivos de denuncia.
CREATE TABLE public.motivos_denuncia (
    id integer NOT NULL,
    nombre character varying(100) NOT NULL,
    descripcion text,
    esta_activo boolean DEFAULT true NOT NULL,
    created_at timestamptz DEFAULT now() NOT NULL,
    updated_at timestamptz DEFAULT now() NOT NULL
);

CREATE SEQUENCE public.motivos_denuncia_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.motivos_denuncia_id_seq OWNED BY public.motivos_denuncia.id;

ALTER TABLE ONLY public.motivos_denuncia ALTER COLUMN id SET DEFAULT nextval('public.motivos_denuncia_id_seq'::regclass);

ALTER TABLE ONLY public.motivos_denuncia
    ADD CONSTRAINT motivos_denuncia_pkey PRIMARY KEY (id);

-- Nombre único sin distinguir mayúsculas, como en dependencias: "Spam" y "spam"
-- son el mismo motivo.
CREATE UNIQUE INDEX motivos_denuncia_nombre_lower_key ON public.motivos_denuncia (lower(nombre));

CREATE INDEX idx_motivos_denuncia_esta_activo ON public.motivos_denuncia USING btree (esta_activo);

-- Denuncias de comentarios.
CREATE TABLE public.comentario_denuncias (
    id integer NOT NULL,
    comentario_id integer NOT NULL,
    reporte_id uuid NOT NULL,
    user_id uuid NOT NULL,
    detalle text,
    created_at timestamptz DEFAULT now() NOT NULL
);

CREATE SEQUENCE public.comentario_denuncias_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.comentario_denuncias_id_seq OWNED BY public.comentario_denuncias.id;

ALTER TABLE ONLY public.comentario_denuncias ALTER COLUMN id SET DEFAULT nextval('public.comentario_denuncias_id_seq'::regclass);

ALTER TABLE ONLY public.comentario_denuncias
    ADD CONSTRAINT comentario_denuncias_pkey PRIMARY KEY (id);

-- Un usuario denuncia un comentario una sola vez (los motivos van en la tabla hija).
ALTER TABLE ONLY public.comentario_denuncias
    ADD CONSTRAINT comentario_denuncias_comentario_id_user_id_key UNIQUE (comentario_id, user_id);

ALTER TABLE ONLY public.comentario_denuncias
    ADD CONSTRAINT comentario_denuncias_comentario_id_fkey FOREIGN KEY (comentario_id) REFERENCES public.comentarios(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.comentario_denuncias
    ADD CONSTRAINT comentario_denuncias_reporte_id_fkey FOREIGN KEY (reporte_id) REFERENCES public.reporte(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.comentario_denuncias
    ADD CONSTRAINT comentario_denuncias_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;

-- Límite de texto del detalle (aplica también en el servicio).
ALTER TABLE ONLY public.comentario_denuncias
    ADD CONSTRAINT comentario_denuncias_detalle_largo_check CHECK (detalle IS NULL OR length(detalle) <= 500);

CREATE INDEX idx_comentario_denuncias_comentario_id ON public.comentario_denuncias USING btree (comentario_id);
CREATE INDEX idx_comentario_denuncias_user_id ON public.comentario_denuncias USING btree (user_id);
CREATE INDEX idx_comentario_denuncias_created_at ON public.comentario_denuncias USING btree (created_at);

-- Motivos de una denuncia de comentario (varios motivos por denuncia permitidos).
CREATE TABLE public.comentario_denuncia_motivos (
    denuncia_id integer NOT NULL,
    motivo_id integer NOT NULL,
    created_at timestamptz DEFAULT now() NOT NULL
);

ALTER TABLE ONLY public.comentario_denuncia_motivos
    ADD CONSTRAINT comentario_denuncia_motivos_pkey PRIMARY KEY (denuncia_id, motivo_id);

ALTER TABLE ONLY public.comentario_denuncia_motivos
    ADD CONSTRAINT comentario_denuncia_motivos_denuncia_id_fkey FOREIGN KEY (denuncia_id) REFERENCES public.comentario_denuncias(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.comentario_denuncia_motivos
    ADD CONSTRAINT comentario_denuncia_motivos_motivo_id_fkey FOREIGN KEY (motivo_id) REFERENCES public.motivos_denuncia(id) ON DELETE RESTRICT;

CREATE INDEX idx_comentario_denuncia_motivos_motivo_id ON public.comentario_denuncia_motivos USING btree (motivo_id);

-- Denuncias de multimedia.
CREATE TABLE public.multimedia_denuncias (
    id integer NOT NULL,
    multimedia_id integer NOT NULL,
    reporte_id uuid NOT NULL,
    user_id uuid NOT NULL,
    detalle text,
    created_at timestamptz DEFAULT now() NOT NULL
);

CREATE SEQUENCE public.multimedia_denuncias_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.multimedia_denuncias_id_seq OWNED BY public.multimedia_denuncias.id;

ALTER TABLE ONLY public.multimedia_denuncias ALTER COLUMN id SET DEFAULT nextval('public.multimedia_denuncias_id_seq'::regclass);

ALTER TABLE ONLY public.multimedia_denuncias
    ADD CONSTRAINT multimedia_denuncias_pkey PRIMARY KEY (id);

-- Un usuario denuncia un archivo multimedia una sola vez (los motivos van en la tabla hija).
ALTER TABLE ONLY public.multimedia_denuncias
    ADD CONSTRAINT multimedia_denuncias_multimedia_id_user_id_key UNIQUE (multimedia_id, user_id);

ALTER TABLE ONLY public.multimedia_denuncias
    ADD CONSTRAINT multimedia_denuncias_multimedia_id_fkey FOREIGN KEY (multimedia_id) REFERENCES public.multimedia(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.multimedia_denuncias
    ADD CONSTRAINT multimedia_denuncias_reporte_id_fkey FOREIGN KEY (reporte_id) REFERENCES public.reporte(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.multimedia_denuncias
    ADD CONSTRAINT multimedia_denuncias_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.multimedia_denuncias
    ADD CONSTRAINT multimedia_denuncias_detalle_largo_check CHECK (detalle IS NULL OR length(detalle) <= 500);

CREATE INDEX idx_multimedia_denuncias_multimedia_id ON public.multimedia_denuncias USING btree (multimedia_id);
CREATE INDEX idx_multimedia_denuncias_user_id ON public.multimedia_denuncias USING btree (user_id);
CREATE INDEX idx_multimedia_denuncias_created_at ON public.multimedia_denuncias USING btree (created_at);

-- Motivos de una denuncia de multimedia (varios motivos por denuncia permitidos).
CREATE TABLE public.multimedia_denuncia_motivos (
    denuncia_id integer NOT NULL,
    motivo_id integer NOT NULL,
    created_at timestamptz DEFAULT now() NOT NULL
);

ALTER TABLE ONLY public.multimedia_denuncia_motivos
    ADD CONSTRAINT multimedia_denuncia_motivos_pkey PRIMARY KEY (denuncia_id, motivo_id);

ALTER TABLE ONLY public.multimedia_denuncia_motivos
    ADD CONSTRAINT multimedia_denuncia_motivos_denuncia_id_fkey FOREIGN KEY (denuncia_id) REFERENCES public.multimedia_denuncias(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.multimedia_denuncia_motivos
    ADD CONSTRAINT multimedia_denuncia_motivos_motivo_id_fkey FOREIGN KEY (motivo_id) REFERENCES public.motivos_denuncia(id) ON DELETE RESTRICT;

CREATE INDEX idx_multimedia_denuncia_motivos_motivo_id ON public.multimedia_denuncia_motivos USING btree (motivo_id);

-- Semilla inicial de motivos comunes de denuncia.
INSERT INTO public.motivos_denuncia (nombre, descripcion) VALUES
    ('Spam', 'Contenido repetitivo, publicidad no solicitada o ruido.'),
    ('Ofensivo', 'Lenguaje o contenido que insulta, discrimina o ataca a personas.'),
    ('Información falsa', 'Contenido que afirma algo que no es verdad o es engañoso.'),
    ('Contenido inapropiado', 'Fotos, videos o comentarios que no son aptos para el público general.'),
    ('Otro', 'Otro motivo no incluido en la lista anterior.');

SELECT setval(
    'public.motivos_denuncia_id_seq',
    GREATEST(
        COALESCE((SELECT MAX(id) FROM public.motivos_denuncia), 0),
        1
    )
);
