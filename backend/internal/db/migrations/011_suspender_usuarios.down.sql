-- Los usuarios suspendidos se quedan suspendidos, pero se pierde el estado que
-- tenían antes.
ALTER TABLE users
    DROP COLUMN estado_previo,
    DROP COLUMN sesion_version;
