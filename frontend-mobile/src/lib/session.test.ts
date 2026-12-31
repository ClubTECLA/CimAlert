import { beforeEach, describe, expect, it, vi } from 'vitest';

// Los tokens van al almacén seguro (expo-secure-store) y el resto del estado a AsyncStorage. Ambos son
// módulos nativos; aquí bastan almacenamientos en memoria. `seguro` se expone para inspeccionarlo.
const seguro = vi.hoisted(() => new Map<string, string>());
const fallos = vi.hoisted(() => ({ escritura: false, borrado: false }));
vi.mock('expo-secure-store', () => ({
  getItemAsync: async (k: string) => seguro.get(k) ?? null,
  setItemAsync: async (k: string, v: string) => {
    if (fallos.escritura) throw new Error('fallo simulado del almacén seguro');
    seguro.set(k, v);
  },
  deleteItemAsync: async (k: string) => {
    if (fallos.borrado) throw new Error('fallo simulado del almacén seguro');
    seguro.delete(k);
  },
}));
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
  // clear() guarda el estado vacío por la cola del almacenamiento; se espera a que termine para que no
  // pise lo que algún test escriba directo en AsyncStorage (p. ej. la sesión anterior a "Recordarme").
  beforeEach(async () => {
    useSessionStore.getState().clear();
    await new Promise((r) => setTimeout(r, 0));
  });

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

// Los valores son únicos ('...-secreto') para poder buscarlos como texto dentro de lo guardado.
describe('almacenamiento seguro de los tokens', () => {
  const vaciarCola = () => new Promise((r) => setTimeout(r, 0));

  beforeEach(async () => {
    useSessionStore.getState().clear();
    await vaciarCola();
    seguro.clear();
  });

  it('con "Recordarme" los tokens van al almacén seguro y no a AsyncStorage', async () => {
    useSessionStore.getState().iniciarSesion('tok-secreto', { refreshToken: 'ref-secreto', recordar: true });

    await vi.waitFor(() => expect([...seguro.values()].sort()).toEqual(['ref-secreto', 'tok-secreto']));

    const enAsyncStorage = await AsyncStorage.getItem('sesion');
    expect(enAsyncStorage).not.toContain('tok-secreto');
    expect(enAsyncStorage).not.toContain('ref-secreto');
    expect(enAsyncStorage).toContain('usuario'); // el resto del estado sí queda ahí
  });

  it('sin "Recordarme" no se guarda ningún token en ninguna parte', async () => {
    useSessionStore.getState().iniciarSesion('tok-secreto', { refreshToken: 'ref-secreto', recordar: false });
    await vaciarCola();

    expect(seguro.size).toBe(0);
    expect(await AsyncStorage.getItem('sesion')).not.toContain('tok-secreto');
  });

  it('cerrar sesión borra los tokens del almacén seguro', async () => {
    useSessionStore.getState().iniciarSesion('tok-secreto', { refreshToken: 'ref-secreto', recordar: true });
    await vi.waitFor(() => expect(seguro.size).toBe(2));

    useSessionStore.getState().clear();

    await vi.waitFor(() => expect(seguro.size).toBe(0));
  });

  it('migra los tokens que versiones anteriores dejaron en texto plano en AsyncStorage', async () => {
    await AsyncStorage.setItem(
      'sesion',
      JSON.stringify({
        state: { token: 'tok-viejo-secreto', refreshToken: 'ref-viejo-secreto', modo: 'usuario', recordar: true },
        version: 0,
      }),
    );

    await useSessionStore.persist.rehydrate();

    // La sesión se conserva, pero los tokens ya solo están en el almacén seguro.
    expect(useSessionStore.getState()).toMatchObject({
      token: 'tok-viejo-secreto',
      refreshToken: 'ref-viejo-secreto',
      modo: 'usuario',
    });
    expect([...seguro.values()].sort()).toEqual(['ref-viejo-secreto', 'tok-viejo-secreto']);
    const enAsyncStorage = await AsyncStorage.getItem('sesion');
    expect(enAsyncStorage).not.toContain('tok-viejo-secreto');
    expect(enAsyncStorage).not.toContain('ref-viejo-secreto');
  });
});

describe('guardados incompletos y usuarios sin credenciales', () => {
  const vaciarCola = () => new Promise((r) => setTimeout(r, 0));

  beforeEach(async () => {
    fallos.escritura = false;
    fallos.borrado = false;
    useSessionStore.getState().clear();
    await vaciarCola();
    seguro.clear();
  });

  it('si falla guardar los tokens de una sesión nueva, al reabrir no se restaura la anterior', async () => {
    useSessionStore.getState().iniciarSesion('tok-a-secreto', { refreshToken: 'ref-a-secreto', recordar: true });
    await vi.waitFor(() => expect(seguro.size).toBe(2));

    fallos.escritura = true;
    try {
      useSessionStore.getState().iniciarSesion('tok-b-secreto', { refreshToken: 'ref-b-secreto', recordar: true });
      await vaciarCola();
    } finally {
      fallos.escritura = false;
    }

    // La sesión nueva sigue activa en memoria...
    expect(useSessionStore.getState().token).toBe('tok-b-secreto');

    // ...pero al reabrir la app no vuelve ni la anterior ni nada a medias.
    await useSessionStore.persist.rehydrate();
    expect(useSessionStore.getState()).toMatchObject({ token: null, refreshToken: null, modo: null });
    expect(seguro.size).toBe(0);
  });

  it('si al cerrar sesión falla escribir la marca, los tokens se borran igual', async () => {
    useSessionStore.getState().iniciarSesion('tok-secreto', { refreshToken: 'ref-secreto', recordar: true });
    await vi.waitFor(() => expect(seguro.size).toBe(2));

    // Solo falla la primera escritura del cierre de sesión: la de la marca.
    const escritura = vi.spyOn(AsyncStorage, 'setItem').mockRejectedValueOnce(new Error('fallo simulado de AsyncStorage'));
    try {
      useSessionStore.getState().clear();
      await vaciarCola();
    } finally {
      escritura.mockRestore();
    }

    await useSessionStore.persist.rehydrate();
    expect(useSessionStore.getState()).toMatchObject({ token: null, refreshToken: null, modo: null });
    expect(seguro.size).toBe(0);
  });

  it('si al cerrar sesión falla borrar los tokens, al reabrir no se restaura la sesión', async () => {
    useSessionStore.getState().iniciarSesion('tok-secreto', { refreshToken: 'ref-secreto', recordar: true });
    await vi.waitFor(() => expect(seguro.size).toBe(2));

    fallos.borrado = true;
    try {
      useSessionStore.getState().clear();
      await vaciarCola();
    } finally {
      fallos.borrado = false;
    }
    expect(await AsyncStorage.getItem('sesion')).toContain('credencialesInvalidas');

    await useSessionStore.persist.rehydrate();
    expect(useSessionStore.getState()).toMatchObject({ token: null, refreshToken: null, modo: null });
    expect(seguro.size).toBe(0);
  });

  it('un usuario recordado sin token guardado se restaura sin sesión', async () => {
    await AsyncStorage.setItem(
      'sesion',
      JSON.stringify({ state: { token: null, refreshToken: null, modo: 'usuario', recordar: true }, version: 0 }),
    );

    await useSessionStore.persist.rehydrate();

    expect(useSessionStore.getState()).toMatchObject({ token: null, modo: null });
  });
});