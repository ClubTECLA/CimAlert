const MAX_LENGTH = 100;

/**
 * Nombre interno (incidente.nombre) de una categoría nueva, a partir de lo que escribió el administrador:
 * "Árbol caído" → "arbol_caido". No cambia después, aunque se cambie el nombre visible (incidente.etiqueta).
 * Vacío si el texto no tiene ninguna letra ni número.
 */
export function categorySlug(etiqueta: string): string {
    return etiqueta
        .normalize("NFD")
        .replace(/\p{Mn}/gu, "")
        .toLowerCase()
        .replace(/[^\p{L}\p{N}]+/gu, "_")
        .slice(0, MAX_LENGTH)
        .replace(/^_|_$/g, "");
}
