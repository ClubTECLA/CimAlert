import type { Reporte } from '@/types/reporte';
import { estadoVisible } from '@/features/reportes/estadoVisible';
import type { ReporteMioApi } from './api';

/** null si está descartado: no se muestra. */
export function mapearMiReporte(r: ReporteMioApi): Reporte | null {
  const estado = estadoVisible(r);
  return estado && { id: r.id, titulo: r.titulo, estado, meta: r.direccion ?? 'Sin dirección' };
}

/** Los resueltos van a "Cerrados"; los descartados no aparecen. */
export function separarMisReportes(lista: ReporteMioApi[]): { activos: Reporte[]; cerrados: Reporte[] } {
  const reportes = lista.flatMap((r) => mapearMiReporte(r) ?? []);
  return {
    activos: reportes.filter((r) => r.estado !== 'resuelto'),
    cerrados: reportes.filter((r) => r.estado === 'resuelto'),
  };
}
