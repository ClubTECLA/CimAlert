import { describe, expect, it } from "vitest";
import { boostOpacity, prepararIcono, toSilhouette } from "./prepararIcono";

/** Imagen de 4 × 4 con un cuadro de 2 × 2 (columnas 1-2, filas 1-2) sobre un fondo. */
function square(background: number[], drawing: number[]) {
    const pixels = new Uint8ClampedArray(4 * 4 * 4);
    for (let y = 0; y < 4; y++) {
        for (let x = 0; x < 4; x++) {
            const inside = x >= 1 && x <= 2 && y >= 1 && y <= 2;
            pixels.set(inside ? drawing : background, (y * 4 + x) * 4);
        }
    }
    return pixels;
}

const pixel = (pixels: Uint8ClampedArray, x: number, y: number) => [...pixels.slice((y * 4 + x) * 4, (y * 4 + x) * 4 + 4)];
const BOX = { x: 1, y: 1, width: 2, height: 2 };

describe("toSilhouette", () => {
    it("con transparencia, el dibujo es lo opaco y queda en blanco", () => {
        const pixels = square([0, 0, 0, 0], [10, 20, 30, 255]);
        expect(toSilhouette(pixels, 4, 4)).toEqual(BOX);
        expect(pixel(pixels, 1, 1)).toEqual([255, 255, 255, 255]);
        expect(pixel(pixels, 0, 0)[3]).toBe(0);
    });

    it.each([
        ["negro sobre blanco", [255, 255, 255, 255], [0, 0, 0, 255]],
        ["blanco sobre azul", [6, 110, 214, 255], [255, 255, 255, 255]],
    ])("sin transparencia quita el fondo liso: %s", (_, background, drawing) => {
        const pixels = square(background, drawing);
        expect(toSilhouette(pixels, 4, 4)).toEqual(BOX);
        expect(pixel(pixels, 1, 1)).toEqual([255, 255, 255, 255]);
        expect(pixel(pixels, 0, 0)[3]).toBe(0);
    });

    it("una imagen lisa o vacía no tiene dibujo", () => {
        expect(toSilhouette(square([200, 0, 0, 255], [205, 0, 0, 255]), 4, 4)).toBeNull();
        expect(toSilhouette(square([0, 0, 0, 0], [0, 0, 0, 0]), 4, 4)).toBeNull();
    });
});

describe("boostOpacity", () => {
    it("un dibujo tenue queda opaco y conserva sus bordes suaves", () => {
        const pixels = new Uint8ClampedArray([255, 255, 255, 0, 255, 255, 255, 32, 255, 255, 255, 64]);
        boostOpacity(pixels);
        expect([pixels[3], pixels[7], pixels[11]]).toEqual([0, 128, 255]);
    });
});

describe("prepararIcono", () => {
    it("rechaza otros formatos y archivos pesados sin abrirlos", async () => {
        await expect(prepararIcono(new File(["x"], "a.txt", { type: "text/plain" }))).rejects.toThrow("Formato no soportado");
        await expect(prepararIcono(new File([new Uint8Array(5 * 1024 * 1024 + 1)], "a.png", { type: "image/png" })))
            .rejects.toThrow("más de 5 MB");
    });
});
