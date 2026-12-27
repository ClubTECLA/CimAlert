import type { PasoSeguimiento } from '@/types/seguimiento';
import type { EstadoVisible } from '@/features/reportes/estadoVisible';

/**
 * Seguimiento derivado del estado actual: un paso por estado. El backend no guarda un historial de pasos.
 * Tampoco dice cuándo se asignó (`actualizado` cambia también al pasarlo a histórico), así que ese paso va sin hora.
 * `conDependencia` dice si un reporte ya resuelto pasó por una dependencia: si no, ese paso no se muestra.
 * `hora` convierte una fecha ISO en texto ("hace 2 h"); se recibe para mantener esto puro.
 */
export function pasosDeSeguimiento(
  estado: EstadoVisible,
  conDependencia: boolean,
  creado: string,
  actualizado: string,
  hora: (iso: string) => string,
): PasoSeguimiento[] {
  const recibido: PasoSeguimiento = {
    id: 'recibido',
    titulo: 'Recibido',
    subtitulo: 'Tu reporte quedó registrado',
    hora: hora(creado),
    estado: estado === 'recibido' ? 'activo' : 'completado',
  };

  if (estado === 'resuelto') {
    return [
      recibido,
      ...(conDependencia
        ? [{ id: 'asignado', titulo: 'Asignado', subtitulo: 'Lo atendió una dependencia', hora: '–', estado: 'completado' as const }]
        : []),
      { id: 'resuelto', titulo: 'Resuelto', subtitulo: 'El incidente ya no está activo', hora: hora(actualizado), estado: 'completado' },
    ];
  }

  return [
    recibido,
    estado === 'asignado'
      ? { id: 'asignado', titulo: 'Asignado', subtitulo: 'Una dependencia lo está atendiendo', hora: '–', estado: 'activo' }
      : { id: 'asignado', titulo: 'Asignado', subtitulo: 'Falta asignarlo a una dependencia', hora: '–', estado: 'pendiente' },
    { id: 'resuelto', titulo: 'Resuelto', subtitulo: 'Te avisaremos cuando termine', hora: '–', estado: 'pendiente' },
  ];
}
