# Downgrade seguro de migraciones con datos de denuncias

## Problema

La migración `009_denuncias_contenido` crea tablas que almacenan datos generados por usuarios
(`motivos_denuncia`, `comentario_denuncias`, `comentario_denuncia_motivos`,
`multimedia_denuncias`, `multimedia_denuncia_motivos`). Al ejecutar `migrate-down`, el
`.down.sql` borra esas tablas y sus datos. Restaurar un backup de base completo
pre-despliegue también descarta esas escrituras, y volver a aplicar la `009` recrea las tablas
vacías más el catálogo semilla, sin las denuncias aceptadas.

Además, las FK `user_id` de `comentario_denuncias` y `multimedia_denuncias` no tenían política
de borrado, así que eliminar una cuenta de usuario fallaba mientras existieran denuncias que la
referenciaran (transacción revertida, incluido el borrado de archivos).

## Qué se hizo

### 1. Migración 009 — borrado en cascada de cuenta

En `internal/db/migrations/009_denuncias_contenido.up.sql` se agregó `ON DELETE CASCADE` a las
dos FK `user_id`:

- `comentario_denuncias_user_id_fkey`
- `multimedia_denuncias_user_id_fkey`

Así, al borrar una cuenta de usuario, sus denuncias se borran automáticamente y el borrado de
cuenta ya no se bloquea.

### 2. Test — verificar contenido, no solo largo

En `internal/denuncia/service_test.go`,
`TestCrearDenunciaComentarioMotivoNuevoNoEsDuplicado` ahora verifica que los motivos devueltos
sean exactamente `{ID: 1, Nombre: "Spam"}` y `{ID: 2, Nombre: "Ofensivo"}`, sin depender del
orden del slice. Antes solo contaba elementos (`len != 2`), lo que permitía pasar aunque el
servicio devolviera motivos con valor cero (`ID: 0, Nombre: ""`).

### 3. Scripts nuevos en `scripts/`

| Archivo | Propósito |
|---------|-----------|
| `safe-downgrade.sh` | Reemplaza a `migrate-down 1`. Detecta la versión actual, lee el `.down.sql`, extrae las tablas que va a borrar, hace `pg_dump` verificado de solo esas tablas y luego ejecuta el downgrade. |
| `backup_tablas.sh` | Respalda tablas arbitrarias a un archivo SQL y verifica que el dump no esté vacío. |
| `restore_tablas.sh` | Restaura un respaldo con `psql -f`. |

## Cómo usar

### Requisitos

- `DATABASE_URL` definida en el entorno (formato `postgres://user:pass@host:port/db?sslmode=disable`).
- `migrate` disponible en el `PATH`.
- `psql` y `pg_dump` disponibles localmente, **o** definir `DOCKER_DB_CONTAINER` con el nombre del contenedor de PostgreSQL (ver abajo).

### Opción A: `task migrate-down` (recomendado)

```sh
export DATABASE_URL="postgres://user:pass@localhost:5432/db?sslmode=disable"
task migrate-down
```

El `Taskfile.yml` ya exporta `DATABASE_URL` y llama a `scripts/safe-downgrade.sh`.

### Opción B: ejecutar el script directamente

```sh
export DATABASE_URL="postgres://user:pass@localhost:5432/db?sslmode=disable"
export BACKUP_DIR="/backups"   # opcional, default: /backups
sh scripts/safe-downgrade.sh
```

### Con base de datos en Docker (sin psql/pg_dump locales)

Si `psql` y `pg_dump` no están instalados en el host, define `DOCKER_DB_CONTAINER`:

```sh
export DATABASE_URL="postgres://cimarron:12345@localhost:5432/cimalert?sslmode=disable"
export DOCKER_DB_CONTAINER="cimalert-postgres-1"
export BACKUP_DIR="/tmp/opencode/backups"
sh scripts/safe-downgrade.sh
```

El script extrae usuario, contraseña y nombre de base de datos de `DATABASE_URL` y ejecuta
`psql` / `pg_dump` dentro del contenedor vía `docker exec`.

## Procedimiento de liberación (downgrade)

1. **Antes del downgrade:**
   ```sh
   export DATABASE_URL="..."
   export DOCKER_DB_CONTAINER="..."   # si la BD está en Docker
   task migrate-down
   ```
   Esto respalda las tablas afectadas a `BACKUP_DIR/backup_v<version>_<timestamp>.sql`, verifica
   que contiene datos y estructura, y solo entonces ejecuta `migrate down 1`.

2. **Si necesitas volver a subir:**
   ```sh
   task migrate-up
   ```
   Las tablas quedan vacías más el catálogo semilla (motivos por defecto).

3. **Restaurar las denuncias aceptadas:**
   ```sh
   sh scripts/restore_tablas.sh /backups/backup_v009_<timestamp>.sql
   ```

## Variables de entorno

| Variable | Default | Descripción |
|----------|---------|-------------|
| `DATABASE_URL` | (requerida) | Cadena de conexión a PostgreSQL |
| `MIGRATIONS_DIR` | `internal/db/migrations` | Carpeta con los archivos `.sql` de migración |
| `BACKUP_DIR` | `/backups` | Carpeta donde se escriben los respaldos |
| `DOCKER_DB_CONTAINER` | (vacío) | Nombre del contenedor Docker de PostgreSQL (opcional) |

## Comandos útiles

```sh
# Downgrade seguro (con backup automático)
task migrate-down DATABASE_URL="postgres://..."

# Subir migraciones pendientes
task migrate-up DATABASE_URL="postgres://..."

# Respaldo manual de tablas específicas
sh scripts/backup_tablas.sh backup /tmp/mi_backup.sql tabla1 tabla2

# Restaurar desde un respaldo
sh scripts/restore_tablas.sh /tmp/mi_backup.sql

# Verificar que un respaldo es válido
sh scripts/backup_tablas.sh verify /tmp/mi_backup.sql
```

## Notas

- `safe-downgrade.sh` solo hace backup si el `.down.sql` de la versión actual contiene líneas
  `DROP TABLE IF EXISTS public.tabla;`. Si no hay tablas que borrar, hace el downgrade directo.
- El backup se verifica antes del downgrade: si el archivo está vacío o no contiene `COPY` /
  `CREATE TABLE`, el script falla y no ejecuta el downgrade.
- Los scripts no leen archivos `.env` automáticamente. Carga las variables antes de ejecutarlos
  (por ejemplo con `set -a; . .env; set +a`) o expórtalas en el shell.
