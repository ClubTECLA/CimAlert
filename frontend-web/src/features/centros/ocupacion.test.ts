import { describe, expect, it } from "vitest";
import { leerOcupacion } from "./ocupacion";

const registrado = { capacidad: 100, cantidad: 20 };
const sinRegistrar = { capacidad: null, cantidad: null };

describe("leerOcupacion", () => {
    it("envía la capacidad y las personas, incluidas 0 y el refugio lleno", () => {
        expect(leerOcupacion("80", " 30 ", registrado)).toEqual({ cambios: { capacidad: 80, cantidad: 30 } });
        expect(leerOcupacion("80", "0", registrado)).toEqual({ cambios: { capacidad: 80, cantidad: 0 } });
        expect(leerOcupacion("80", "80", registrado)).toEqual({ cambios: { capacidad: 80, cantidad: 80 } });
    });

    it("envía solo lo que cambió, para no pisar lo que guardó otro administrador", () => {
        expect(leerOcupacion("120", "20", registrado)).toEqual({ cambios: { capacidad: 120 } });
        expect(leerOcupacion("100", "35", registrado)).toEqual({ cambios: { cantidad: 35 } });
        expect(leerOcupacion("100", "20", registrado)).toEqual({ cambios: {} });
    });

    it("registrar 0 personas por primera vez sí es un cambio", () => {
        expect(leerOcupacion("80", "0", sinRegistrar)).toEqual({ cambios: { capacidad: 80, cantidad: 0 } });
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
