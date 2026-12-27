import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { apiUrl, sessionToken } from "@/lib/http";
import { asignarDependenciaReporte } from "./reportes.services";

const fetchMock = vi.fn();
const responder = (status: number, body: unknown) => fetchMock.mockResolvedValue(
    new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } }),
);
const visto = { dependencia_id: "dep-1", updated_at: "2026-12-20T15:30:00.123456Z" };

beforeEach(() => {
    sessionToken.set("token");
    vi.stubGlobal("fetch", fetchMock);
    fetchMock.mockReset();
});

afterEach(() => {
    sessionToken.clear();
    vi.unstubAllGlobals();
});

describe("asignarDependenciaReporte", () => {
    it("manda la dependencia y la versión del reporte que se veía", async () => {
        responder(200, {});

        await asignarDependenciaReporte("r-1", null, visto);

        const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
        expect(url).toBe(`${apiUrl}/reportes/r-1/dependencia`);
        expect(init.method).toBe("PATCH");
        // La versión va tal cual llegó: pasarla por Date le quitaría los microsegundos y nunca coincidiría.
        expect(JSON.parse(init.body as string)).toEqual({
            dependencia_id: null,
            dependencia_id_esperada: "dep-1",
            updated_at_esperado: "2026-12-20T15:30:00.123456Z",
        });
    });

    it("si otra persona lo cambió mientras tanto, falla con 409", async () => {
        responder(409, { error: "el reporte fue modificado por otra operacion" });

        await expect(asignarDependenciaReporte("r-1", "dep-2", visto)).rejects.toMatchObject({ status: 409 });
    });
});
