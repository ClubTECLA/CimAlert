import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { apiUrl, sessionToken } from "@/lib/http";
import { formatearUsuariosActivos, obtenerEstadisticas } from "./estadisticas.services";

const fetchMock = vi.fn();

beforeEach(() => {
    sessionToken.clear();
    vi.stubGlobal("fetch", fetchMock);
    fetchMock.mockReset();
});

afterEach(() => {
    vi.unstubAllGlobals();
});

describe("obtenerEstadisticas", () => {
    it("pide los contadores sin token pero con la cookie incluida", async () => {
        fetchMock.mockResolvedValue(new Response(JSON.stringify({
            reportes_activos: 23,
            usuarios_activos: 12_000,
        }), { status: 200, headers: { "Content-Type": "application/json" } }));

        const result = await obtenerEstadisticas();

        expect(result).toEqual({ reportes_activos: 23, usuarios_activos: 12_000 });
        expect(fetchMock).toHaveBeenCalledOnce();
        const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
        expect(url).toBe(`${apiUrl}/estadisticas`);
        expect(new Headers(init.headers).get("Authorization")).toBeNull();
        expect(init.credentials).toBe("include");
        expect(init.body).toBeUndefined();
    });
});

describe("formatearUsuariosActivos", () => {
    it("muestra el total mientras no pase de 10 000", () => {
        expect(formatearUsuariosActivos(0)).toBe("0");
        expect(formatearUsuariosActivos(10_000)).toBe("10000");
    });

    it("muestra +10000 cuando hay más de 10 000", () => {
        expect(formatearUsuariosActivos(10_001)).toBe("+10000");
    });

    it("muestra un guión mientras no se conocen los datos", () => {
        expect(formatearUsuariosActivos(undefined)).toBe("—");
    });
});
