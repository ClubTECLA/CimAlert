import { describe, expect, it } from "vitest";
import { pedirEnLaMismaSesion } from "./descarga";
import { sessionToken } from "./http";

describe("pedirEnLaMismaSesion", () => {
    it("devuelve el archivo si la sesión no cambió, aunque rote el token", async () => {
        sessionToken.set("a");
        await expect(pedirEnLaMismaSesion(async () => { sessionToken.renew("b"); return "archivo" })).resolves.toBe("archivo");
    });

    it("es null si mientras tanto se cerró la sesión o entró otra cuenta", async () => {
        sessionToken.set("a");
        await expect(pedirEnLaMismaSesion(async () => { sessionToken.clear(); return "archivo" })).resolves.toBeNull();
        sessionToken.set("a");
        await expect(pedirEnLaMismaSesion(async () => { sessionToken.set("otra"); return "archivo" })).resolves.toBeNull();
    });
});
