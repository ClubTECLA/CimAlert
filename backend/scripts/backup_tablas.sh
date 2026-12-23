#!/bin/sh
# backup_tablas.sh — respalda tablas específicas a un archivo SQL.
#
# Uso:
#   backup_tablas.sh backup <archivo.sql> <tabla1> [tabla2 ...]
#   backup_tablas.sh verify <archivo.sql>
#
# Variables de entorno:
#   DATABASE_URL  cadena de conexión a PostgreSQL (requerida)
set -eu

comando="${1:?falta comando (backup|verify)}"

case "$comando" in
  backup)
    archivo="${2:?falta archivo de salida}"
    shift 2
    [ $# -gt 0 ] || { echo "ERROR: se requiere al menos una tabla" >&2; exit 1; }

    PG_ARGS=""
    for t in "$@"; do
        PG_ARGS="$PG_ARGS -t public.$t"
    done

    pg_dump "$DATABASE_URL" --schema=public $PG_ARGS --no-owner --no-privileges > "$archivo"

    if [ ! -s "$archivo" ]; then
        echo "ERROR: el respaldo quedó vacío: $archivo" >&2
        exit 1
    fi
    echo "backup_tablas: respaldo escrito en $archivo (tablas: $*)"
    ;;

  verify)
    archivo="${2:?falta archivo de respaldo}"
    [ -s "$archivo" ] || { echo "ERROR: archivo vacío o inexistente: $archivo" >&2; exit 1; }
    grep -qE 'COPY |CREATE TABLE' "$archivo" || {
        echo "ERROR: el respaldo no parece contener datos ni estructura: $archivo" >&2
        exit 1
    }
    echo "backup_tablas: verificado $archivo"
    ;;

  *)
    echo "Uso: $0 {backup|verify} <archivo.sql> [tablas...]" >&2
    exit 1
    ;;
esac
