import type { EstadoDatos } from '@/lib/estados';

//Texto de la dependencia responsable de un reporte, siempre hay uno aunque no tenga o no se haya podido cargar
export function textoDependencia(
  dependenciaId: string | null | undefined,
  nombre: string | undefined,
  estado: EstadoDatos,
): string {
  if (!dependenciaId) return 'Sin dependencia asignada';
  if (nombre) return `Responsable: ${nombre}`;
  if (estado === 'cargando') return 'Cargando dependencia…';
  if (estado === 'sin-conexion') return 'Sin conexión: la dependencia se cargará al reconectar';
  return 'No se pudo cargar la dependencia';
}
