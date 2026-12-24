#!/bin/sh
# safe-downgrade.sh — revierte la última migración, con un respaldo verificado
# de lo que su .down.sql va a borrar.
#
#  * Tablas que borra (DROP TABLE): un respaldo que restore_tablas.sh puede
#    devolver después de volver a subir la migración.
#  * Cualquier otra pérdida (columnas, filas, o un DROP TABLE que no se sepa
#    leer): además, un respaldo de la base completa.
#
# Uso:
#   safe-downgrade.sh
#
# Variables de entorno (además de las de pg_comun.sh):
#   MIGRATIONS_DIR        carpeta con los .sql (default: internal/db/migrations)
#   BACKUP_DIR            carpeta de los respaldos (default: backups)
#   PERMITIR_CONEXIONES   con 1, no exige que la API esté detenida
set -eu
. "$(dirname "$0")/pg_comun.sh"

MIGRATIONS_DIR="${MIGRATIONS_DIR:-internal/db/migrations}"
BACKUP_DIR="${BACKUP_DIR:-backups}"

command -v migrate >/dev/null || error "falta migrate en el PATH"

# 1. Versión actual. Un error de conexión no es lo mismo que una base vacía.
existe=$(consulta "SELECT to_regclass('public.schema_migrations') IS NOT NULL") || error "no se pudo consultar la base"
estado=""
[ "$existe" != "t" ] || estado=$(consulta "SELECT version || ' ' || dirty FROM public.schema_migrations") || error "no se pudo leer la versión"
[ -n "$estado" ] || { echo "safe-downgrade: no hay migraciones aplicadas; nada que revertir"; exit 0; }
version="${estado% *}"
[ "${estado#* }" = "false" ] || error "la versión $version quedó a medias (dirty); arréglala antes de revertir"

# migrate usa DATABASE_URL y el respaldo puede salir de DOCKER_DB_CONTAINER.
en_migrate=$(migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" version 2>&1) || error "migrate: $en_migrate"
[ "$en_migrate" = "$version" ] || error "DATABASE_URL está en la versión $en_migrate y DOCKER_DB_CONTAINER en la $version: no son la misma base"

# 2. El down.sql de esa versión y la versión a la que se vuelve.
down="" anterior=""
for f in "$MIGRATIONS_DIR"/*.down.sql; do
    n=$(basename "$f" | sed -E 's/^0*([0-9]+)_.*/\1/')
    if [ "$n" -eq "$version" ]; then
        down="$f"
    elif [ "$n" -lt "$version" ] && [ "$n" -gt "${anterior:-0}" ]; then
        anterior="$n"
    fi
done
[ -n "$down" ] || error "no hay down.sql para la versión $version en $MIGRATIONS_DIR"

# 3. Qué borra: una sentencia por línea, sin comentarios y en minúsculas.
sentencias=$(sed 's/--.*//' "$down" | tr '\n\t' '  ' | tr 'A-Z;' 'a-z\n' | sed -E 's/ +/ /g; s/^ //; s/ $//')
borradas=$(printf '%s\n' "$sentencias" | sed -nE 's/^drop table (if exists )?//p' |
    sed -E 's/ (cascade|restrict)$//' | tr ',' '\n' | sed -E 's/^ *(public\.)?//; s/ *$//')

completo=""
if printf '%s\n' "$sentencias" | grep -v '^drop table ' |
    grep -qE 'drop (table|column|schema|materialized)|delete from|truncate|update '; then
    completo=1
fi
set -f
set --
for tabla in $borradas; do
    case "$tabla" in
    *[!a-z0-9_]*) completo=1 ;;
    *) [ "$(consulta "SELECT to_regclass('public.$tabla') IS NOT NULL")" != "t" ] || set -- "$@" "$tabla" ;;
    esac
done

# 4. Respaldos.
if [ -n "$completo" ] || [ $# -gt 0 ]; then
    exigir_sin_conexiones
    mkdir -p "$BACKUP_DIR"
    base="$BACKUP_DIR/backup_v${version}_$(date +%Y%m%d_%H%M%S)_$$"
fi
if [ -n "$completo" ]; then
    respaldar "${base}_completo.sql"
    echo "safe-downgrade: respaldo de la base completa en ${base}_completo.sql"
fi
if [ $# -gt 0 ]; then
    sh "$(dirname "$0")/backup_tablas.sh" backup "$base.sql" "$@"
    verificar "$base.sql" "$@"
fi

# 5. Con la versión de destino fija, dos ejecuciones a la vez no revierten dos
# migraciones: la segunda ya la encuentra revertida.
if [ -n "$anterior" ]; then
    migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" goto "$anterior"
else
    migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" down 1
fi
echo "safe-downgrade: versión $version revertida; la base queda en la ${anterior:-0}"
