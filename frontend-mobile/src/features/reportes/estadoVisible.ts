// La app y la web solo muestran tres estados. El backend guarda más (Pendiente, Probable, Verificado, Resuelto y
// Descartado): aquí se traducen. Mismas reglas que la web (features/reportes/estadoVisible.ts): si cambias una,
// cambia la otra.

export type EstadoVisible = 'recibido' | 'asignado' | 'resuelto';

export interface ReporteConEstado {
  estado_actual: string;
  dependencia_id?: string | null;
}

/** Un reporte descartado no se muestra: no tiene estado visible. */
export const estaDescartado = (r: ReporteConEstado) => r.estado_actual === 'Descartado';

/** El estado que se muestra: asignado es un reporte abierto con dependencia. null si está descartado.
 * Un estado que la app no conozca cuenta como abierto. */
export function estadoVisible(r: ReporteConEstado): EstadoVisible | null {
  if (estaDescartado(r)) return null;
  if (r.estado_actual === 'Resuelto') return 'resuelto';
  return r.dependencia_id ? 'asignado' : 'recibido';
}
