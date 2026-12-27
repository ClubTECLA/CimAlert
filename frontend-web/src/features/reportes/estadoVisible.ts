import type { ApiEstadoReporte, ApiReporteResumen } from "@/types/api-types";

// La web y la app solo muestran tres estados. El backend guarda más (Pendiente, Probable, Verificado, Resuelto y
// Descartado): aquí se traducen. Mismas reglas que la app móvil (features/reportes/estadoVisible.ts): si cambias una,
// cambia la otra.

export type EstadoVisible = "Recibido" | "Asignado" | "Resuelto";

/** Los estados del backend de un reporte que sigue abierto: se ven como Recibido o Asignado. */
export const ESTADOS_ABIERTOS_API: ApiEstadoReporte[] = ["Pendiente", "Probable", "Verificado"];

type ReporteConEstado = Pick<ApiReporteResumen, "estado_actual" | "dependencia_id">;

/** Un reporte descartado no se muestra: no tiene estado visible. */
export const estaDescartado = ({ estado_actual }: Pick<ReporteConEstado, "estado_actual">) => estado_actual === "Descartado";

/** Resuelto o descartado: su estado ya no se puede cambiar. */
export const estaCerrado = (reporte: Pick<ReporteConEstado, "estado_actual">) =>
    reporte.estado_actual === "Resuelto" || estaDescartado(reporte);

/** El estado que se muestra: Asignado es un reporte abierto con dependencia. null si está descartado. */
export function estadoVisible(reporte: ReporteConEstado): EstadoVisible | null {
    if (estaDescartado(reporte)) return null;
    if (reporte.estado_actual === "Resuelto") return "Resuelto";
    return reporte.dependencia_id ? "Asignado" : "Recibido";
}
