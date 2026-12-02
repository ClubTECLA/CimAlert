# Endpoint sugerido: contadores públicos del login

El frontend ya consume `GET /estadisticas` desde `AuthPage`, pero **el backend todavía no lo implementa**. Mientras tanto los anuncios muestran `—`. Esta propuesta está aquí para comentarla con el equipo de backend; al aprobarse debe migrarse a `shared/openapi` y generar los tipos.

## Contrato propuesto

```yaml
# shared/openapi/paths/estadisticas.yaml
obtenerEstadisticas:
  get:
    operationId: obtenerEstadisticas
    description: >-
      Contadores públicos para la pantalla de acceso: reportes activos (no históricos en
      estado Pendiente, Probable o Verificado) y usuarios con cuenta activa, de cualquier
      rol. No requiere sesión.
    tags: [Estadísticas]
    security: []   # imprescindible: el security global exige Bearer
    responses:
      '200':
        description: Contadores actuales
        content:
          application/json:
            schema:
              $ref: '../openapi.yaml#/components/schemas/EstadisticasPublicas'
      '500':
        description: Error interno del servidor
        content:
          application/json:
            schema:
              $ref: '../openapi.yaml#/components/schemas/ErrorResponse'
```

```yaml
# shared/openapi/schemas/estadisticas/estadisticas_publicas.yaml
type: object
required: [reportes_activos, usuarios_activos]
properties:
  reportes_activos:
    type: integer
    minimum: 0
    description: Reportes no históricos en estado Pendiente, Probable o Verificado.
  usuarios_activos:
    type: integer
    minimum: 0
    description: Usuarios registrados con cuenta activa, de cualquier rol (excluye Suspendido).
```

Y en `shared/openapi/openapi.yaml`:

```yaml
paths:
  /estadisticas:
    $ref: './paths/estadisticas.yaml#/obtenerEstadisticas'

components:
  schemas:
    EstadisticasPublicas:
      $ref: './schemas/estadisticas/estadisticas_publicas.yaml'
```

Respuesta esperada:

```json
{ "reportes_activos": 23, "usuarios_activos": 1240 }
```

## Consulta sugerida

Ambos contadores en una sola sentencia para que correspondan al mismo instante:

```sql
SELECT
    (SELECT count(*)::int
     FROM reporte
     WHERE NOT es_historico
       AND estado_actual IN ('Pendiente', 'Probable', 'Verificado')) AS reportes_activos,
    (SELECT count(*)::int
     FROM users
     WHERE state IS NULL OR state <> 'Suspendido') AS usuarios_activos;
```

- `Resuelto` y `Descartado` **no** cuentan como activos; coincide con `OPEN_STATUSES` del panel.
- Los usuarios se cuentan sin filtrar por `rol_id` (no solo admins), pero se excluyen los que tienen `state = 'Suspendido'`; `NULL` y los demás estados cuentan como activos, igual que `estaSuspendido` en el backend.
- `security: []` es obligatorio porque `/auth` se visita sin sesión. Con `bearerAuth: []` el middleware seguiría pidiendo token.

## Comportamiento del frontend

- `obtenerEstadisticas()` llama a `apiRequest('/estadisticas', { auth: false })`.
- Si el endpoint responde 404/error, la UI deja los valores en `—` y no muestra números inventados.
- El cartel `Usuarios activos` muestra `+10000` cuando el total supera 10 000.
