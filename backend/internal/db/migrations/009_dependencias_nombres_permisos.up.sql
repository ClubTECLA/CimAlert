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
