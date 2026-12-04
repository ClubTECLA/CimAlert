import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { apiRequest, apiResponse, apiUrl, onSessionExpired, sessionToken } from "./http";

const jsonResponse = (status: number, body: unknown) =>
    new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

const authResponse = (token: string) =>
    jsonResponse(200, { access_token: token, token_type: "Bearer", expires_in: 86_400 });

let fetchMock: ReturnType<typeof vi.fn>;

beforeEach(() => {
    sessionToken.clear();
    fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
});

afterEach(() => {
    vi.unstubAllGlobals();
});

describe("apiRequest", () => {
    it("pone la URL base, el token en memoria, la cookie, la query y el cuerpo JSON", async () => {
        sessionToken.set("t1");
        fetchMock.mockResolvedValue(jsonResponse(201, { id: "r1" }));

        const result = await apiRequest("/reportes", {
            method: "POST",
            json: { incidente_id: 1 },
            query: { min_lat: 32.5, omitido: undefined, estado: ["Pendiente", "Verificado"] },
        });

        expect(result).toEqual({ id: "r1" });
        const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
        expect(url).toBe(`${apiUrl}/reportes?min_lat=32.5&estado=Pendiente&estado=Verificado`);
        const headers = new Headers(init.headers);
        expect(headers.get("Authorization")).toBe("Bearer t1");
        expect(headers.get("Content-Type")).toBe("application/json");
        expect(init.body).toBe('{"incidente_id":1}');
        expect(init.credentials).toBe("include");
    });

    it("sin sesión no hace la petición", async () => {
        await expect(apiRequest("/reportes")).rejects.toThrow("Se requiere iniciar sesión.");
        expect(fetchMock).not.toHaveBeenCalled();
    });

    it("renueva el token con la cookie y reintenta una sola vez tras un 401", async () => {
        sessionToken.set("t1");
        let reportCalls = 0;
        fetchMock.mockImplementation(async (url: string) => {
            if (url.endsWith("/auth/refresh")) return authResponse("t2");
            reportCalls += 1;
            return reportCalls === 1
                ? jsonResponse(401, { message: "Token inválido" })
                : jsonResponse(200, { id: "r1" });
        });
        const listener = vi.fn();
        const unsubscribe = onSessionExpired(listener);

        const result = await apiRequest("/reportes");

        unsubscribe();
        expect(result).toEqual({ id: "r1" });
        expect(reportCalls).toBe(2);
        expect(fetchMock.mock.calls.filter(([url]) => String(url).endsWith("/auth/refresh"))).toHaveLength(1);
        const retry = fetchMock.mock.calls.find(([url, init]) =>
            String(url).endsWith("/reportes")
            && new Headers((init as RequestInit).headers).get("Authorization") === "Bearer t2",
        );
        expect(retry).toBeDefined();
        expect(sessionToken.get()).toBe("t2");
        expect(listener).not.toHaveBeenCalled();
    });

    it("muchas peticiones con el mismo token comparten una sola renovación", async () => {
        sessionToken.set("t1");
        fetchMock.mockImplementation(async (url: string) =>
            url.endsWith("/auth/refresh")
                ? authResponse("t2")
                : jsonResponse(401, { message: "Token inválido" }),
        );
        const listener = vi.fn();
        const unsubscribe = onSessionExpired(listener);

        const results = await Promise.allSettled([apiRequest("/reportes"), apiRequest("/incidentes")]);

        unsubscribe();
        expect(fetchMock.mock.calls.filter(([url]) => String(url).endsWith("/auth/refresh"))).toHaveLength(1);
        expect(listener).toHaveBeenCalledTimes(1);
        expect(sessionToken.get()).toBeNull();
        for (const result of results) {
            expect(result).toMatchObject({ status: "rejected", reason: { message: "Token inválido", status: 401 } });
        }
    });

    it("un 401 del refresh cierra la sesión y avisa una sola vez", async () => {
        sessionToken.set("t1");
        fetchMock.mockImplementation(async (url: string) =>
            url.endsWith("/auth/refresh")
                ? jsonResponse(401, { message: "sesión inválida o expirada" })
                : jsonResponse(401, { message: "Token inválido" }),
        );
        const listener = vi.fn();
        const unsubscribe = onSessionExpired(listener);

        await expect(apiRequest("/reportes")).rejects.toMatchObject({ message: "Token inválido", status: 401 });

        unsubscribe();
        expect(listener).toHaveBeenCalledTimes(1);
        expect(sessionToken.get()).toBeNull();
        expect(fetchMock.mock.calls.filter(([url]) => String(url).endsWith("/auth/refresh"))).toHaveLength(1);
    });

    it("un 429 del refresh no cierra la sesión", async () => {
        sessionToken.set("t1");
        fetchMock.mockImplementation(async (url: string) =>
            url.endsWith("/auth/refresh")
                ? jsonResponse(429, { message: "demasiadas solicitudes" })
                : jsonResponse(401, { message: "Token inválido" }),
        );
        const listener = vi.fn();
        const unsubscribe = onSessionExpired(listener);

        await expect(apiRequest("/reportes")).rejects.toMatchObject({ status: 401 });

        unsubscribe();
        expect(listener).not.toHaveBeenCalled();
        expect(sessionToken.get()).toBe("t1");
    });

    it("un refresh que termina tarde no sobrescribe una sesión nueva", async () => {
        sessionToken.set("t1");
        let resolveRefresh: (response: Response) => void = () => {};
        const refreshPromise = new Promise<Response>((resolve) => { resolveRefresh = resolve });
        fetchMock.mockImplementation(async (url: string) =>
            url.endsWith("/auth/refresh") ? refreshPromise : jsonResponse(401, { message: "Token inválido" }),
        );

        const pending = apiRequest("/reportes");
        await vi.waitFor(() => {
            expect(fetchMock.mock.calls.some(([url]) => String(url).endsWith("/auth/refresh"))).toBe(true);
        });
        sessionToken.set("tB");
        resolveRefresh(authResponse("t2"));

        await expect(pending).rejects.toMatchObject({ status: 401 });
        expect(sessionToken.get()).toBe("tB");
    });

    it("un refresh fallido de una sesión anterior no cierra la sesión nueva", async () => {
        sessionToken.set("t1");
        let resolveRefresh: (response: Response) => void = () => {};
        const refreshPromise = new Promise<Response>((resolve) => { resolveRefresh = resolve });
        fetchMock.mockImplementation(async (url: string) =>
            url.endsWith("/auth/refresh") ? refreshPromise : jsonResponse(401, { message: "Token inválido" }),
        );
        const listener = vi.fn();
        const unsubscribe = onSessionExpired(listener);

        const pending = apiRequest("/reportes");
        await vi.waitFor(() => {
            expect(fetchMock.mock.calls.some(([url]) => String(url).endsWith("/auth/refresh"))).toBe(true);
        });
        sessionToken.set("tB");
        resolveRefresh(jsonResponse(401, { message: "sesión inválida o expirada" }));

        await expect(pending).rejects.toMatchObject({ status: 401 });
        unsubscribe();
        expect(listener).not.toHaveBeenCalled();
        expect(sessionToken.get()).toBe("tB");
    });

    it("el 401 del login son credenciales incorrectas: no renueva ni envía el token", async () => {
        sessionToken.set("t-anterior");
        fetchMock.mockResolvedValue(jsonResponse(401, { message: "Credenciales inválidas" }));
        const listener = vi.fn();
        const unsubscribe = onSessionExpired(listener);

        await expect(apiRequest("/auth/login", { method: "POST", json: {}, auth: false }))
            .rejects.toMatchObject({ message: "Credenciales inválidas", status: 401 });

        unsubscribe();
        expect(listener).not.toHaveBeenCalled();
        expect(sessionToken.get()).toBe("t-anterior");
        expect(fetchMock).toHaveBeenCalledTimes(1);
        const [, init] = fetchMock.mock.calls[0] as [string, RequestInit];
        expect(new Headers(init.headers).has("Authorization")).toBe(false);
        expect(init.credentials).toBe("include");
    });

    it("traduce los fallos de red, el tiempo límite y las respuestas inválidas", async () => {
        sessionToken.set("t1");

        fetchMock.mockRejectedValueOnce(new TypeError("Failed fetch"));
        await expect(apiRequest("/reportes")).rejects.toThrow("No hay conexión con el servidor.");

        fetchMock.mockRejectedValueOnce(new DOMException("timeout", "TimeoutError"));
        await expect(apiRequest("/reportes")).rejects.toThrow("El servidor tardó demasiado en responder.");

        fetchMock.mockResolvedValueOnce(new Response("no es json", { status: 200 }));
        await expect(apiRequest("/reportes")).rejects.toThrow("El servidor envió una respuesta inválida.");
    });

    it("deja pasar la cancelación de quien llama y envía la cookie en el logout 204", async () => {
        sessionToken.set("t1");

        fetchMock.mockRejectedValueOnce(new DOMException("cancelada", "AbortError"));
        await expect(apiRequest("/reportes")).rejects.toMatchObject({ name: "AbortError" });

        fetchMock.mockResolvedValueOnce(new Response(null, { status: 204 }));
        await expect(apiRequest("/auth/logout", { method: "POST", auth: false })).resolves.toBeUndefined();
        const [, init] = fetchMock.mock.calls[1] as [string, RequestInit];
        expect(init.credentials).toBe("include");
    });
});

