import { describe, expect, it } from "vitest";
import {
    MAX_ARCHIVO_BYTES,
    archivoCabe,
    columnaDeError,
    formatBytes,
    nombreDeArchivo,
    resultadoDeError,
    shaCorto,
} from "./datasets";

const apiError = (status: number, message: string, data?: unknown) => Object.assign(new Error(message), { status, data });

describe("nombreDeArchivo", () => {
    it("lee filename entre comillas, sin comillas y filename*", () => {
        expect(nombreDeArchivo('attachment; filename="riesgo-historico-2026-11-19.csv"', "x.csv")).toBe("riesgo-historico-2026-11-19.csv");
        expect(nombreDeArchivo("attachment; filename=riesgo.xlsx", "x.csv")).toBe("riesgo.xlsx");
        expect(nombreDeArchivo("attachment; filename=\"a.csv\"; filename*=UTF-8''riesgo%20hist%C3%B3rico.csv", "x.csv")).toBe("riesgo histórico.csv");
    });

    it("usa el respaldo sin cabecera, sin nombre o con una ruta vacía", () => {
        expect(nombreDeArchivo(null, "x.csv")).toBe("x.csv");
        expect(nombreDeArchivo("attachment", "x.csv")).toBe("x.csv");
        expect(nombreDeArchivo('attachment; filename="carpeta/"', "x.csv")).toBe("x.csv");
        expect(nombreDeArchivo('attachment; filename="../../etc/riesgo.csv"', "x.csv")).toBe("riesgo.csv");
    });
});

describe("tamaño del archivo", () => {
    it("deja margen bajo 1 MiB para el multipart", () => {
        expect(archivoCabe(53 * 1024)).toBe(true);
        expect(archivoCabe(MAX_ARCHIVO_BYTES)).toBe(true);
        expect(archivoCabe(1024 * 1024)).toBe(false);
    });

    it("formatea bytes", () => {
        expect(formatBytes(900)).toBe("900 B");
        expect(formatBytes(53 * 1024)).toBe("53 KB");
        expect(formatBytes(1.5 * 1024 * 1024)).toBe("1.5 MB");
    });
});

describe("resultadoDeError", () => {
    it("422: errores por fila y total", () => {
        const errores = [{ fila: 3, columna: "Categoria", mensaje: 'la categoría "Otro" no existe en el catálogo' }];
        const r = resultadoDeError("a.csv", apiError(422, "hay 120 errores", { message: "x", errores, total_errores: 120 }));
        expect(r).toEqual({
            tipo: "filas",
            archivo: "a.csv",
            mensaje: "No se importó nada: hay 120 errores en las filas. Corrige el archivo y vuelve a subirlo.",
            errores,
            total: 120,
        });
        const uno = resultadoDeError("a.csv", apiError(422, "x", { message: "x", errores, total_errores: 1 }));
        expect(uno.tipo === "filas" && uno.mensaje).toBe("No se importó nada: 1 fila tiene un error. Corrige el archivo y vuelve a subirlo.");
    });

    it("409, 413, 400 y errores de red", () => {
        expect(resultadoDeError("a.csv", apiError(409, "ese archivo ya se importó"))).toEqual({ tipo: "error", archivo: "a.csv", mensaje: "Ese archivo ya se importó." });
        expect(resultadoDeError("a.csv", apiError(413, "Request Entity Too Large")).tipo === "error").toBe(true);
        expect(resultadoDeError("a.csv", apiError(400, "faltan columnas del formato: Latitud"))).toEqual({
            tipo: "error", archivo: "a.csv", mensaje: "Faltan columnas del formato: Latitud",
        });
        expect(resultadoDeError("a.csv", new Error("No hay conexión con el servidor.")).tipo).toBe("error");
        expect(resultadoDeError("a.csv", "raro")).toEqual({ tipo: "error", archivo: "a.csv", mensaje: "No se pudo importar el archivo." });
    });

    it("un 422 sin la forma esperada cae al mensaje", () => {
        expect(resultadoDeError("a.csv", apiError(422, "algo"))).toEqual({ tipo: "error", archivo: "a.csv", mensaje: "Algo" });
    });
});

describe("presentación", () => {
    it("acorta el sha256 y nombra la columna vacía", () => {
        expect(shaCorto("9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08")).toBe("9f86d081884c…");
        expect(shaCorto("abc")).toBe("abc");
        expect(columnaDeError("")).toBe("—");
        expect(columnaDeError("Latitud")).toBe("Latitud");
    });
});
