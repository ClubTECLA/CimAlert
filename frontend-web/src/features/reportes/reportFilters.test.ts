import type { Polygon } from "geojson";
import { describe, expect, it } from "vitest";
import { activeFilterLabels, ALL_STATUSES, DEFAULT_FILTERS, categoryIdsOf, exportQuery, reportesExportables, filterReportes, OFFICIAL_STATUSES, OPEN_STATUSES, tabOf, tabStatuses, toggledOfficial, toggledStatus } from "./reportFilters";
import type { ApiEstadoReporte, ApiReporteResumen } from "@/types/api-types";

const reporte = (id: string, estado_actual: ApiEstadoReporte, es_oficial = false, latitude = 32.55, longitude = -117.05) =>
    ({ id, estado_actual, es_oficial, latitude, longitude }) as ApiReporteResumen;

const reportes = [
    reporte("pendiente", "Pendiente"),
    reporte("verificado", "Verificado", true),
    reporte("probable", "Probable"),
    reporte("resuelto", "Resuelto"),
    reporte("descartado", "Descartado"),
];
const ids = (list: ApiReporteResumen[]) => list.map((item) => item.id);

describe("filterReportes", () => {
    it("de entrada muestra los abiertos de todas las categorías", () => {
        expect(ids(filterReportes(reportes, DEFAULT_FILTERS))).toEqual(["pendiente", "verificado", "probable"]);
    });

    it("con estados elegidos se ven solo esos, también los cerrados", () => {
        expect(ids(filterReportes(reportes, { ...DEFAULT_FILTERS, statuses: ["Resuelto", "Probable"] }))).toEqual(["probable", "resuelto"]);
    });

    it("sin ningún estado marcado no se ve nada", () => {
        expect(filterReportes(reportes, { ...DEFAULT_FILTERS, statuses: [] })).toEqual([]);
    });

    it("solo oficiales se combina con los estados marcados", () => {
        const conOficialCerrado = [...reportes, reporte("oficial-resuelto", "Resuelto", true)];
        const oficiales = (statuses: ApiEstadoReporte[]) => ids(filterReportes(conOficialCerrado, { ...DEFAULT_FILTERS, statuses, onlyOfficial: true }));
        expect(oficiales(OPEN_STATUSES)).toEqual(["verificado"]);
        expect(oficiales(ALL_STATUSES)).toEqual(["verificado", "oficial-resuelto"]);
        expect(oficiales(["Pendiente"])).toEqual([]);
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
        expect(activeFilterLabels({ ...DEFAULT_FILTERS, statuses: ["Pendiente"], hiddenCategories: [3] }))
            .toEqual(["Pendiente", "1 categoría oculta"]);
    });

    it("con algún cerrado y solo algunos estados los nombra, en vez de decir que son todos", () => {
        expect(activeFilterLabels({ ...DEFAULT_FILTERS, statuses: ["Pendiente", "Resuelto"] })).toEqual(["Pendiente", "Resuelto"]);
    });

    it("avisa si no hay ningún estado marcado, y no si están los de entrada en otro orden", () => {
        expect(activeFilterLabels({ ...DEFAULT_FILTERS, statuses: [] })).toEqual(["Ningún estado"]);
        expect(activeFilterLabels({ ...DEFAULT_FILTERS, statuses: ["Verificado", "Pendiente", "Probable"] })).toEqual([]);
    });
});

describe("toggledOfficial", () => {
    it("en Activos deja solo Verificado, y al quitarlo vuelven los abiertos", () => {
        const marcado = toggledOfficial(DEFAULT_FILTERS);
        expect(marcado).toEqual({ statuses: ["Verificado"], onlyOfficial: true });
        expect(toggledOfficial({ ...DEFAULT_FILTERS, ...marcado })).toEqual({ statuses: OPEN_STATUSES, onlyOfficial: false });
    });

    it("en Todos marca Verificado, Resuelto y Descartado, y al quitarlo vuelven todos, sin cambiar de pestaña", () => {
        const marcado = toggledOfficial({ ...DEFAULT_FILTERS, statuses: ALL_STATUSES });
        expect(marcado).toEqual({ statuses: ["Verificado", "Resuelto", "Descartado"], onlyOfficial: true });
        expect(tabOf(marcado.statuses)).toBe("todos");
        expect(toggledOfficial({ ...DEFAULT_FILTERS, ...marcado })).toEqual({ statuses: ALL_STATUSES, onlyOfficial: false });
    });
});

describe("toggledStatus", () => {
    const oficiales = (statuses: ApiEstadoReporte[]) => ({ ...DEFAULT_FILTERS, statuses, onlyOfficial: true });

    it("en Activos, marcar Pendiente o Probable quita Solo oficiales", () => {
        expect(toggledStatus(oficiales(["Verificado"]), "Pendiente")).toEqual({ statuses: ["Verificado", "Pendiente"], onlyOfficial: false });
        expect(toggledStatus(oficiales(["Verificado"]), "Probable")).toEqual({ statuses: ["Verificado", "Probable"], onlyOfficial: false });
    });

    it("en Activos, Verificado o desmarcar un estado no quitan Solo oficiales", () => {
        expect(toggledStatus(oficiales(["Verificado"]), "Verificado")).toEqual({ statuses: [], onlyOfficial: true });
        expect(toggledStatus(oficiales([]), "Verificado")).toEqual({ statuses: ["Verificado"], onlyOfficial: true });
        expect(toggledStatus(oficiales(["Verificado", "Pendiente"]), "Pendiente")).toEqual({ statuses: ["Verificado"], onlyOfficial: true });
    });

    it("en Todos no quita Solo oficiales", () => {
        expect(toggledStatus(oficiales(OFFICIAL_STATUSES), "Pendiente").onlyOfficial).toBe(true);
    });

    it("sin Solo oficiales no lo activa", () => {
        expect(toggledStatus(DEFAULT_FILTERS, "Pendiente")).toEqual({ statuses: ["Probable", "Verificado"], onlyOfficial: false });
    });
});

