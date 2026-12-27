import { describe, expect, it, vi } from "vitest";
import { falloFoto, publicarReporte, subirFoto, type NuevoReporte } from "./publicarReporte";
import type { ApiCrearReporteResponse } from "@/types/api-types";
import { apiRequest } from "@/lib/http";

vi.mock("@/lib/http", () => ({ apiRequest: vi.fn() }));

const nuevo: NuevoReporte = {
    categoriaId: 3,
    latitude: 32.5,
    longitude: -117.0,
    direccion: "  Calle Cañón Zacatecas · México  ",
    descripcion: "  Calle inundada  ",
    tagIds: [],
};
const creado = { id: "r1" } as ApiCrearReporteResponse;
const foto = new Blob(["jpeg"], { type: "image/jpeg" });
// Como los errores de lib/http: el mensaje del backend y el código HTTP.
const httpError = (status: number) => Object.assign(new Error("fallo"), { status });

// API falsa: cada llamada se puede hacer fallar por separado; `multimedia` puede ser un código HTTP.
function fakeApi({ crear = true, comentario = true, estado = true, tags = true, multimedia = true as boolean | number } = {}) {
    const step = (works: boolean | number) => vi.fn(async () => {
        if (works === false) throw new Error("fallo");
        if (typeof works === "number") throw httpError(works);
        return {} as never;
    });
    return {
        crearReporte: vi.fn(async () => {
            if (!crear) throw new Error("No se pudo crear");
            return creado;
        }),
        crearComentario: step(comentario),
        cambiarEstadoReporte: step(estado),
        actualizarTagsReporte: step(tags),
        subirMultimedia: step(multimedia),
    };
}

describe("publicarReporte", () => {
    it("envía las etiquetas al reporte recién creado aunque no haya descripción ni foto", async () => {
        vi.mocked(apiRequest).mockResolvedValueOnce(creado);

        const result = await publicarReporte({ ...nuevo, descripcion: "", tagIds: [7, 9] });

        expect(apiRequest).toHaveBeenCalledWith("/reportes/r1/tags", {
            method: "PUT", json: { tag_ids: [7, 9] },
        });
        expect(result.pendientes).toEqual([]);
    });

    it("crea el reporte oficial con su dirección, guarda la descripción recortada, lo verifica, guarda sus etiquetas y sube la foto", async () => {
        const api = fakeApi();

        const result = await publicarReporte({ ...nuevo, tagIds: [7, 9], foto }, api);

        expect(result).toEqual({ reporte: creado, pendientes: [], falloFoto: null });
        expect(api.crearReporte).toHaveBeenCalledWith({
            incidente_id: 3, latitude: 32.5, longitude: -117.0, es_oficial: true, direccion: "Calle Cañón Zacatecas · México",
        });
        expect(api.crearComentario).toHaveBeenCalledWith("r1", "Calle inundada");
        expect(api.cambiarEstadoReporte).toHaveBeenCalledWith("r1", "Verificado");
        expect(api.actualizarTagsReporte).toHaveBeenCalledWith("r1", [7, 9]);
        expect(api.subirMultimedia).toHaveBeenCalledWith("r1", foto);
    });

    it("sin descripción, dirección, etiquetas ni foto no las envía", async () => {
        const api = fakeApi();

        await publicarReporte({ ...nuevo, descripcion: "   ", direccion: " " }, api);

        expect(api.crearReporte).toHaveBeenCalledWith(expect.objectContaining({ direccion: undefined }));
        expect(api.crearComentario).not.toHaveBeenCalled();
        expect(api.actualizarTagsReporte).not.toHaveBeenCalled();
        expect(api.subirMultimedia).not.toHaveBeenCalled();
        expect(api.cambiarEstadoReporte).toHaveBeenCalledOnce();
    });

    it("recorta la dirección al límite del backend", async () => {
        const api = fakeApi();

        await publicarReporte({ ...nuevo, direccion: "a".repeat(300) }, api);

        expect(api.crearReporte).toHaveBeenCalledWith(expect.objectContaining({ direccion: "a".repeat(255) }));
    });

    it("si falla un paso posterior, el reporte queda publicado y el paso se devuelve como pendiente", async () => {
        const api = fakeApi({ comentario: false, estado: false, tags: false, multimedia: 503 });

        const result = await publicarReporte({ ...nuevo, tagIds: [7], foto }, api);

        expect(result.reporte).toBe(creado);
        expect(result.pendientes).toEqual([
            "la descripción no se pudo guardar", "la confirmación oficial no se pudo guardar", "las etiquetas no se pudieron guardar",
        ]);
        expect(result.falloFoto).toEqual({ motivo: "el almacenamiento de fotos no está disponible", reintentable: true });
    });

    it("si falla crearlo, lanza el error y no sigue", async () => {
        const api = fakeApi({ crear: false });

        await expect(publicarReporte({ ...nuevo, foto }, api)).rejects.toThrow("No se pudo crear");

        expect(api.crearComentario).not.toHaveBeenCalled();
        expect(api.cambiarEstadoReporte).not.toHaveBeenCalled();
        expect(api.actualizarTagsReporte).not.toHaveBeenCalled();
        expect(api.subirMultimedia).not.toHaveBeenCalled();
    });
});

describe("subirFoto", () => {
    it("solo sube la foto del reporte indicado, sin crear otro", async () => {
        const api = fakeApi();

        expect(await subirFoto("r1", foto, api)).toBeNull();

        expect(api.subirMultimedia).toHaveBeenCalledWith("r1", foto);
        expect(api.crearReporte).not.toHaveBeenCalled();
    });

    it("un 409 cuenta como guardada: la foto ya estaba en el reporte", async () => {
        expect(await subirFoto("r1", foto, fakeApi({ multimedia: 409 }))).toBeNull();
    });

    it("devuelve el motivo traducido si falla", async () => {
        expect(await subirFoto("r1", foto, fakeApi({ multimedia: 413 }))).toEqual({
            motivo: "la foto es demasiado grande para el servidor", reintentable: false,
        });
    });

    it("con un video, el motivo habla del video (422: dura demasiado)", async () => {
        const video = new Blob(["mp4"], { type: "video/mp4" });
        expect(await subirFoto("r1", video, fakeApi({ multimedia: 422 }))).toEqual({
            motivo: "el video pesa o dura más de lo que admite el servidor", reintentable: false,
        });
        expect((await subirFoto("r1", video, fakeApi({ multimedia: 503 })))?.motivo).toBe("el almacenamiento de videos no está disponible");
    });
});

describe("falloFoto", () => {
    it.each([
        [503, true],
        [500, true],
        [400, false],
        [404, false],
        [413, false],
        [422, false],
    ])("con %i, reintentable = %s", (status, reintentable) => {
        expect(falloFoto(httpError(status)).reintentable).toBe(reintentable);
    });

    it("sin código (sin conexión o tiempo agotado) se puede reintentar", () => {
        expect(falloFoto(new Error("El servidor tardó demasiado en responder."))).toEqual({
            motivo: "la foto no se pudo subir", reintentable: true,
        });
    });
});
