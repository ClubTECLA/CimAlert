const MAX_LENGTH = 100;

export function prepareCategoryName(input: string, existing?: { nombre: string; etiqueta: string } | null) {
    // Al editar, trim() podría borrar caracteres que la API conserva, como U+FEFF.
    if (existing) return { nombre: existing.nombre, etiqueta: existing.etiqueta };

    const etiqueta = input.trim();
    const nombre = categorySlug(etiqueta);
    if (!nombre) return { error: "Es necesario que ingreses un nombre para la categoria" };
    if ([...etiqueta].length > MAX_LENGTH) return { error: "El nombre debe tener máximo 100 caracteres" };
    return { nombre, etiqueta };
}

/**
 * Nombre interno (incidente.nombre) de una categoría nueva, a partir de lo que escribió el administrador:
 * "Árbol caído" → "arbol_caido". No cambia después, aunque se cambie el nombre visible (incidente.etiqueta).
 * Vacío si el texto no tiene ninguna letra ni número.
 */
export function categorySlug(etiqueta: string): string {
    const slug = etiqueta
        .normalize("NFD")
        .replace(/\p{Mn}/gu, "")
        .toLowerCase()
        .replace(/[^\p{L}\p{N}]+/gu, "_");
    // Por caracteres y no con slice, que puede partir en dos una letra fuera del plano básico.
    return [...slug].slice(0, MAX_LENGTH).join("").replace(/^_|_$/g, "");
}
