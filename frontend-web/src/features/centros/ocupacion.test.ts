import { describe, expect, it } from "vitest";
import { leerOcupacion } from "./ocupacion";

const registrado = { cantidad: 20 };
const sinRegistrar = { cantidad: null };

describe("leerOcupacion", () => {
    it("envía la capacidad y las personas, incluidas 0 y el refugio lleno", () => {
        expect(leerOcupacion("80", " 30 ", registrado)).toEqual({ cambios: { capacidad: 80, cantidad: 30 } });
        expect(leerOcupacion("80", "0", registrado)).toEqual({ cambios: { capacidad: 80, cantidad: 0 } });
        expect(leerOcupacion("80", "80", registrado)).toEqual({ cambios: { capacidad: 80, cantidad: 80 } });
    });

    it("personas vacío solo vale si nunca se registraron", () => {
        expect(leerOcupacion("80", "", sinRegistrar)).toEqual({ cambios: { capacidad: 80 } });
        expect(leerOcupacion("80", "", registrado)).toHaveProperty("error");
    });

    it("rechaza más personas que capacidad", () => {
        expect(leerOcupacion("29", "30", registrado)).toHaveProperty("error");
    });

    it.each(["", "-1", "1.5", "1e3", "abc", "2147483648"])("rechaza la capacidad %j", (texto) => {
        expect(leerOcupacion(texto, "0", registrado)).toHaveProperty("error");
    });
});
