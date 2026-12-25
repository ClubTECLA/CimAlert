import type { Polygon } from "geojson";
import { describe, expect, it } from "vitest";
import { activeFilterLabels, ALL_STATUSES, DEFAULT_FILTERS, exportaAbiertosJuntos, exportQuery, filterReportes, OPEN_STATUSES, tabOf } from "./reportFilters";
import type { ApiEstadoReporte, ApiReporteResumen } from "@/types/api-types";
import { ESTADOS_ABIERTOS_API, type EstadoVisible } from "./estadoVisible";

const reporte = (id: string, estado_actual: ApiEstadoReporte, es_oficial = false, latitude = 32.55, longitude = -117.05) =>
    ({ id, estado_actual, es_oficial, latitude, longitude }) as ApiReporteResumen;

const reportes = [
    reporte("pendiente", "Pendiente"),
    reporte("verificado", "Verificado", true),
    reporte("probable", "Probable"),
    reporte("resuelto", "Resuelto"),
    reporte("descartado", "Descartado"),
    { ...reporte("asignado", "Pendiente"), dependencia_id: "cfe" },
];
const ids = (list: ApiReporteResumen[]) => list.map((item) => item.id);

describe("filterReportes", () => {
    it("de entrada muestra los abiertos de todas las categorías", () => {
        expect(ids(filterReportes(reportes, DEFAULT_FILTERS))).toEqual(["pendiente", "verificado", "probable", "asignado"]);
    });

    it("un descartado no se ve ni con todos los estados marcados", () => {
        expect(ids(filterReportes(reportes, { ...DEFAULT_FILTERS, statuses: ALL_STATUSES }))).not.toContain("descartado");
    });

    it("con estados elegidos se ven solo esos, también los cerrados", () => {
        expect(ids(filterReportes(reportes, { ...DEFAULT_FILTERS, statuses: ["Resuelto", "Asignado"] }))).toEqual(["resuelto", "asignado"]);
    });

    it("sin ningún estado marcado no se ve nada", () => {
        expect(filterReportes(reportes, { ...DEFAULT_FILTERS, statuses: [] })).toEqual([]);
    });

    it("solo oficiales se combina con los estados marcados", () => {
        const conOficialCerrado = [...reportes, reporte("oficial-resuelto", "Resuelto", true)];
        const oficiales = (statuses: EstadoVisible[]) => ids(filterReportes(conOficialCerrado, { ...DEFAULT_FILTERS, statuses, onlyOfficial: true }));
        expect(oficiales(OPEN_STATUSES)).toEqual(["verificado"]);
        expect(oficiales(ALL_STATUSES)).toEqual(["verificado", "oficial-resuelto"]);
        expect(oficiales(["Asignado"])).toEqual([]);
    });

    it("oculta las categorías apagadas", () => {
        const conCategoria = [{ ...reportes[0], incidente_id: 1 }, { ...reportes[2], incidente_id: 2 }];
        expect(ids(filterReportes(conCategoria, { ...DEFAULT_FILTERS, hiddenCategories: [1] }))).toEqual(["probable"]);
    });

    it("el periodo deja fuera lo anterior y lo que no trae fecha", () => {
        const now = Date.parse("2026-11-01T12:00:00Z");
        const fechados = [
            { ...reportes[0], created_at: "2026-11-01T08:00:00Z" },
            { ...reportes[2], created_at: "2026-10-29T08:00:00Z" },
            reportes[1],
        ];
        expect(ids(filterReportes(fechados, { ...DEFAULT_FILTERS, period: "24h" }, now))).toEqual(["pendiente"]);
        expect(ids(filterReportes(fechados, { ...DEFAULT_FILTERS, period: "7d" }, now))).toEqual(["pendiente", "probable"]);
    });
});

