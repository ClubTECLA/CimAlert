import AsyncStorage from '@react-native-async-storage/async-storage';
import * as SecureStore from 'expo-secure-store';
import type { StateStorage } from 'zustand/middleware';

/**
 * Almacenamiento para el `persist` de zustand en session.ts.
 *
 * Los tokens (token de acceso y refresh token) van en el almacén seguro del sistema (Keychain en iOS,
 * Keystore en Android). El resto del estado (modo, recordar, idSesion...) sigue en AsyncStorage, sin tokens.
 * Cada token usa su propia clave: SecureStore tiene un límite de tamaño por valor y un JWT puede ser largo.
 *
 * Lo que `persist` guarda es un JSON con la forma { state: {...}, version }.
 *
 * Dos garantías:
 * - Las operaciones van una tras otra (`enCola`): zustand no espera a `setItem`, y sin orden un cierre de
 *   sesión podía quedar a medias de un guardado y dejar credenciales, o mezclar tokens de dos sesiones.
 * - Un guardado que no termina deja una marca (`credencialesInvalidas`): al reabrir la app no se restauran
 *   credenciales a medias, ni las de la sesión anterior.
 */

const CLAVE_TOKEN = 'cimalert.sesion.token';
const CLAVE_REFRESH = 'cimalert.sesion.refresh';

type EstadoGuardado = { token?: string | null; refreshToken?: string | null; modo?: unknown; [k: string]: unknown };
type Guardado = { state?: EstadoGuardado; version?: number; credencialesInvalidas?: boolean };

// Cola de operaciones: cada una empieza cuando termina la anterior, falle o no.
let cola: Promise<unknown> = Promise.resolve();
function enCola<T>(tarea: () => Promise<T>): Promise<T> {
  const resultado = cola.then(tarea);
  cola = resultado.catch(() => undefined);
  return resultado;
}

async function escribirSeguro(clave: string, valor: string | null | undefined): Promise<void> {
  if (valor) await SecureStore.setItemAsync(clave, valor);
  else await SecureStore.deleteItemAsync(clave);
}

async function leerSeguro(clave: string): Promise<string | null> {
  try {
    return await SecureStore.getItemAsync(clave);
  } catch {
    return null; // se trata como "sin sesión"
  }
}

async function borrarSeguro(): Promise<void> {
  try {
    await SecureStore.deleteItemAsync(CLAVE_TOKEN);
    await SecureStore.deleteItemAsync(CLAVE_REFRESH);
  } catch {
    // no hay nada que borrar
  }
}

function parsear(crudo: string): Guardado | null {
  try {
    return JSON.parse(crudo) as Guardado;
  } catch {
    return null;
  }
}

/** El estado sin credenciales: un usuario sin tokens no tiene sesión que restaurar. */
function sinCredenciales(estado: EstadoGuardado): EstadoGuardado {
  return { ...estado, token: null, refreshToken: null, modo: estado.modo === 'usuario' ? null : estado.modo };
}

export const almacenSesion: StateStorage = {
  getItem: (nombre) =>
    enCola(async () => {
      const crudo = await AsyncStorage.getItem(nombre);
      if (crudo === null) {
        // Sin estado guardado (p. ej. app reinstalada): iOS puede conservar el Keychain, así que se limpia.
        await borrarSeguro();
        return null;
      }

      const guardado = parsear(crudo);
      if (!guardado) return null;
      const { credencialesInvalidas, ...resto } = guardado;
      const estado: EstadoGuardado = resto.state ?? {};

      // Un guardado anterior no terminó: lo que haya en el almacén seguro puede ser de otra sesión.
      if (credencialesInvalidas) {
        await borrarSeguro();
        return JSON.stringify({ ...resto, state: sinCredenciales(estado) });
      }

      // Migración: versiones anteriores guardaban los tokens en texto plano dentro de AsyncStorage.
      // Se pasan al almacén seguro y se borran de AsyncStorage aunque la copia segura falle: es mejor
      // pedir que inicie sesión de nuevo que dejar la credencial expuesta.
      if (estado.token || estado.refreshToken) {
        let copiado = true;
        try {
          await escribirSeguro(CLAVE_TOKEN, estado.token);
          await escribirSeguro(CLAVE_REFRESH, estado.refreshToken);
        } catch {
          copiado = false;
        }
        await AsyncStorage.setItem(
          nombre,
          JSON.stringify({ ...resto, state: { ...estado, token: null, refreshToken: null } }),
        );
        if (!copiado) {
          await borrarSeguro();
          return JSON.stringify({ ...resto, state: sinCredenciales(estado) });
        }
      }

      const token = await leerSeguro(CLAVE_TOKEN);
      const refreshToken = await leerSeguro(CLAVE_REFRESH);
      return JSON.stringify({ ...resto, state: { ...estado, token, refreshToken } });
    }),

  setItem: (nombre, valor) =>
    enCola(async () => {
      const guardado = parsear(valor);
      if (!guardado) return;
      const estado: EstadoGuardado = guardado.state ?? {};
      const sinTokens = { ...guardado, state: { ...estado, token: null, refreshToken: null } };

      const marcado = JSON.stringify({ ...sinTokens, credencialesInvalidas: true });

      // Sin token (cierre de sesión): la marca y los borrados van a la vez, porque basta con que una de las
      // dos cosas funcione para que la sesión anterior no se restaure.
      if (!estado.token) {
        const [, ...borrados] = await Promise.allSettled([
          AsyncStorage.setItem(nombre, marcado),
          SecureStore.deleteItemAsync(CLAVE_TOKEN),
          SecureStore.deleteItemAsync(CLAVE_REFRESH),
        ]);
        // Si quedó algún token, la marca se queda puesta.
        if (borrados.every((b) => b.status === 'fulfilled')) {
          await AsyncStorage.setItem(nombre, JSON.stringify(sinTokens));
        }
        return;
      }

      // 1. Marca de "guardado a medias" ANTES de tocar el almacén seguro. Si algo falla o la app se
      //    cierra entre los pasos, la marca queda y getItem no restaura credenciales sueltas.
      await AsyncStorage.setItem(nombre, marcado);

      // 2. Los tokens, solo en el almacén seguro. Si falla, la marca se queda y la sesión sigue activa
      //    en memoria: nunca se caen a AsyncStorage.
      try {
        await escribirSeguro(CLAVE_TOKEN, estado.token);
        await escribirSeguro(CLAVE_REFRESH, estado.refreshToken);
      } catch {
        return;
      }

      // 3. Todo se guardó: se quita la marca.
      await AsyncStorage.setItem(nombre, JSON.stringify(sinTokens));
    }),

  removeItem: (nombre) =>
    enCola(async () => {
      await borrarSeguro();
      await AsyncStorage.removeItem(nombre);
    }),
};