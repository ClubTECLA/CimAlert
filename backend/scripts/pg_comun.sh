# shellcheck shell=sh
# pg_comun.sh — funciones que comparten los scripts de respaldo. No se ejecuta
# solo: los demás lo cargan con `.`.
#
# Variables de entorno:
#   DATABASE_URL         cadena de conexión a PostgreSQL (requerida)
#   DOCKER_DB_CONTAINER  contenedor de PostgreSQL (opcional). Si se define,
#                        psql y pg_dump se ejecutan dentro de él.

: "${DATABASE_URL:?falta DATABASE_URL}"
DOCKER_DB_CONTAINER="${DOCKER_DB_CONTAINER:-}"

error() {
    echo "ERROR: $*" >&2
    exit 1
}

# en_pg <psql|pg_dump> [argumentos...]
# Dentro del contenedor se quita host:puerto de la URL, que son los del host, y
# la conexión va por el socket local.
en_pg() {
    programa="$1"
    shift
    if [ -n "$DOCKER_DB_CONTAINER" ]; then
        url=$(printf '%s' "$DATABASE_URL" | sed -E 's#^([a-z]+://([^/@]*@)?)[^/?]*#\1#')
        docker exec -i "$DOCKER_DB_CONTAINER" "$programa" -d "$url" "$@"
    else
        "$programa" -d "$DATABASE_URL" "$@"
    fi
}

# consulta <sql>: el resultado sin adornos. Si la base no responde, falla.
consulta() {
    en_pg psql -X -tAq -v ON_ERROR_STOP=1 -c "$1" </dev/null
}

# verificar <archivo> [tabla...]: falla si el respaldo quedó a medias (pg_dump
# escribe esa línea solo al terminar) o si le falta alguna de las tablas.
verificar() {
    archivo="$1"
    shift
    [ -s "$archivo" ] || error "respaldo vacío o inexistente: $archivo"
    grep -q '^-- PostgreSQL database dump complete' "$archivo" ||
        error "el respaldo está incompleto: $archivo"
    for tabla in "$@"; do
        grep -qF "CREATE TABLE public.$tabla (" "$archivo" ||
            error "al respaldo le falta la tabla $tabla: $archivo"
    done
}

# respaldar <archivo> [argumentos de pg_dump...]: solo deja el archivo en su
# lugar si pg_dump terminó bien. Lleva datos personales: nadie más lo puede leer.
respaldar() {
    destino="$1"
    shift
    [ ! -e "$destino" ] || error "ya existe $destino"
    if ! (umask 077 && en_pg pg_dump --no-owner --no-privileges "$@" </dev/null >"$destino.parcial"); then
        rm -f "$destino.parcial"
        error "pg_dump falló; no se guardó ningún respaldo"
    fi
    mv "$destino.parcial" "$destino"
    verificar "$destino"
}

# exigir_sin_conexiones: falla si alguien más usa la base, porque lo que se
# escriba durante la operación se perdería.
exigir_sin_conexiones() {
    [ "${PERMITIR_CONEXIONES:-}" != "1" ] || return 0
    n=$(consulta "SELECT count(*) FROM pg_stat_activity
        WHERE datname = current_database() AND pid <> pg_backend_pid()
          AND coalesce(backend_type, 'client backend') = 'client backend'") ||
        error "no se pudo consultar la base"
    [ "$n" = "0" ] ||
        error "hay $n conexiones abiertas a la base. Detén la API y cierra los clientes SQL, o usa PERMITIR_CONEXIONES=1 si sabes que nadie escribe."
}
