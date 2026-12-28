-- Catálogo de iconos que una categoría puede usar. Los del sistema (imagen NULL)
-- los dibujan la web y la app con sus propios trazos, por su clave; los que sube
-- un administrador llevan su imagen (PNG blanco con transparencia) y un uuid de clave.
CREATE TABLE public.iconos (
    clave character varying(40) NOT NULL,
    nombre character varying(100) NOT NULL,
    imagen bytea,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

ALTER TABLE ONLY public.iconos
    ADD CONSTRAINT iconos_pkey PRIMARY KEY (clave);

INSERT INTO public.iconos (clave, nombre) VALUES
    ('generico', 'Alerta'),
    ('inundacion', 'Inundación'),
    ('deslave', 'Deslave'),
    ('arbol', 'Árbol'),
    ('socavon', 'Socavón'),
    ('drenaje', 'Drenaje'),
    ('luz', 'Luz'),
    ('incendio', 'Incendio');

ALTER TABLE public.incidentes
    ADD COLUMN icono character varying(40) DEFAULT 'generico' NOT NULL;

ALTER TABLE ONLY public.incidentes
    ADD CONSTRAINT incidentes_icono_fkey FOREIGN KEY (icono) REFERENCES public.iconos(clave);

-- Hasta ahora el icono salía del nombre: cada categoría conserva el que ya se veía.
UPDATE public.incidentes SET icono = nombre
WHERE nombre IN (SELECT clave FROM public.iconos);
