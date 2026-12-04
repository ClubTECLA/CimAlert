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
 */

const CLAVE_TOKEN = 'cimalert.sesion.token';
const CLAVE_REFRESH = 'cimalert.sesion.refresh';

type EstadoGuardado = { token?: string | null; refreshToken?: string | null; [k: string]: unknown };
type Guardado = { state?: EstadoGuardado; version?: number };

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

export const almacenSesion: StateStorage = {
  async getItem(nombre) {
    const crudo = await AsyncStorage.getItem(nombre);
    if (crudo === null) {
      // Sin estado guardado (p. ej. app reinstalada): iOS puede conservar el Keychain, así que se limpia.
      await borrarSeguro();
      return null;
    }

    const guardado = parsear(crudo);
    if (!guardado) return null;
    const estado: EstadoGuardado = guardado.state ?? {};

    // Migración: versiones anteriores guardaban los tokens en texto plano dentro de AsyncStorage.
    // Se pasan al almacén seguro y se borran de AsyncStorage aunque la copia segura falle: es mejor
    // pedir que inicie sesión de nuevo que dejar la credencial expuesta.
    if (estado.token || estado.refreshToken) {
      try {
        await escribirSeguro(CLAVE_TOKEN, estado.token);
        await escribirSeguro(CLAVE_REFRESH, estado.refreshToken);
      } catch {
        // la sesión se pierde; el finally limpia la copia en texto plano
      } finally {
        await AsyncStorage.setItem(
          nombre,
          JSON.stringify({ ...guardado, state: { ...estado, token: null, refreshToken: null } }),
        );
      }
    }

    const token = await leerSeguro(CLAVE_TOKEN);
    const refreshToken = await leerSeguro(CLAVE_REFRESH);
    return JSON.stringify({ ...guardado, state: { ...estado, token, refreshToken } });
  },

  async setItem(nombre, valor) {
    const guardado = parsear(valor);
    if (!guardado) return;
    const estado: EstadoGuardado = guardado.state ?? {};

    // Si el almacén seguro falla, los tokens solo viven en memoria: nunca se caen a AsyncStorage.
    try {
      await escribirSeguro(CLAVE_TOKEN, estado.token);
      await escribirSeguro(CLAVE_REFRESH, estado.refreshToken);
    } catch {
      // sin persistencia de tokens en esta sesión
    }

    await AsyncStorage.setItem(
      nombre,
      JSON.stringify({ ...guardado, state: { ...estado, token: null, refreshToken: null } }),
    );
  },

  async removeItem(nombre) {
    await borrarSeguro();
    await AsyncStorage.removeItem(nombre);
  },
};