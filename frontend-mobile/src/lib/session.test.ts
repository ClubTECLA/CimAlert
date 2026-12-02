import { beforeEach, describe, expect, it, vi } from 'vitest';

// La sesión se guarda en AsyncStorage (módulo nativo); aquí basta un almacenamiento en memoria.
vi.mock('@react-native-async-storage/async-storage', () => {
  const datos = new Map<string, string>();
  return {
    default: {
      getItem: async (k: string) => datos.get(k) ?? null,
      setItem: async (k: string, v: string) => void datos.set(k, v),
      removeItem: async (k: string) => void datos.delete(k),
    },
  };
});
vi.mock('./env', () => ({ env: { apiUrl: 'http://localhost/api/v1', useMocks: false } }));

import AsyncStorage from '@react-native-async-storage/async-storage';
import { aGuardar, onSesionExpirada, useSessionStore } from './session';

// expirarSesion es lo que llama `http` cuando el backend responde 401 con un token.
describe('expirarSesion', () => {
  beforeEach(() => useSessionStore.setState({ token: 'tok-1', modo: 'usuario' }));

  it('con el token actual cierra la sesión (vuelve a la Bienvenida) y avisa', () => {
    const aviso = vi.fn();
    const dejar = onSesionExpirada(aviso);

    useSessionStore.getState().expirarSesion('tok-1');

    expect(useSessionStore.getState()).toMatchObject({ token: null, modo: null });
    expect(aviso).toHaveBeenCalledTimes(1);
    dejar();
  });

  it('varias peticiones rechazadas a la vez solo avisan una vez', () => {
    const aviso = vi.fn();
    const dejar = onSesionExpirada(aviso);

    useSessionStore.getState().expirarSesion('tok-1');
    useSessionStore.getState().expirarSesion('tok-1');

    expect(aviso).toHaveBeenCalledTimes(1);
    dejar();
  });

  it('un rechazo de un token viejo no cierra la sesión nueva', () => {
    // Una petición lenta hecha con tok-1 vuelve con 401 cuando el usuario ya entró con tok-2.
    useSessionStore.setState({ token: 'tok-2', modo: 'usuario' });
    const aviso = vi.fn();
    const dejar = onSesionExpirada(aviso);

    useSessionStore.getState().expirarSesion('tok-1');

    expect(useSessionStore.getState()).toMatchObject({ token: 'tok-2', modo: 'usuario' });
    expect(aviso).not.toHaveBeenCalled();
    dejar();
  });

  it('quien deja de escuchar ya no recibe el aviso', () => {
    const aviso = vi.fn();
    onSesionExpirada(aviso)();

    useSessionStore.getState().expirarSesion('tok-1');

    expect(aviso).not.toHaveBeenCalled();
  });
});

describe('Recordarme', () => {
  beforeEach(() => useSessionStore.getState().clear());

  it('con "Recordarme" se guardan los tokens en el teléfono', () => {
    expect(aGuardar({ token: 'tok', refreshToken: 'ref', recordar: true, modo: 'usuario' })).toEqual({
      token: 'tok',
      refreshToken: 'ref',
      recordar: true,
      modo: 'usuario',
    });
  });

  it('sin "Recordarme" no se guarda la sesión: al reabrir la app se vuelve a la Bienvenida', () => {
    expect(aGuardar({ token: 'tok', refreshToken: 'ref', recordar: false, modo: 'usuario' })).toEqual({
      token: null,
      refreshToken: null,
      recordar: false,
      modo: null,
    });
  });

  it('el modo invitado se recuerda siempre', () => {
    expect(aGuardar({ token: null, refreshToken: null, recordar: false, modo: 'invitado' }).modo).toBe('invitado');
  });

  it('iniciarSesion guarda el refresh token y la opción; sin opciones, recuerda la sesión como antes', () => {
    useSessionStore.getState().iniciarSesion('tok', { refreshToken: 'ref', recordar: false });
    expect(useSessionStore.getState()).toMatchObject({ token: 'tok', refreshToken: 'ref', recordar: false, modo: 'usuario' });

    useSessionStore.getState().iniciarSesion('tok-2');
    expect(useSessionStore.getState()).toMatchObject({ token: 'tok-2', refreshToken: null, recordar: true });
  });

  it('renovar el token sigue siendo la misma sesión; iniciar o cerrar sesión no', () => {
    useSessionStore.getState().iniciarSesion('tok', { refreshToken: 'ref' });
    const id = useSessionStore.getState().idSesion;

    useSessionStore.getState().renovarTokens('tok-nuevo', 'ref-nuevo');
    expect(useSessionStore.getState()).toMatchObject({ token: 'tok-nuevo', refreshToken: 'ref-nuevo', idSesion: id });

    useSessionStore.getState().clear();
    expect(useSessionStore.getState().idSesion).toBe(id + 1);
  });

  it('expirarSesion también olvida el refresh token', () => {
    useSessionStore.getState().iniciarSesion('tok', { refreshToken: 'ref' });
    useSessionStore.getState().expirarSesion('tok');
    expect(useSessionStore.getState()).toMatchObject({ token: null, refreshToken: null, modo: null });
  });

  it('una sesión guardada antes de existir "Recordarme" se sigue recordando', async () => {
    await AsyncStorage.setItem('sesion', JSON.stringify({ state: { token: 'viejo', modo: 'usuario' }, version: 0 }));
    await useSessionStore.persist.rehydrate();
    expect(useSessionStore.getState()).toMatchObject({ token: 'viejo', modo: 'usuario', recordar: true, refreshToken: null });
  });
});
