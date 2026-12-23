#!/bin/sh
# safe-downgrade.sh — downgrade controlado con backup verificado de las tablas
# que el down.sql de la versión actual va a borrar.
#
# Detecta automáticamente la versión actual en schema_migrations, lee el
# archivo 0NN_*.down.sql correspondiente, extrae los nombres de tabla de las
# líneas "DROP TABLE IF EXISTS public.tabla;" y hace un pg_dump verificado de
# solo esas tablas antes de ejecutar migrate down 1.
#
# Uso:
#   safe-downgrade.sh
#
# Variables de entorno:
#   DATABASE_URL    cadena de conexión a PostgreSQL (requerida)
#   MIGRATIONS_DIR  carpeta con los archivos .sql (default: internal/db/migrations)
#   BACKUP_DIR      carpeta donde se escriben los respaldos (default: /backups)
set -eu

MIGRATIONS_DIR="${MIGRATIONS_DIR:-internal/db/migrations}"
BACKUP_DIR="${BACKUP_DIR:-/backups}"

# 1. Versión actual registrada en la base.
VERSION=$(psql "$DATABASE_URL" -tAq -c "SELECT version FROM public.schema_migrations ORDER BY version DESC LIMIT 1" 2>/dev/null || true)
VERSION=$(echo "$VERSION" | sed 's/^0*//')
[ -n "$VERSION" ] || { echo "safe-downgrade: no hay schema_migrations; nada que revertir" >&2; exit 0; }

# 2. Buscar el down.sql de esa versión.
DOWN_FILE=$(ls "$MIGRATIONS_DIR" 2>/dev/null | grep -E "^0*${VERSION}_.*\.down\.sql$" | head -1 || true)
[ -n "$DOWN_FILE" ] || {
    echo "safe-downgrade: no se encontró down.sql para la versión $VERSION en $MIGRATIONS_DIR" >&2
    exit 1
}

# 3. Extraer nombres de tabla de las líneas DROP TABLE del down.sql.
TABLAS=""
while IFS= read -r linea; do
    tabla=$(echo "$linea" | sed -n 's/.*DROP TABLE IF EXISTS public\.\([a-zA-Z0-9_]*\).*/\1/p')
    [ -n "$tabla" ] && TABLAS="$TABLAS $tabla"
done < "$MIGRATIONS_DIR/$DOWN_FILE"

TABLAS=$(echo "$TABLAS" | xargs)  # quitar espacios sobrantes

# 4. Si no hay tablas que respaldar, downgrade directo.
if [ -z "$TABLAS" ]; then
    echo "safe-downgrade: versión $VERSION ($DOWN_FILE) no tiene tablas para respaldar; downgrade directo"
    migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" down 1
    echo "safe-downgrade: downgrade a versión $((VERSION - 1)) completado"
    exit 0
fi

# 5. Backup verificado de esas tablas.
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
ARCHIVO="$BACKUP_DIR/backup_v${VERSION}_${TIMESTAMP}.sql"
mkdir -p "$BACKUP_DIR"

PG_ARGS=""
for t in $TABLAS; do
    PG_ARGS="$PG_ARGS -t public.$t"
done

pg_dump "$DATABASE_URL" --schema=public $PG_ARGS --no-owner --no-privileges > "$ARCHIVO"

if [ ! -s "$ARCHIVO" ]; then
    echo "ERROR: el respaldo quedó vacío: $ARCHIVO" >&2
    exit 1
fi

if ! grep -qE 'COPY |CREATE TABLE' "$ARCHIVO"; then
    echo "ERROR: el respaldo no parece contener datos ni estructura: $ARCHIVO" >&2
    exit 1
fi

echo "safe-downgrade: respaldo verificado en $ARCHIVO (tablas: $TABLAS)"

# 6. Ejecutar el downgrade.
migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" down 1

echo "safe-downgrade: downgrade a versión $((VERSION - 1)) completado. Respaldo en $ARCHIVO"
