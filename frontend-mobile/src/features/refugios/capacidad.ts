import type { Refugio } from './types';

/** Lo que la tarjeta muestra de la ocupación de un refugio. */
export interface OcupacionRefugio {
  /** Personas que hay ahora y, si se sabe, cuántas caben: "30 de 100", o solo "30". */
  personas: string;
  /** Parte ocupada (0-1) para llenar la barra; `null` si no hay capacidad con la que compararla. */
  fraccion: number | null;
  /** "70 lugares disponibles"; `null` si no se registró la capacidad. */
  disponibles: string | null;
}

function textoDisponibles(libres: number): string {
  if (libres <= 0) return 'Sin lugares disponibles';
  return libres === 1 ? '1 lugar disponible' : `${libres} lugares disponibles`;
}

/**
 * Cuánta gente hay en el refugio: uno vacío de 80 lugares es "0 de 80". `null` si no se registró cuánta hay,
 * porque un 0 inventado se leería como que está vacío.
 */
export function ocupacionDeRefugio({ capacidad, ocupados }: Pick<Refugio, 'capacidad' | 'ocupados'>): OcupacionRefugio | null {
  if (ocupados === null) return null;
  if (capacidad === null) return { personas: String(ocupados), fraccion: null, disponibles: null };
  return {
    personas: `${ocupados} de ${capacidad}`,
    fraccion: capacidad > 0 ? Math.min(1, ocupados / capacidad) : null,
    disponibles: textoDisponibles(capacidad - ocupados),
  };
}
