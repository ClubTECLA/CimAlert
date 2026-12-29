-- Suspender y reactivar usuarios.

ALTER TABLE users
    -- Sube en cada suspensión. Forma parte de la versión de credencial de los
    -- tokens y sesiones, así que los abiertos antes no vuelven a servir al
    -- reactivar la cuenta.
    ADD COLUMN sesion_version integer NOT NULL DEFAULT 0,
    -- El state que tenía antes de suspenderlo, para devolvérselo al reactivar.
    ADD COLUMN estado_previo user_state;
