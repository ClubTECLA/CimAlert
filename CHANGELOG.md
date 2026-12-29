# Changelog

## [1.0.7] - 2026-12-29

### Agregado
- Desde webAdmin, el administrador puede eliminar definitivamente un centro (refugios incluidos).
- Desde webAdmin, el administrador puede editar la capacidad de un refugio y las personas que hay en él; la app muestra los lugares libres actualizados sin instalar otra versión.
- En la app, la tarjeta de un refugio muestra cuántas personas hay, su capacidad total y los lugares disponibles.
- En la app, los refugios del mapa se actualizan solos cada 30 segundos mientras se ven.

## [1.0.6] - 2026-12-27

### Agregado
- Desde webAdmin ya se pueden agregar, editar y eliminar las etiquetas de cada categoría.
- La app y webAdmin muestran las etiquetas del catálogo al crear un reporte. En la app ya no se marca ninguna por defecto.
- Al confirmar un reporte que ya existe, se pueden sumar etiquetas a ese reporte.
- Desde webAdmin se puede elegir o subir el ícono de cada categoría; se ve en la web y en la app.
- Los reportes ahora muestran tres estados en webAdmin y en la app: Recibido, Asignado y Resuelto.
- Desde webAdmin se puede asignar un reporte a una dependencia (Protección Civil, Gobierno Municipal, CFE o Bomberos), y el ciudadano lo ve como Asignado.
- En la app, la tarjeta de un reporte en el mapa muestra su estado.
- Al tocar una alerta de zona se abre el mapa con el reporte.
- Cualquier rol menos ciudadano puede exportar los reportes a CSV o XLSX desde el panel de Incidentes en webAdmin, con los filtros activos (el área dibujada no se aplica).
- Backend: endpoints para administrar dependencias y para denunciar fotos, videos y comentarios. Todavía no tienen pantallas.

### Corregido
- Se volvieron a quitar las fotos, videos y comentarios de los detalles de un reporte para la app móvil
- Ahora el comentario se manda al momento de crear un reporte y no en los detalles de un reporte.
- Cada persona cuenta una sola vez en las confirmaciones de un reporte.
- La app ya no se cierra en Android cuando una zona de alerta tiene un título muy largo.
- En webAdmin, las etiquetas de un reporte aparecen al inicio del resumen y el panel de detalles se ve mejor en pantallas pequeñas.
- El correo de contacto de las páginas de información, privacidad y términos ahora es soporte@software-fcqi.com.

## [1.0.5] - 2026-12-14

### Agregado
- Se añadió función de seguimiento en celular, para moverse junto con el usuario.
- Se agregó un SSE para mantener los reportes en tiempo real actualizados.
- Se agregó una guía de cómo funcionan diferentes apartados del sistema. Se puede consultar en el perfil en Ayudas y guias.
- Cualquier rol menos ciudadano puede borrar una foto o video de un reporte; el borrado queda en el historial.
- El administrador puede borrar otros usuarios desde el panel de usuarios en webAdmin.
- Desde webAdmin ya se pueden agregar roles, editar o eliminarlos, admin y ciudadano están protegidos.

### Corregido
- Ahora se pueden mandar fotos y videos, no se muestran a otros usuarios mas que las propias.
- Ya se pueden enviar comentarios a los reportes, solo se ven los propios y los de administradores.
- En iOS, elegir foto de la galería ya no queda bloqueado.
- Al reportar un reporte ya existente, las fotos o videos ya se añaden al reporte existente y se ven desde webAdmin.
- Ya se puede añadir una foto más en un reporte existente desde webAdmin (solo una por usuario).
- Desde backend, se revisa ahora que el usuario no sea ciudadano.
- Se pueden borrar fotos desde webAdmin.
- Se cambiaron los términos y condiciones y el aviso de privacidad.

## [1.0.4] - 2026-12-09

### Agregado
- Carpetas de privacidad y terminos para que la información pueda ser accedida por google al momento de la revisión

### Corregido
- Se eliminaron PrivacidadPage.tsx y TerminosPage.tsx. Ya no se usan.
- Se bloquearon o quitaron botones que no tenian funcionalidad.
- Se cambiaron los términos y condiciones.
- Se modificó el nginx para que no se guardaran los logs de los request a reportes/cercanos (para no almacenar las posiciones de los usuarios) - Solo se guardan en caso de errores (explicados en el aviso de privacidad)

## [1.0.3] - 2026-12-04

### Agregado
- Inicio de sesión con google en WebAdmin y Móvil
- Remember me para WebAdmin y Móvil
- Exportar e importar históricos
- Cambiar de rol a usuarios (Añadir usuarios)
- Apartado de información de la app (Términos y condiciones, etc)
- Páginas de frontend de los Términos y Condiciones, y Privacidad.
- Los usuarios ciudadanos pueden borrar sus cuentas.

### Corregido
- Se quitaron comentarios y fotos/videos de ajenos (se arreglará en versión futura)
- Se pueden ver los reportes sin tener que iniciar sesión.
- Los usuarios que hagan un reporte cercano y parecido a otro ya se les añadirá y se agregará un avistamiento al reporte.

### Al actualizar
- **Variables nuevas:** `VITE_GOOGLE_CLIENT_ID` y se añadio un valor nuevo a `GOOGLE_CLIENT_IDS` separado por ; (el id del cliente de ios)
- **Migraciones:** `004_riesgo_datasets`, `005_terminos_condiciones` y `006_archivos_por_borrar`.
- **Imágenes:** las seis con el tag `1.0.3`.
- **Compose:** Las variables de frontend ya vienen dentro de la imagen.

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