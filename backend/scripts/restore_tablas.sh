#!/bin/sh
# restore_tablas.sh — restaura las tablas de un respaldo de backup_tablas.sh o
# safe-downgrade.sh. REEMPLAZA esas tablas: lo que tengan ahora se pierde. Va en
# una transacción: si algo falla, la base queda como estaba.
#
# Uso:
#   restore_tablas.sh <archivo.sql>
#
# Variables de entorno: ver pg_comun.sh. Con PERMITIR_CONEXIONES=1 no exige que
# la API esté detenida.
set -eu
. "$(dirname "$0")/pg_comun.sh"

archivo="${1:?falta archivo de respaldo}"
verificar "$archivo"
grep -q '^DROP TABLE IF EXISTS ' "$archivo" ||
    error "no es un respaldo de tablas (ver GUIA_DOWNGRADE.md para uno completo): $archivo"
exigir_sin_conexiones

en_pg psql -X -q -1 -v ON_ERROR_STOP=1 <"$archivo" >/dev/null

echo "restore_tablas: restaurado desde $archivo"
