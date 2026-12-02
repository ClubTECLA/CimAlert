import { router } from 'expo-router';
import { puedeSimularSesion, useSessionStore, type OpcionesSesion } from '@/lib/session';

// Número del intento de login o registro más reciente. Si una respuesta llega tarde (p. ej. se salió de
// la pantalla y se entró con otra cuenta antes de que respondiera), ya no es la del último intento y se
// ignora: no debe reemplazar la sesión que se abrió después.
let ultimoIntento = 0;

/** Llamar al empezar un login o registro; el número se le pasa a `iniciarSesionYEntrar` con la respuesta. */
export function nuevoIntentoDeSesion(): number {
  ultimoIntento += 1;
  return ultimoIntento;
}

/** true mientras `intento` sea el último: para no mostrar el error de un intento que ya se descartó. */
export const esIntentoVigente = (intento: number): boolean => intento === ultimoIntento;

/** Descarta el intento en curso (p. ej. al salir de la pantalla de login): su respuesta, buena o mala,
 * se ignora cuando llegue. */
export function descartarIntentoDeSesion(): void {
  ultimoIntento += 1;
}

/** Inicia sesión y regresa al mapa, ya sea que el login se abrió desde la Bienvenida o desde el
 * mapa como invitado: `dismissTo` vuelve al mapa si está en el historial, o lo abre si no.
 * Con `intento`, solo entra si sigue siendo el intento más reciente. Devuelve si entró.
 * `opciones` lleva el refresh token y si se eligió "Recordarme". */
export function iniciarSesionYEntrar(token?: string, intento?: number, opciones?: OpcionesSesion): boolean {
  if (intento !== undefined && intento !== ultimoIntento) return false;
  // Sin token real solo se puede entrar con la sesión simulada, y esa existe únicamente con mocks.
  if (token === undefined && !puedeSimularSesion) return false;
  useSessionStore.getState().iniciarSesion(token, opciones);
  // Sin sesión el mapa está protegido (app/_layout.tsx): se navega en el siguiente tick, cuando
  // el layout ya se volvió a pintar con la ruta disponible.
  setTimeout(() => router.dismissTo('/(main)'), 0);
  return true;
}
