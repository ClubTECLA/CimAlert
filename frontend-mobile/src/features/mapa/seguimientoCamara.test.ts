import { describe, expect, it } from 'vitest';
import { movimientoDeSeguimiento } from './seguimientoCamara';

const CENTRADA = { lat: 32.5262, lng: -117.0203 };
// ~55 m al norte de CENTRADA.
const MAS_ADELANTE = { lat: 32.5267, lng: -117.0203 };
// ~1 m al norte: ruido del GPS.
const CASI_IGUAL = { lat: 32.526209, lng: -117.0203 };

const base = { siguiendo: true, posicion: MAS_ADELANTE, centrada: CENTRADA, ahora: 10_000, vueloHasta: 0 };

describe('movimientoDeSeguimiento', () => {
  it('centra el mapa en la nueva posición sin tocar el zoom', () => {
    expect(movimientoDeSeguimiento(base)).toEqual({ center: [MAS_ADELANTE.lng, MAS_ADELANTE.lat] });
  });

  it('no mueve el mapa si el usuario lo soltó', () => {
    expect(movimientoDeSeguimiento({ ...base, siguiendo: false })).toBeNull();
  });

  it('no mueve el mapa si todavía no hay posición', () => {
    expect(movimientoDeSeguimiento({ ...base, posicion: null })).toBeNull();
  });

  it('ignora el ruido del GPS', () => {
    expect(movimientoDeSeguimiento({ ...base, posicion: CASI_IGUAL })).toBeNull();
  });

  it('centra si no había una posición centrada antes', () => {
    expect(movimientoDeSeguimiento({ ...base, centrada: null })).toEqual({
      center: [MAS_ADELANTE.lng, MAS_ADELANTE.lat],
    });
  });

  it('conserva el zoom de destino si llega un fix a mitad del vuelo inicial', () => {
    expect(movimientoDeSeguimiento({ ...base, vueloHasta: 10_500, zoomDelVuelo: 16 })).toEqual({
      center: [MAS_ADELANTE.lng, MAS_ADELANTE.lat],
      zoom: 16,
    });
  });
});
