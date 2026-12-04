import type { ApiErrorFilaImportacion, ApiErrorImportacion } from "@/types/api-types";

// Lógica pura de la importación de datasets y de la exportación del riesgo (ver backend/GUIA_RIESGO.md, "Datasets").

/**
 * Tamaño máximo del archivo. El backend acepta 1 MiB por petición, multipart incluido (encabezados y separadores):
 * se dejan 8 KiB de margen para avisar antes de subir en vez de recibir un 413.
 */
export const MAX_ARCHIVO_BYTES = 1024 * 1024 - 8 * 1024;

/** Lo que acepta el selector de archivos: .xlsx o .csv (el backend reconoce el formato por el contenido). */
export const ARCHIVOS_ACEPTADOS =
    ".xlsx,.csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet,text/csv";

/** El archivo cabe en una petición. */
export function archivoCabe(bytes: number) {
    return bytes <= MAX_ARCHIVO_BYTES;
}

/** "1.2 MB", "53 KB": tamaño para el aviso de archivo demasiado grande. */
export function formatBytes(bytes: number) {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

/** Los primeros 12 caracteres del sha256: identifica al dataset en la lista sin ocupar toda la fila. */
export function shaCorto(sha256: string) {
    return sha256.length > 12 ? `${sha256.slice(0, 12)}…` : sha256;
}

/**
 * Nombre del archivo exportado desde Content-Disposition (`attachment; filename="riesgo-historico-2026-11-19.csv"`,
 * o `filename*=UTF-8''…`). Sin cabecera o sin nombre usable, el respaldo.
 */
export function nombreDeArchivo(contentDisposition: string | null, respaldo: string) {
    if (!contentDisposition) return respaldo;
    const extendido = /filename\*\s*=\s*(?:UTF-8|utf-8)''([^;]+)/.exec(contentDisposition);
    if (extendido) {
        try {
            return limpiarNombre(decodeURIComponent(extendido[1].trim())) || respaldo;
        } catch {
            // Codificación inválida: se intenta con filename.
        }
    }
    const simple = /filename\s*=\s*(?:"([^"]*)"|([^;]+))/.exec(contentDisposition);
    const nombre = simple?.[1] ?? simple?.[2]?.trim();
    return (nombre && limpiarNombre(nombre)) || respaldo;
}

// Sin rutas: el nombre lo pone el navegador en la carpeta de descargas.
function limpiarNombre(nombre: string) {
    return nombre.split(/[\\/]/).pop()?.trim() ?? "";
}

/** Resultado de un intento de importación, listo para mostrar. */
export type ResultadoImportacion =
    | { tipo: "ok"; archivo: string; reportes: number }
    | { tipo: "filas"; archivo: string; mensaje: string; errores: ApiErrorFilaImportacion[]; total: number }
    | { tipo: "error"; archivo: string; mensaje: string };

/** Primera letra en mayúscula: los mensajes del backend empiezan en minúscula ("ese archivo ya se importó"). */
function capitalizar(texto: string) {
    return texto ? texto[0].toLocaleUpperCase("es-MX") + texto.slice(1) : texto;
}

function esErrorImportacion(data: unknown): data is ApiErrorImportacion {
    return typeof data === "object" && data !== null && "errores" in data && Array.isArray(data.errores)
        && "total_errores" in data && typeof data.total_errores === "number";
}

/**
 * Convierte el error de POST /riesgo/datasets en lo que ve el usuario. `error` es lo que lanza lib/http: un Error
 * con `status` y `data` (el cuerpo JSON).
 */
export function resultadoDeError(archivo: string, error: unknown): ResultadoImportacion {
    const status = typeof error === "object" && error !== null && "status" in error ? error.status : undefined;
    const data = typeof error === "object" && error !== null && "data" in error ? error.data : undefined;
    const mensaje = error instanceof Error && error.message ? error.message : "No se pudo importar el archivo.";

    if (status === 422 && esErrorImportacion(data)) {
        const filas = data.total_errores === 1 ? "1 fila tiene un error" : `hay ${data.total_errores} errores en las filas`;
        return {
            tipo: "filas",
            archivo,
            mensaje: `No se importó nada: ${filas}. Corrige el archivo y vuelve a subirlo.`,
            errores: data.errores,
            total: data.total_errores,
        };
    }
    if (status === 409) return { tipo: "error", archivo, mensaje: "Ese archivo ya se importó." };
    if (status === 413) return { tipo: "error", archivo, mensaje: "El archivo es demasiado grande: el máximo es 1 MiB." };
    return { tipo: "error", archivo, mensaje: capitalizar(mensaje) };
}

/** La columna de un error por fila; vacía significa que el problema es la fila completa (p. ej. la ubicación). */
export function columnaDeError(columna: string) {
    return columna || "—";
}
