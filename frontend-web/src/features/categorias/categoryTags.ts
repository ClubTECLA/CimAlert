import type { ApiIncidente } from "@/types/api-types";

export type TagDraft = { key: number; id?: number; nombre: string; peso: string };

export function tagDrafts(tags: ApiIncidente["tags"]): TagDraft[] {
    return tags.map(({ id, nombre, peso }) => ({ key: id, id, nombre, peso: String(peso) }));
}

function tagNameKey(name: string) {
    // Go usa minúsculas simples por punto de código, sin sigma contextual ni expansión de İ.
    return Array.from(name, char => char === "İ" ? "i" : char.toLowerCase()).join("");
}

const ESPACIO = /\p{White_Space}/u;

// Como strings.TrimSpace de Go; trim() no quita los mismos espacios. Desde los extremos y no con una regex anclada al
// final, que con un nombre lleno de espacios por dentro tarda segundos y congela la página.
function trimSpace(text: string) {
    let start = 0;
    let end = text.length;
    while (start < end && ESPACIO.test(text[start])) start++;
    while (end > start && ESPACIO.test(text[end - 1])) end--;
    return text.slice(start, end);
}

export function prepareTags(drafts: TagDraft[], category?: ApiIncidente | null) {
    const tags = drafts.map(({ id, nombre, peso }) => ({
        ...(id === undefined ? {} : { id }),
        nombre: trimSpace(nombre),
        peso: Number(peso),
    }));
    const names = tags.map(tag => tagNameKey(tag.nombre));
    if (tags.some(tag => !tag.nombre || [...tag.nombre].length > 50)) {
        return { error: "Cada etiqueta debe tener entre 1 y 50 caracteres." } as const;
    }
    if (new Set(names).size !== names.length) {
        return { error: "Los nombres de las etiquetas no se pueden repetir." } as const;
    }
    if (tags.some(tag => !Number.isInteger(tag.peso) || tag.peso < 1 || tag.peso > 1000)) {
        return { error: "El peso debe ser un número entero entre 1 y 1000." } as const;
    }
    const retained = new Set(tags.map(tag => tag.id));
    const reusable = new Set(tags.filter(tag => tag.id === undefined).map(tag => tagNameKey(tag.nombre)));
    const removed = category?.tags.filter(tag =>
        !retained.has(tag.id) && !reusable.delete(tagNameKey(tag.nombre))
    ) ?? [];
    const unchanged = category && tags.length === category.tags.length && tags.every((tag, i) => {
        const original = category.tags[i];
        return original.id === tag.id && original.nombre === tag.nombre && original.peso === tag.peso;
    });
    return { tags, removed, update: category && !unchanged ? { tags, version_tags: category.version_tags } : {} };
}
