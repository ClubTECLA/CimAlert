import { distanciaMetros } from '@/lib/geo';
import type { Coordenadas } from '@/lib/ubicacion';

// Por debajo de esto el cambio es ruido del GPS: mover el mapa solo lo haría temblar.
const MOVIMIENTO_MIN_M = 5;

interface EstadoSeguimiento {
  /** false en cuanto el usuario mueve el mapa o abre algo. */
  siguiendo: boolean;
  posicion: Coordenadas | null;
  /** Última posición en la que se centró la cámara. */
  centrada: Coordenadas | null;
  ahora: number;
  /** Momento en que termina el vuelo hacia "Mi ubicación". */
  vueloHasta: number;
  zoomDelVuelo?: number;
}

export interface MovimientoCamara {
  center: [number, number];
  zoom?: number;
}

/** A dónde debe moverse la cámara para seguir al usuario, o `null` si no debe moverse. */
export function movimientoDeSeguimiento({
  siguiendo,
  posicion,
  centrada,
  ahora,
  vueloHasta,
  zoomDelVuelo,
}: EstadoSeguimiento): MovimientoCamara | null {
  if (!siguiendo || !posicion) return null;
  if (centrada && distanciaMetros(centrada, posicion) < MOVIMIENTO_MIN_M) return null;
  const center: [number, number] = [posicion.lng, posicion.lat];
  // Un movimiento nuevo interrumpe el vuelo en curso: sin repetir el zoom, el mapa quedaría a medio acercar.
  return ahora < vueloHasta ? { center, zoom: zoomDelVuelo } : { center };
}
