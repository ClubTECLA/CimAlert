-- Antes de levantar la versión anterior cambia JWT_SECRET: ella no mira
-- sesion_version, así que aceptaría los tokens de acceso que una suspensión
-- anuló y que aún no vencen.
-- Los usuarios suspendidos se quedan suspendidos, pero se pierde el estado que
-- tenían antes.
ALTER TABLE users
    DROP COLUMN estado_previo,
    DROP COLUMN sesion_version;
