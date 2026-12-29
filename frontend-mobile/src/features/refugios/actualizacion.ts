import type { Query } from '@tanstack/react-query';

/** Cada cuánto se vuelven a pedir los refugios mientras se ven en el mapa; el mismo ritmo que el panel web. */
export const REFUGIOS_INTERVALO_MS = 30_000;

/**
 * Opciones de la consulta que mantienen al día la gente que hay en cada refugio. Solo se piden mientras se ven
 * (`visibles`): con la capa apagada, otra pantalla encima o la app en segundo plano no se gasta batería ni datos.
 * Al volver a verlos se piden enseguida si la última respuesta ya pasó del intervalo.
 */
export function opcionesDeActualizacion(visibles: boolean) {
  return {
    enabled: visibles,
    staleTime: REFUGIOS_INTERVALO_MS,
    // Sin una primera carga buena no se repite sola: el aviso del mapa ya ofrece reintentar.
    refetchInterval: (consulta: Pick<Query, 'state'>) =>
      consulta.state.data === undefined ? (false as const) : REFUGIOS_INTERVALO_MS,
  };
}
