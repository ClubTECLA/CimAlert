import type { Polygon } from "geojson";
import { pointInPolygon } from "@/lib/geo";
import type { ApiExportarReportesQuery, ApiReporteResumen } from "@/types/api-types";
import { ESTADOS_ABIERTOS_API, estadoVisible, type EstadoVisible } from "@/features/reportes/estadoVisible";

// Un solo filtro de incidentes para el mapa y la lista del panel "Incidentes": lo que muestra la lista es lo que hay
// en el mapa. Se edita entero desde el panel "Capas y filtros", y las pestañas y chips de la lista son atajos sobre él.
// La regla: lo marcado es lo que se ve. Dentro de una sección vale cualquiera de lo marcado, y un reporte tiene que
// cumplir todas las secciones.

export type ReportTab = "activos" | "todos";
export type MapPeriod = "ahora" | "24h" | "7d";

export interface ReportFilters {
    /** Se guardan las ocultas y no las visibles: una categoría nueva aparece sin tocar el filtro. */
    hiddenCategories: number[]
    /** Los estados que se ven; sin ninguno no se ve nada. */
    statuses: EstadoVisible[]
    /** De los estados marcados, solo los avisos oficiales (publicados por autoridades). */
    onlyOfficial: boolean
    period: MapPeriod
    /** Área dibujada en el mapa; se guarda aquí para que lista, mapa y filtros activos compartan un solo criterio. */
    polygon?: Polygon | null
}

export const OPEN_STATUSES: EstadoVisible[] = ["Recibido", "Asignado"];
export const ALL_STATUSES: EstadoVisible[] = [...OPEN_STATUSES, "Resuelto"];

/** Lo que se ve al entrar: los abiertos de todas las categorías. */
export const DEFAULT_FILTERS: ReportFilters = { hiddenCategories: [], statuses: OPEN_STATUSES, onlyOfficial: false, period: "ahora" };

/** Si el estado visible del reporte es uno de esos; nunca, si está descartado. */
function conEstado(reporte: ApiReporteResumen, statuses: EstadoVisible[]) {
    const estado = estadoVisible(reporte);
    return estado !== null && statuses.includes(estado);
}

export const tabFilters: Record<ReportTab, (reporte: ApiReporteResumen) => boolean> = {
    activos: (reporte) => conEstado(reporte, OPEN_STATUSES),
    todos: () => true,
};

/** Estados de cada pestaña de la lista: los que tienen chip mientras está activa. */
export const TAB_STATUSES: Record<ReportTab, EstadoVisible[]> = { activos: OPEN_STATUSES, todos: ALL_STATUSES };

/** Pestaña que corresponde a unos estados: con alguno cerrado es Todos, la única que tiene chip para ellos. */
export function tabOf(statuses: EstadoVisible[]): ReportTab {
    return statuses.every((status) => OPEN_STATUSES.includes(status)) ? "activos" : "todos";
}

const PERIOD_LABELS: Record<Exclude<MapPeriod, "ahora">, string> = { "24h": "Últimas 24 horas", "7d": "Últimos 7 días" };

function statusLabels(statuses: EstadoVisible[]): string[] {
    if (!statuses.length) return ["Ningún estado"];
    if (tabOf(statuses) === "activos" && statuses.length === OPEN_STATUSES.length) return [];
    if (statuses.length === ALL_STATUSES.length) return ["Todos los estados"];
    return statuses;
}

/** Nombres de lo que difiere de DEFAULT_FILTERS ("Resuelto", "2 categorías ocultas", "Oficiales"); vacío si no hay filtro. */
export function activeFilterLabels({ hiddenCategories, statuses, onlyOfficial, period, polygon }: ReportFilters): string[] {
    const hidden = hiddenCategories.length;
    return [
        ...statusLabels(statuses),
        ...(hidden ? [`${hidden} ${hidden === 1 ? "categoría oculta" : "categorías ocultas"}`] : []),
        ...(onlyOfficial ? ["Oficiales"] : []),
        ...(period !== "ahora" ? [PERIOD_LABELS[period]] : []),
        ...(polygon ? ["Área seleccionada"] : []),
    ];
}

/** La lista con el elemento añadido si no estaba, o quitado si estaba. */
export const toggled = <T>(list: T[], item: T) => list.includes(item) ? list.filter((value) => value !== item) : [...list, item];

const PERIOD_MS: Record<Exclude<MapPeriod, "ahora">, number> = { "24h": 86_400_000, "7d": 604_800_000 };

/** Reportes que pasan el filtro. Con un periodo, los que no traen created_at quedan fuera. */
export function filterReportes(reportes: ApiReporteResumen[], { hiddenCategories, statuses, onlyOfficial, period, polygon }: ReportFilters, now = Date.now()) {
    return reportes.filter((reporte) =>
        !hiddenCategories.includes(reporte.incidente_id)
        && conEstado(reporte, statuses)
        && (!onlyOfficial || reporte.es_oficial)
        && (period === "ahora" || Date.parse(reporte.created_at ?? "") >= now - PERIOD_MS[period])
        && (!polygon || pointInPolygon([reporte.longitude, reporte.latitude], polygon))
    );
}

/** Con solo uno de los dos estados abiertos marcado, la exportación trae también los del otro. */
export const exportaAbiertosJuntos = ({ statuses }: ReportFilters) =>
    OPEN_STATUSES.filter((status) => statuses.includes(status)).length === 1;

/**
 * El filtro como parámetros de GET /reportes/exportar, para descargar lo mismo que se ve en la lista. Las categorías
 * ocultas se mandan como exclusión, así no se pierde ninguna que la web todavía no conozca. null sin estados: en la
 * API una lista vacía es "sin filtro" y exportaría todo. El área dibujada no tiene equivalente y no se aplica, y la API
 * no filtra por dependencia: Recibido y Asignado van juntos (ver exportaAbiertosJuntos).
 */
export function exportQuery(
    { hiddenCategories, statuses, onlyOfficial, period }: ReportFilters,
    now = Date.now(),
): Omit<ApiExportarReportesQuery, "formato"> | null {
    if (!statuses.length) return null;
    return {
        estado: [
            ...(OPEN_STATUSES.some((status) => statuses.includes(status)) ? ESTADOS_ABIERTOS_API : []),
            ...(statuses.includes("Resuelto") ? ["Resuelto" as const] : []),
        ],
        ...(hiddenCategories.length ? { excluir_incidente_id: hiddenCategories } : {}),
        ...(onlyOfficial ? { solo_oficiales: true } : {}),
        ...(period !== "ahora" ? { desde: new Date(now - PERIOD_MS[period]).toISOString() } : {}),
    };
}