describe("tabStatuses", () => {
    it("sin Solo oficiales cada pestaña marca todos sus estados", () => {
        expect(tabStatuses("activos", false)).toEqual(OPEN_STATUSES);
        expect(tabStatuses("todos", false)).toEqual(ALL_STATUSES);
    });

    it("con Solo oficiales marca Verificado en Activos, y los de los oficiales en Todos", () => {
        expect(tabStatuses("activos", true)).toEqual(["Verificado"]);
        expect(tabStatuses("todos", true)).toEqual(OFFICIAL_STATUSES);
    });
});

describe("tabOf", () => {
    it("los estados abiertos, todos, algunos o ninguno, son la pestaña Activos", () => {
        expect(tabOf(OPEN_STATUSES)).toBe("activos");
        expect(tabOf(["Pendiente", "Verificado"])).toBe("activos");
        expect(tabOf([])).toBe("activos");
    });

    it("con algún estado cerrado es la pestaña Todos, para que tenga su chip", () => {
        expect(tabOf(ALL_STATUSES)).toBe("todos");
        expect(tabOf(["Resuelto"])).toBe("todos");
        expect(tabOf(["Descartado"])).toBe("todos");
        expect(tabOf(["Resuelto", "Pendiente"])).toBe("todos");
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

    it("de entrada pide los abiertos de todas las categorías", () => {
        expect(exportQuery(DEFAULT_FILTERS, [1, 2, 3], now)).toEqual({ estado: OPEN_STATUSES });
    });

    it("traduce categorías ocultas, solo oficiales y periodo", () => {
        const filters = { ...DEFAULT_FILTERS, hiddenCategories: [2], statuses: OFFICIAL_STATUSES, onlyOfficial: true };
        expect(exportQuery({ ...filters, period: "24h" }, [1, 2, 3], now)).toEqual({
            estado: OFFICIAL_STATUSES, incidente_id: [1, 3], solo_oficiales: true, desde: "2026-12-19T12:00:00.000Z",
        });
        expect(exportQuery({ ...filters, period: "7d" }, [1, 2, 3], now)?.desde).toBe("2026-12-13T12:00:00.000Z");
    });

    it("si el filtro no deja ver nada es null, y no una lista vacía que exportaría todo", () => {
        expect(exportQuery({ ...DEFAULT_FILTERS, statuses: [] }, [1, 2], now)).toBeNull();
        expect(exportQuery({ ...DEFAULT_FILTERS, hiddenCategories: [1, 2] }, [1, 2], now)).toBeNull();
        expect(exportQuery({ ...DEFAULT_FILTERS, hiddenCategories: [1] }, [], now)).toBeNull();
    });
});

describe("categoryIdsOf", () => {
    it("suma las categorías de los reportes a las del catálogo, sin repetir", () => {
        expect(categoryIdsOf([1, 2].values(), [{ incidente_id: 2 }, { incidente_id: 9 }, { incidente_id: 9 }])).toEqual([1, 2, 9]);
    });

    it("una categoría nueva que aún no está en el catálogo no queda fuera de la exportación", () => {
        const ids = categoryIdsOf([1, 2], [{ incidente_id: 9 }]);
        expect(exportQuery({ ...DEFAULT_FILTERS, hiddenCategories: [1] }, ids)?.incidente_id).toEqual([2, 9]);
    });
});

describe("reportesExportables", () => {
    const area: Polygon = { type: "Polygon", coordinates: [[[-117.1, 32.4], [-117.0, 32.4], [-117.0, 32.5], [-117.1, 32.5], [-117.1, 32.4]]] };
    const fuera = reporte("fuera", "Pendiente", false, 33, -117.05);

    it("ignora el área dibujada: una lista vacía por el área no deja la exportación sin resultados", () => {
        const filtros = { ...DEFAULT_FILTERS, polygon: area };
        expect(filterReportes([fuera], filtros)).toHaveLength(0);
        expect(ids(reportesExportables([fuera], filtros))).toEqual(["fuera"]);
    });

    it("sí respeta estados, oficiales y categorías, que la API aplica igual", () => {
        expect(reportesExportables([fuera], { ...DEFAULT_FILTERS, statuses: ["Resuelto"] })).toHaveLength(0);
        expect(reportesExportables([fuera], { ...DEFAULT_FILTERS, onlyOfficial: true })).toHaveLength(0);
        expect(reportesExportables([fuera], { ...DEFAULT_FILTERS, hiddenCategories: [fuera.incidente_id] })).toHaveLength(0);
    });
});
