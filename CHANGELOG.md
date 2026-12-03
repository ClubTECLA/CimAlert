# Changelog

## [1.0.3] - 2026
### Versión en progreso

### Agregado
- Inicio de sesión con google en WebAdmin
- Remember me para WebAdmin

### Al actualizar
- **Variables nuevas:** `VITE_GOOGLE_CLIENT_ID`


## [1.0.2] - 2026-11-30

### Agregado
- Cookie del refresh token configurable (`COOKIE_SECURE`, `COOKIE_PATH`).

### Cambiado
- `nginx.conf`: cabeceras `X-Forwarded-For` y `X-Forwarded-Proto`.

### Corregido
- ...

### Al actualizar
- **Variables nuevas:** `COOKIE_SECURE` (por defecto `true`; en pruebas por HTTP, `false`), `COOKIE_PATH`.
- **Migraciones:** `003_google_provider.up.sql`.
- **Imágenes:** las seis con el tag `1.0.2`.
- **Compose:** agregar las dos variables al servicio `backend`.
- **Volumen `nginx-conf`:** sin cambios necesarios.
- **Volver atrás:** `VERSION=1.0.1`.

## [1.0.1] - 2026-11-25

### Agregado
- ...

### Cambiado
- ...

### Corregido
- ...

### Al actualizar
- ...

## [1.0.0] - 2026-11-25

### Agregado
- Funcionalidades de reportes (ver, crear, eliminar) para administradores
- Funcionalidades de centros (ver, crear, eliminar) para administradores
- Primera versión de riesgos