describe("activeFilterLabels", () => {
    it("con los filtros de entrada no hay nada que avisar", () => {
        expect(activeFilterLabels(DEFAULT_FILTERS)).toEqual([]);
    });

    it("nombra los estados, las categorías ocultas, Oficiales y el periodo, en ese orden", () => {
        expect(activeFilterLabels({ hiddenCategories: [1, 2], statuses: ["Resuelto"], onlyOfficial: true, period: "24h" }))
            .toEqual(["Resuelto", "2 categorías ocultas", "Oficiales", "Últimas 24 horas"]);
        expect(activeFilterLabels({ ...DEFAULT_FILTERS, statuses: ALL_STATUSES })).toEqual(["Todos los estados"]);
        expect(activeFilterLabels({ ...DEFAULT_FILTERS, statuses: ["Recibido"], hiddenCategories: [3] }))
            .toEqual(["Recibido", "1 categoría oculta"]);
    });

    it("con algún cerrado y solo algunos estados los nombra, en vez de decir que son todos", () => {
        expect(activeFilterLabels({ ...DEFAULT_FILTERS, statuses: ["Recibido", "Resuelto"] })).toEqual(["Recibido", "Resuelto"]);
    });

    it("avisa si no hay ningún estado marcado, y no si están los de entrada en otro orden", () => {
        expect(activeFilterLabels({ ...DEFAULT_FILTERS, statuses: [] })).toEqual(["Ningún estado"]);
        expect(activeFilterLabels({ ...DEFAULT_FILTERS, statuses: ["Asignado", "Recibido"] })).toEqual([]);
    });
});

describe("tabOf", () => {
    it("los estados abiertos, todos, algunos o ninguno, son la pestaña Activos", () => {
        expect(tabOf(OPEN_STATUSES)).toBe("activos");
        expect(tabOf(["Asignado"])).toBe("activos");
        expect(tabOf([])).toBe("activos");
    });

    it("con algún estado cerrado es la pestaña Todos, para que tenga su chip", () => {
        expect(tabOf(ALL_STATUSES)).toBe("todos");
        expect(tabOf(["Resuelto"])).toBe("todos");
        expect(tabOf(["Resuelto", "Recibido"])).toBe("todos");
    });
});

describe("filtro por área", () => {
    const area: Polygon = {
        type: "Polygon",
        coordinates: [[[-117.1, 32.5], [-117.0, 32.5], [-117.0, 32.6], [-117.1, 32.6], [-117.1, 32.5]]],
    };
    const dentro = reporte("dentro", "Pendiente", false, 32.55, -117.05);
    const fuera = reporte("fuera", "Pendiente", false, 33, -117.05);

    it("solo pasan los reportes cuyas coordenadas caen en el polígono", () => {
        expect(ids(filterReportes([dentro, fuera], { ...DEFAULT_FILTERS, polygon: area }))).toEqual(["dentro"]);
    });

    it("sin polígono pasan todos y el área se anuncia como filtro activo", () => {
        expect(ids(filterReportes([dentro, fuera], DEFAULT_FILTERS))).toEqual(["dentro", "fuera"]);
        expect(activeFilterLabels({ ...DEFAULT_FILTERS, polygon: area })).toContain("Área seleccionada");
        expect(activeFilterLabels(DEFAULT_FILTERS)).not.toContain("Área seleccionada");
    });
});

describe("exportQuery", () => {
    const now = Date.parse("2026-12-20T12:00:00Z");

    it("de entrada pide los abiertos, sin excluir categorías", () => {
        expect(exportQuery(DEFAULT_FILTERS, now)).toEqual({ estado: ESTADOS_ABIERTOS_API });
    });

    it("la API no distingue Recibido de Asignado: con uno solo se piden los dos y se avisa", () => {
        const asignados = { ...DEFAULT_FILTERS, statuses: ["Asignado" as const] };
        expect(exportQuery(asignados, now)).toEqual({ estado: ESTADOS_ABIERTOS_API });
        expect(exportaAbiertosJuntos(asignados)).toBe(true);
        expect(exportaAbiertosJuntos(DEFAULT_FILTERS)).toBe(false);
        expect(exportaAbiertosJuntos({ ...DEFAULT_FILTERS, statuses: ["Resuelto"] })).toBe(false);
    });

    it("manda las categorías ocultas como exclusión, además de solo oficiales y periodo", () => {
        const filters = { ...DEFAULT_FILTERS, hiddenCategories: [2], statuses: ALL_STATUSES, onlyOfficial: true };
        expect(exportQuery({ ...filters, period: "24h" }, now)).toEqual({
            estado: [...ESTADOS_ABIERTOS_API, "Resuelto"], excluir_incidente_id: [2], solo_oficiales: true, desde: "2026-12-19T12:00:00.000Z",
        });
        expect(exportQuery({ ...filters, period: "7d" }, now)?.desde).toBe("2026-12-13T12:00:00.000Z");
    });

    it("sin estados es null, y no una lista vacía que exportaría todo", () => {
        expect(exportQuery({ ...DEFAULT_FILTERS, statuses: [] }, now)).toBeNull();
    });
});
