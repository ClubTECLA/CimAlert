import { describe, expect, it } from "vitest";
import { prepareTags, tagDrafts } from "./categoryTags";

const category = {
    id: 1, nombre: "bache", etiqueta: "Bache", tiempo_limite: null, radio: null,
    color: "#066ed6", esta_activo: true, version_tags: 3,
    tags: [{ id: 4, nombre: "Grande", peso: 2 }, { id: 9, nombre: "Profundo", peso: 5 }],
};
const drafts = tagDrafts(category.tags);

describe("etiquetas de categoría", () => {
    it("omite el catálogo al guardar otros cambios", () => {
        expect(prepareTags(drafts, category).update).toEqual({});
    });

    it("conserva el id al editar, omite el eliminado y agrega sin id", () => {
        const result = prepareTags([
            { ...drafts[0], nombre: " Ancho ", peso: "7" },
            { key: -1, nombre: "Inundado", peso: "1" },
        ], category);
        expect(result.update).toEqual({
            version_tags: 3,
            tags: [{ id: 4, nombre: "Ancho", peso: 7 }, { nombre: "Inundado", peso: 1 }],
        });
    });

    it("envía la lista vacía al borrar todas", () => {
        expect(prepareTags([], category).update).toEqual({ tags: [], version_tags: 3 });
    });

    it.each([" ", " GRANDE ", "a".repeat(51)])("rechaza el nombre %s", nombre => {
        expect(prepareTags([...drafts, { key: -1, nombre, peso: "1" }], category).error).toBeTruthy();
    });

    it.each(["", "0", "1.5", "1001"])("rechaza el peso %s", peso => {
        expect(prepareTags([{ ...drafts[0], peso }], category).error).toBeTruthy();
    });
});
