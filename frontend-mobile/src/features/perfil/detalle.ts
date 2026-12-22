import type { PasoSeguimiento } from '@/types/seguimiento';
import { estadoStyles } from '@/theme/perfilTokens';
import { mapearEstadoMio } from './misReportes';

/** Qué significa cada estado abierto para quien reportó. */
const SUBTITULOS: Partial<Record<string, string>> = {
  Probable: 'Falta que el equipo lo verifique',
  Verificado: 'El equipo confirmó el incidente',
};

/**
 * Seguimiento derivado del estado actual: el backend no guarda un historial de pasos.
 * `hora` convierte una fecha ISO en texto ("hace 2 h"); se recibe para mantener esto puro.
 */
export function pasosDeSeguimiento(
  estado: string,
  creado: string,
  actualizado: string,
  hora: (iso: string) => string,
): PasoSeguimiento[] {
  const enviado: PasoSeguimiento = {
    id: 'enviado',
    titulo: 'Reporte enviado',
    subtitulo: 'Quedó registrado',
    hora: hora(creado),
    estado: 'completado',
  };

  if (estado === 'Descartado') {
    return [
      enviado,
      { id: 'descartado', titulo: 'Reporte descartado', subtitulo: 'El equipo lo descartó', hora: hora(actualizado), estado: 'completado' },
    ];
  }

  if (estado === 'Resuelto') {
    return [
      enviado,
      { id: 'revision', titulo: 'Revisado por el equipo', subtitulo: 'Ya fue atendido', hora: '–', estado: 'completado' },
      { id: 'resuelto', titulo: 'Resuelto', subtitulo: 'El incidente ya no está activo', hora: hora(actualizado), estado: 'completado' },
    ];
  }

  // Sin subtítulo propio (Pendiente o un estado desconocido) nadie lo ha revisado: tampoco hay hora que mostrar.
  const subtitulo = SUBTITULOS[estado];
  return [
    enviado,
    {
      id: 'revision',
      titulo: estadoStyles[mapearEstadoMio(estado)].label,
      subtitulo: subtitulo ?? 'Aún sin revisar',
      hora: subtitulo ? hora(actualizado) : '–',
      estado: 'activo',
    },
    { id: 'resuelto', titulo: 'Resuelto', subtitulo: 'Te avisaremos cuando termine', hora: '–', estado: 'pendiente' },
  ];
}