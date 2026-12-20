import { describe, expect, it } from "vitest";
import { prepareTags, tagDrafts } from "./categoryTags";

const category = {
    id: 1, nombre: "bache", etiqueta: "Bache", tiempo_limite: null, radio: null,
    color: "#066ed6", esta_activo: true, version_tags: 3,
    tags: [{ id: 4, nombre: "Grande", peso: 2 }, { id: 9, nombre: "Profundo", peso: 5 }],
};
const drafts = tagDrafts(category.tags);

describe("etiquetas de categoría", () => {
    it.each([["ΑΣ", "ασ"], ["İ", "i"], ["\u0085Grande", "grande"]])(
        "detecta los duplicados %s y %s como el backend",
        (first, second) => {
            const result = prepareTags([
                { key: -1, nombre: first, peso: "1" },
                { key: -2, nombre: second, peso: "2" },
            ]);
            expect(result.error).toContain("repetir");
        }
    );

    it("distingue la i con punto combinado de la mayúscula İ", () => {
        expect(prepareTags([
            { key: -1, nombre: "İ", peso: "1" },
            { key: -2, nombre: "i\u0307", peso: "2" },
        ]).error).toBeUndefined();
    });

    it("avisa solo de las bajas reales al volver a agregar una etiqueta", () => {
        const result = prepareTags([{ key: -1, nombre: " grande ", peso: "8" }], category);
        expect(result.removed).toEqual([category.tags[1]]);
    });

    it("no reutiliza por nombre cuando el borrador ya tiene otro id", () => {
        const result = prepareTags([{ ...drafts[1], nombre: "Grande" }], category);
        expect(result.removed).toEqual([category.tags[0]]);
    });

    it("al recargar y reintentar utiliza el catálogo y la versión recientes", () => {
        const latest = { ...category, version_tags: 4, tags: [{ id: 12, nombre: "Nuevo", peso: 3 }] };
        const reloaded = tagDrafts(latest.tags);
        expect(prepareTags(reloaded, latest).update).toEqual({});
        const retry = prepareTags([{ ...reloaded[0], peso: "4" }], latest);
        expect(retry.update).toEqual({ version_tags: 4, tags: [{ id: 12, nombre: "Nuevo", peso: 4 }] });
    });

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