describe("errores con cuerpo y respuestas sin leer", () => {
    it("el error lleva el status y el cuerpo JSON completo", async () => {
        sessionToken.set("t1");
        const cuerpo = { message: "hay 2 errores", errores: [{ fila: 3, columna: "Latitud", mensaje: "x" }], total_errores: 2 };
        fetchMock.mockResolvedValue(jsonResponse(422, cuerpo));

        const error = await apiRequest("/riesgo/datasets", { method: "POST" }).catch((e: unknown) => e);

        expect(error).toBeInstanceOf(Error);
        expect(error).toMatchObject({ message: "hay 2 errores", status: 422, data: cuerpo });
    });

    it("apiResponse devuelve la respuesta sin leer el cuerpo, con el mismo token y errores", async () => {
        sessionToken.set("t1");
        fetchMock.mockResolvedValueOnce(new Response("a,b\n", {
            status: 200,
            headers: { "Content-Disposition": 'attachment; filename="x.csv"' },
        }));

        const response = await apiResponse("/riesgo/exportar", { query: { formato: "csv" } });

        expect(await response.text()).toBe("a,b\n");
        expect(response.headers.get("Content-Disposition")).toBe('attachment; filename="x.csv"');
        const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
        expect(url).toBe(`${apiUrl}/riesgo/exportar?formato=csv`);
        expect(new Headers(init.headers).get("Authorization")).toBe("Bearer t1");

        fetchMock.mockResolvedValueOnce(jsonResponse(400, { message: "formato inválido" }));
        await expect(apiResponse("/riesgo/exportar")).rejects.toMatchObject({ status: 400, message: "formato inválido" });
    });
});
