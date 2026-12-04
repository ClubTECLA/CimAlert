import { apiRequest } from "@/lib/http";
import type { ApiEstadisticasPublicas } from "@/types/api-types";

/** Contadores de la pantalla de acceso: no piden sesión ni token. */
export function obtenerEstadisticas(): Promise<ApiEstadisticasPublicas> {
    return apiRequest<ApiEstadisticasPublicas>("/estadisticas", { auth: false });
}

/** El panel no muestra el total exacto cuando pasa de 10 000 usuarios. */
export function formatearUsuariosActivos(total: number | undefined): string {
    if (total === undefined) return "—";
    return total > 10_000 ? "+10000" : String(total);
}
