-- Tabla de dependencias asignables a reportes (proteccion civil, gobierno, cfe, etc).
CREATE TABLE public.dependencias (
    id integer NOT NULL,
    nombre character varying(100) NOT NULL,
    esta_activa boolean DEFAULT true NOT NULL
);

CREATE SEQUENCE public.dependencias_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.dependencias_id_seq OWNED BY public.dependencias.id;

ALTER TABLE ONLY public.dependencias ALTER COLUMN id SET DEFAULT nextval('public.dependencias_id_seq'::regclass);

ALTER TABLE ONLY public.dependencias
    ADD CONSTRAINT dependencias_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.dependencias
    ADD CONSTRAINT dependencias_nombre_key UNIQUE (nombre);

-- Columna opcional en reporte para asignar una dependencia. NULL = sin asignar.
ALTER TABLE public.reporte ADD COLUMN dependencia_id integer;

ALTER TABLE ONLY public.reporte
    ADD CONSTRAINT reporte_dependencia_id_fkey FOREIGN KEY (dependencia_id) REFERENCES public.dependencias(id);

CREATE INDEX idx_reporte_dependencia_id ON public.reporte USING btree (dependencia_id);

-- Semilla inicial de dependencias.
INSERT INTO public.dependencias (nombre) VALUES
    ('Protección Civil'),
    ('Gobierno Municipal'),
    ('CFE'),
    ('Bomberos');

-- Deja margen para evitar reusar IDs de dependencias si esta migración se
-- revierte y se vuelve a aplicar (el down borra la tabla/secuencia pero
-- conserva historial). Avanza sobre el máximo ID presente en historial de
-- dependencias y conserva el piso inicial.
SELECT setval(
    'public.dependencias_id_seq',
    GREATEST(
        COALESCE((SELECT MAX(id) FROM public.dependencias), 0),
        COALESCE((SELECT MAX((entidad_id)::int) FROM public.historial WHERE entidad = 'dependencia' AND entidad_id ~ '^[0-9]+$'), 0),
        100000
    )
);

-- Nombres de dependencia sin distinción de mayúsculas: "CFE", "Cfe" y "cfe"
-- son el mismo valor. Se conserva el nombre tal como se escribe; solo la
-- comparación es en minúsculas.
ALTER TABLE public.dependencias DROP CONSTRAINT IF EXISTS dependencias_nombre_key;
CREATE UNIQUE INDEX dependencias_nombre_lower_key ON public.dependencias (lower(nombre));

-- Vincular cada usuario a una dependencia (o ninguna). Un usuario pertenece
-- a una sola dependencia. La FK impide borrar una dependencia con usuarios
-- ligados (se agrega una comprobación explícita con error claro en el servicio).
ALTER TABLE public.users ADD COLUMN dependencia_id integer;

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_dependencia_id_fkey FOREIGN KEY (dependencia_id) REFERENCES public.dependencias(id);

CREATE INDEX idx_users_dependencia_id ON public.users USING btree (dependencia_id);
