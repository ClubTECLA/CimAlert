#!/bin/sh
# restore_tablas.sh — restaura tablas desde un respaldo generado por
# backup_tablas.sh o safe-downgrade.sh.
#
# Uso:
#   restore_tablas.sh <archivo.sql>
#
# Variables de entorno:
#   DATABASE_URL  cadena de conexión a PostgreSQL (requerida)
set -eu

archivo="${1:?falta archivo de respaldo}"
[ -f "$archivo" ] || { echo "ERROR: no existe $archivo" >&2; exit 1; }

psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f "$archivo"

echo "restore_tablas: restaurado desde $archivo"
