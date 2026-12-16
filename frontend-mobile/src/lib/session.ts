import { useSyncExternalStore } from 'react';
import AsyncStorage from '@react-native-async-storage/async-storage';
import { almacenSesion } from './almacenSesion';
import { create } from 'zustand';
import { createJSONStorage, persist } from 'zustand/middleware';
import { env } from './env';

/** `null`: todavía no elige (Bienvenida). `invitado`: solo ve el mapa y los reportes. */
export type ModoSesion = 'invitado' | 'usuario';

// Con mocks (sin backend), terminar el registro o el inicio de sesión deja esta sesión de prueba
// para poder recorrer la app como usuario. Con backend real se guarda el token de /auth/login o /auth/register.
const TOKEN_SIMULADO = 'sesion-simulada';

export interface OpcionesSesion {
  /** Refresh token de la sesión (login con `client: "mobile"`): renueva el token de acceso cuando vence. */
  refreshToken?: string | null;
  /** "Recordarme": con `true` la sesión se guarda en el teléfono; con `false` se pierde al cerrar la app.
   * Por defecto `true`, como se comportaba la sesión antes de existir la opción. */
  recordar?: boolean;
}

interface SessionState {
  token: string | null;
  refreshToken: string | null;
  recordar: boolean;
  modo: ModoSesion | null;
  /** Cambia al iniciar o cerrar sesión, no al renovar el token: quien guarda datos de la cuenta lo usa
   * para saber cuándo es otra sesión y no solo un token nuevo de la misma. */
  idSesion: number;
  setToken: (token: string | null) => void;
  entrarComoInvitado: () => void;
  /** Sin token (mientras no haya auth real) se usa la sesión simulada. */
  iniciarSesion: (token?: string, opciones?: OpcionesSesion) => void;
  /** Guarda los tokens que devolvió POST /auth/refresh, sin cambiar de sesión. */
  renovarTokens: (token: string, refreshToken: string | null) => void;
  /** Cierra la sesión o sale del modo invitado: vuelve a la Bienvenida. */
  clear: () => void;
  /** El backend rechazó `token` (401: venció o se cambió la contraseña). Cierra la sesión y avisa,
   * pero solo si ese sigue siendo el token actual: varias peticiones rechazadas a la vez, o una que
   * llega después de iniciar sesión de nuevo, no deben cerrar la sesión nueva ni avisar dos veces. */
  expirarSesion: (token: string) => void;
}

type AlExpirar = () => void;
const alExpirar = new Set<AlExpirar>();

/** Avisa cuando el backend rechaza la sesión. Devuelve la función para dejar de escuchar. */
export function onSesionExpirada(cb: AlExpirar): () => void {
  alExpirar.add(cb);
  return () => {
    alExpirar.delete(cb);
  };
}

const SIN_SESION = { token: null, refreshToken: null, recordar: false, modo: null } as const;

type Guardado = Pick<SessionState, 'token' | 'refreshToken' | 'recordar' | 'modo'>;

/** Lo que se guarda en el teléfono. Sin "Recordarme" no se guardan los tokens: al volver a abrir la app
 * se empieza en la Bienvenida. El modo invitado sí se recuerda, porque no tiene datos de nadie. */
export function aGuardar({ token, refreshToken, recordar, modo }: Guardado): Guardado {
  if (modo === 'usuario' && recordar) return { token, refreshToken, recordar, modo };
  return { ...SIN_SESION, modo: modo === 'invitado' ? 'invitado' : null };
}

export const useSessionStore = create<SessionState>()(
  persist<SessionState, [], [], Guardado>(
    (set, get) => ({
      ...SIN_SESION,
      idSesion: 0,
      setToken: (token) => set({ token }),
      entrarComoInvitado: () => set((s) => ({ ...SIN_SESION, modo: 'invitado', idSesion: s.idSesion + 1 })),
      iniciarSesion: (token, { refreshToken = null, recordar = true } = {}) => {
        const efectivo = token ?? (env.useMocks ? TOKEN_SIMULADO : null);
        if (efectivo === null) return;
        set((s) => ({ token: efectivo, refreshToken, recordar, modo: 'usuario', idSesion: s.idSesion + 1 }));
      },
      renovarTokens: (token, refreshToken) => set({ token, refreshToken }),
      clear: () => set((s) => ({ ...SIN_SESION, idSesion: s.idSesion + 1 })),
      expirarSesion: (token) => {
        if (get().token !== token) return;
        set((s) => ({ ...SIN_SESION, idSesion: s.idSesion + 1 }));
        alExpirar.forEach((cb) => cb());
      },
    }),
    {
      // Con "Recordarme" se entra directo al mapa en la siguiente apertura; ver `aGuardar`.
      name: 'sesion',
      storage: createJSONStorage(() => almacenSesion),
      partialize: aGuardar,
      // Sesiones guardadas antes de existir "Recordarme" (sin el campo): se siguen recordando.
      merge: (guardado, actual) => {
        const g = (guardado ?? {}) as Partial<Guardado>;
        // Sin token guardado (lectura segura fallida o escritura omitida) no hay sesión que restaurar.
        if (g.modo === 'usuario' && !g.token) return { ...actual, ...SIN_SESION, modo: null };
        return { ...actual, ...g, recordar: g.recordar ?? g.modo === 'usuario', refreshToken: g.refreshToken ?? null };
      },
    },
  ),
);

/** true cuando se puede iniciar sesión sin backend (mocks activos). */
export const puedeSimularSesion = env.useMocks;

/** `false` hasta que la sesión guardada se termina de leer del almacenamiento. */
export function useSesionCargada(): boolean {
  return useSyncExternalStore(suscribirCarga, estaCargada);
}

const suscribirCarga = (alCambiar: () => void) => useSessionStore.persist.onFinishHydration(alCambiar);
const estaCargada = () => useSessionStore.persist.hasHydrated();

/** true salvo con sesión iniciada: el invitado solo puede ver el mapa y los reportes. */
export function useEsInvitado(): boolean {
  return useSessionStore((s) => s.modo !== 'usuario');
}

export const idSesionActual = (): number => useSessionStore.getState().idSesion;