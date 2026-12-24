# Revertir una migración sin perder datos

Revertir una migración ejecuta su `.down.sql`, que puede borrar tablas con datos de usuarios.
Por ejemplo, revertir `009_denuncias_contenido` borra todas las denuncias, y volver a subirla
crea las tablas vacías, solo con los motivos de siempre.

Por eso `task migrate-down` guarda antes un respaldo de lo que se va a borrar.

## Revertir la última migración

1. **Detén la API** (y no la vuelvas a levantar hasta terminar). Lo que alguien escriba
   después del respaldo se perdería aunque haya recibido un 201. El script se niega a seguir
   si ve otras conexiones a la base, pero la API puede estar encendida sin ninguna abierta:
   detenla tú.

2. **Revierte:**

   ```sh
   cd backend
   task migrate-down DATABASE_URL="postgres://usuario:clave@localhost:5432/base?sslmode=disable"
   ```

   Necesita `migrate`, `psql` y `pg_dump`. Si los dos últimos no están instalados, define
   `DOCKER_DB_CONTAINER` con el nombre del contenedor de PostgreSQL y se usan los de ahí:

   ```sh
   DOCKER_DB_CONTAINER=mi-postgres task migrate-down DATABASE_URL="postgres://..."
   ```

3. **Guarda la ruta del respaldo** que imprime el script. Si el respaldo falla, la migración
   no se revierte.

## Recuperar los datos

Con la API detenida, vuelve a subir la migración y restaura el archivo que imprimió el paso 2:

```sh
task migrate-up DATABASE_URL="postgres://..."
DATABASE_URL="postgres://..." sh scripts/restore_tablas.sh backups/backup_v9_<fecha>.sql
```

- **Reemplaza** esas tablas: lo que tengan en ese momento se pierde.
- Va en una transacción: si algo falla, la base queda como estaba.
- Falla si entretanto se borró algo a lo que apuntan los datos (por ejemplo, un comentario
  denunciado o la cuenta de quien denunció). El error dice cuál es.

## Qué se respalda

| El `.down.sql`… | Respaldo |
|---|---|
| borra tablas | `backup_v<versión>_<fecha>.sql`, con esas tablas. Se restaura como arriba. |
| borra columnas o filas, o tiene un `DROP TABLE` que el script no sabe leer | Además, `…_completo.sql`, con toda la base. |
| no borra datos (índices, funciones, vistas) | Ninguno. |

`restore_tablas.sh` **no** sirve con un respaldo completo. Restáuralo en una base nueva y
vacía, y copia de ahí lo que necesites:

```sh
createdb recuperada
psql -d recuperada -v ON_ERROR_STOP=1 -f backups/backup_v8_<fecha>_completo.sql
```

Los respaldos tienen datos personales. Se crean legibles solo para tu usuario y
`backend/backups/` está en `.gitignore`; bórralos cuando ya no hagan falta.

## Respaldar tablas a mano

```sh
sh scripts/backup_tablas.sh backup respaldo.sql tabla1 tabla2
sh scripts/backup_tablas.sh verify respaldo.sql tabla1 tabla2
```

## Variables de entorno

Los scripts no leen el `.env`; defínelas antes.

| Variable | Default | Descripción |
|---|---|---|
| `DATABASE_URL` | (requerida) | Conexión a PostgreSQL. `task` la recibe como argumento o del entorno. |
| `DOCKER_DB_CONTAINER` | (vacío) | Contenedor donde ejecutar `psql` y `pg_dump`. Debe ser la misma base que `DATABASE_URL`. |
| `BACKUP_DIR` | `backups` | Carpeta de los respaldos. |
| `MIGRATIONS_DIR` | `internal/db/migrations` | Carpeta de las migraciones. |
| `PERMITIR_CONEXIONES` | (vacío) | Con `1`, no exige que la base esté sin otras conexiones. |
