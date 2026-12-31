import { describe, expect, it } from "vitest";
import { categorySlug, prepareCategoryName } from "./categoryName";

describe("prepareCategoryName", () => {
    it.each(["\uFEFF", "\uFEFFAlumbrado\uFEFF"])("conserva la etiqueta original de la API al editar (%j)", etiqueta => {
        const original = { nombre: "luz", etiqueta };
        expect(prepareCategoryName("Otro nombre", original)).toEqual(original);
    });

    it.each(["\uFEFF", "   ", "a".repeat(101)])("rechaza nombres inválidos al crear (%#)", input => {
        expect(prepareCategoryName(input).error).toBeDefined();
    });

    it("recorta el texto y genera el identificador al crear", () => {
        expect(prepareCategoryName("  Árbol caído  ")).toEqual({ nombre: "arbol_caido", etiqueta: "Árbol caído" });
    });
});

describe("categorySlug", () => {
    it.each([
        ["Socavón", "socavon"],
        ["  Árbol caído ", "arbol_caido"],
        ["Fuga de agua / drenaje", "fuga_de_agua_drenaje"],
        ["Daño en CFE 2", "dano_en_cfe_2"],
        ["¡¿!?", ""],
    ])("%s → %s", (etiqueta, slug) => {
        expect(categorySlug(etiqueta)).toBe(slug);
    });

    it("no pasa de 100 caracteres", () => {
        expect(categorySlug("a".repeat(120))).toHaveLength(100);
    });

    it("al recortar no parte una letra de dos unidades UTF-16", () => {
        expect(categorySlug("a".repeat(99) + "𠀀𠀀")).toBe("a".repeat(99) + "𠀀");
    });
});
