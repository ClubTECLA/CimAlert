#!/bin/sh
# backup_tablas.sh — respalda tablas del esquema public a un archivo SQL.
#
# Uso:
#   backup_tablas.sh backup <archivo.sql> <tabla1> [tabla2 ...]
#   backup_tablas.sh verify <archivo.sql> [tabla1 ...]
#
# Variables de entorno: ver pg_comun.sh.
set -eu
. "$(dirname "$0")/pg_comun.sh"

comando="${1:?falta comando (backup|verify)}"
archivo="${2:?falta el archivo del respaldo}"
shift 2

case "$comando" in
backup)
    [ $# -gt 0 ] || error "se requiere al menos una tabla"
    tablas="$*"
    # Cambia cada tabla por "-t public.tabla", sin partir ni expandir nombres.
    for tabla in "$@"; do
        shift
        set -- "$@" -t "public.$tabla"
    done
    # --clean: al restaurar, reemplaza las tablas que ya existan.
    respaldar "$archivo" --clean --if-exists "$@"
    echo "backup_tablas: respaldo verificado en $archivo (tablas: $tablas)"
    ;;
verify)
    verificar "$archivo" "$@"
    echo "backup_tablas: verificado $archivo"
    ;;
*)
    echo "Uso: $0 {backup|verify} <archivo.sql> [tablas...]" >&2
    exit 1
    ;;
esac
