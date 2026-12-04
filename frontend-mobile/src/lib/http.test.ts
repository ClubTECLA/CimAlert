import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// La sesión persiste en AsyncStorage (módulo nativo): aquí solo importan los tokens.
const { expirarSesion, renovarTokens, sesion } = vi.hoisted(() => {
  const sesion = { token: 'tok-123' as string | null, refreshToken: null as string | null, idSesion: 1 };
  const renovarTokens = vi.fn((token: string, refreshToken: string | null) => {
    sesion.token = token;
    sesion.refreshToken = refreshToken;
  });
  return { expirarSesion: vi.fn(), renovarTokens, sesion };
});
vi.mock('./session', () => ({
  useSessionStore: { getState: () => ({ ...sesion, expirarSesion, renovarTokens }) },
}));
vi.mock('./env', () => ({ env: { apiUrl: 'http://localhost/api/v1', useMocks: false } }));

import { ErrorRed, http } from './http';

const respuestaJson = (cuerpo: unknown, status = 200) =>
  new Response(JSON.stringify(cuerpo), { status, headers: { 'Content-Type': 'application/json' } });

const cabecerasDe = (fetchMock: ReturnType<typeof vi.fn>): Record<string, string> =>
  (fetchMock.mock.calls[0][1] as RequestInit).headers as Record<string, string>;

describe('http', () => {
  let fetchMock: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    fetchMock = vi.fn(async () => respuestaJson({ ok: true }));
    vi.stubGlobal('fetch', fetchMock);
    Object.assign(sesion, { token: 'tok-123', refreshToken: null, idSesion: 1 });
    expirarSesion.mockClear();
    renovarTokens.mockClear();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.useRealTimers();
  });

  it('manda JSON por defecto', async () => {
    await http('/reportes', { method: 'POST', body: JSON.stringify({ a: 1 }) });

    expect(cabecerasDe(fetchMock)['Content-Type']).toBe('application/json');
  });

  it('siempre manda el token de la sesión', async () => {
    await http('/reportes');

    expect(cabecerasDe(fetchMock).Authorization).toBe('Bearer tok-123');
  });

  it('con un formulario NO fija el Content-Type: fetch pone el boundary del multipart', async () => {
    await http('/reportes/r-1/multimedia', { method: 'POST', body: new FormData() });

    expect(Object.keys(cabecerasDe(fetchMock)).map((k) => k.toLowerCase())).not.toContain('content-type');
  });

  it('con un formulario conserva el token', async () => {
    await http('/reportes/r-1/multimedia', { method: 'POST', body: new FormData() });

    expect(cabecerasDe(fetchMock).Authorization).toBe('Bearer tok-123');
  });

  it('devuelve el JSON de la respuesta', async () => {
    await expect(http('/reportes')).resolves.toEqual({ ok: true });
  });

  it.each([202, 204])('una respuesta %i sin cuerpo devuelve undefined', async (status) => {
    fetchMock.mockResolvedValueOnce(new Response(null, { status }));

    await expect(http('/auth/recovery', { method: 'POST' })).resolves.toBeUndefined();
  });

  describe('sesión rechazada', () => {
    beforeEach(() => expirarSesion.mockClear());

    it('un 401 con sesión cierra la sesión con el token que se mandó y sigue lanzando el error', async () => {
      fetchMock.mockResolvedValueOnce(respuestaJson({ message: 'no autenticado' }, 401));

      await expect(http('/auth/me')).rejects.toMatchObject({ status: 401 });
      expect(expirarSesion).toHaveBeenCalledWith('tok-123');
    });

    it('si quien llama manda su propio token, el 401 se reporta con ese token y no con el de la sesión', async () => {
      fetchMock.mockResolvedValueOnce(respuestaJson({ message: 'no autenticado' }, 401));

      await expect(http('/auth/me', { headers: { Authorization: 'Bearer otro' } })).rejects.toMatchObject({ status: 401 });
      // expirarSesion('otro') no cierra la sesión guardada (tok-123): solo actúa si es el token actual.
      expect(expirarSesion).toHaveBeenCalledWith('otro');
    });

    it('un authorization en minúsculas reemplaza al de la sesión: se manda y se reporta solo ese', async () => {
      fetchMock.mockResolvedValueOnce(respuestaJson({ message: 'no autenticado' }, 401));

      await expect(http('/auth/me', { headers: { authorization: 'Bearer otro' } })).rejects.toMatchObject({ status: 401 });
      const enviados = cabecerasDe(fetchMock);
      expect(Object.keys(enviados).filter((k) => k.toLowerCase() === 'authorization')).toEqual(['authorization']);
      expect(expirarSesion).toHaveBeenCalledWith('otro');
      expect(expirarSesion).not.toHaveBeenCalledWith('tok-123');
    });

    it('una ruta pública (auth: false) no manda el token y su 401 no cierra la sesión', async () => {
      // Alguien con sesión abierta se equivoca de contraseña en el login: 401 por credenciales.
      fetchMock.mockResolvedValueOnce(respuestaJson({ message: 'credenciales invalidas' }, 401));

      await expect(http('/auth/login', { method: 'POST' }, { auth: false })).rejects.toMatchObject({ status: 401 });
      expect(cabecerasDe(fetchMock).Authorization).toBeUndefined();
      expect(expirarSesion).not.toHaveBeenCalled();
    });

    it('en una ruta pública, ni un Authorization puesto a mano hace que el 401 cierre la sesión', async () => {
      fetchMock.mockResolvedValueOnce(respuestaJson({ message: 'credenciales invalidas' }, 401));

      await expect(
        http('/auth/login', { method: 'POST', headers: { Authorization: 'Bearer tok-123' } }, { auth: false }),
      ).rejects.toMatchObject({ status: 401 });
      expect(expirarSesion).not.toHaveBeenCalled();
    });

    it.each([
      ['una lista de pares', [['Authorization', 'Bearer otro']] as [string, string][]],
      ['un objeto Headers', new Headers({ Authorization: 'Bearer otro' })],
    ])('el token de quien llama en %s reemplaza al de la sesión', async (_, headers) => {
      fetchMock.mockResolvedValueOnce(respuestaJson({ message: 'no autenticado' }, 401));

      await expect(http('/auth/me', { headers })).rejects.toMatchObject({ status: 401 });
      const enviados = Object.entries(cabecerasDe(fetchMock)).filter(([k]) => k.toLowerCase() === 'authorization');
      expect(enviados.map(([, v]) => v)).toEqual(['Bearer otro']);
      expect(expirarSesion).toHaveBeenCalledWith('otro');
    });

    it('otros errores (403, 500) no tocan la sesión', async () => {
      fetchMock.mockResolvedValueOnce(respuestaJson({ message: 'prohibido' }, 403));
      await expect(http('/reportes')).rejects.toMatchObject({ status: 403 });
      expect(expirarSesion).not.toHaveBeenCalled();
    });
  });

  describe('tiempo límite', () => {
    // Un fetch que nunca responde y obedece la cancelación, como el real.
    const fetchColgado = () =>
      vi.fn(
        (_url: string, init: RequestInit) =>
          new Promise<Response>((_resolve, reject) => {
            init.signal?.addEventListener('abort', () => reject(new DOMException('abortado', 'AbortError')));
          }),
      );

    it('da por perdida una petición normal a los 15 s', async () => {
      vi.useFakeTimers();
      vi.stubGlobal('fetch', fetchColgado());

      const espera = expect(http('/reportes')).rejects.toBeInstanceOf(ErrorRed);
      await vi.advanceTimersByTimeAsync(15_000);

      await espera;
    });

    it('permite un tiempo límite mayor, para subir una foto con señal débil', async () => {
      vi.useFakeTimers();
      vi.stubGlobal('fetch', fetchColgado());
      let resuelta = false;

      const peticion = http('/reportes/r-1/multimedia', { method: 'POST', body: new FormData() }, { tiempoLimiteMs: 60_000 });
      peticion.catch(() => undefined).finally(() => (resuelta = true));
      await vi.advanceTimersByTimeAsync(30_000);
      expect(resuelta).toBe(false);

      await vi.advanceTimersByTimeAsync(30_000);
      await expect(peticion).rejects.toBeInstanceOf(ErrorRed);
    });
  });

  describe('renovar el token vencido', () => {
    // Responde según la ruta: /auth/refresh con `refresh`, y el resto según el token que se mandó.
    const servidor = (refresh: () => Response | Promise<Response>, aceptado = 'tok-nuevo') =>
      fetchMock.mockImplementation(async (url: string, init: RequestInit) => {
        if (url.endsWith('/auth/refresh')) return refresh();
        const auth = (init.headers as Record<string, string>).Authorization;
        return auth === `Bearer ${aceptado}` ? respuestaJson({ ok: true }) : respuestaJson({ message: 'no autenticado' }, 401);
      });
    const llamadasA = (ruta: string) => fetchMock.mock.calls.filter(([url]) => String(url).endsWith(ruta));

    beforeEach(() => {
      sesion.refreshToken = 'ref-123';
    });

    it('con un 401 renueva con el refresh token, guarda los nuevos y repite la petición', async () => {
      servidor(() => respuestaJson({ access_token: 'tok-nuevo', refresh_token: 'ref-nuevo' }));

      await expect(http('/auth/me')).resolves.toEqual({ ok: true });
      expect(JSON.parse(llamadasA('/auth/refresh')[0][1].body)).toEqual({ refresh_token: 'ref-123' });
      expect(renovarTokens).toHaveBeenCalledWith('tok-nuevo', 'ref-nuevo');
      expect(llamadasA('/auth/me')).toHaveLength(2);
      expect(expirarSesion).not.toHaveBeenCalled();
    });

    it('si el backend responde el refresh token vacío (gracia de rotación), conserva el que tenía', async () => {
      servidor(() => respuestaJson({ access_token: 'tok-nuevo', refresh_token: '' }));

      await expect(http('/auth/me')).resolves.toEqual({ ok: true });
      expect(renovarTokens).toHaveBeenCalledWith('tok-nuevo', 'ref-123');
    });

    it('si la renovación también es rechazada, cierra la sesión', async () => {
      servidor(() => respuestaJson({ message: 'sesión inválida o expirada' }, 401));

      await expect(http('/auth/me')).rejects.toMatchObject({ status: 401 });
      expect(expirarSesion).toHaveBeenCalledWith('tok-123');
      expect(renovarTokens).not.toHaveBeenCalled();
    });

    it('varias peticiones rechazadas a la vez comparten una sola renovación', async () => {
      servidor(() => respuestaJson({ access_token: 'tok-nuevo', refresh_token: 'ref-nuevo' }));

      await Promise.all([http('/auth/me'), http('/reportes'), http('/auth/me')]);
      expect(llamadasA('/auth/refresh')).toHaveLength(1);
    });

    it('una sesión nueva no se cuelga de la renovación que seguía en curso de la anterior', async () => {
      // La sesión A (tok-123) empieza a renovarse y la respuesta tarda.
      let responderA: (r: Response) => void = () => {};
      const refreshDeA = new Promise<Response>((r) => (responderA = r));
      let llamadasRefresh = 0;
      fetchMock.mockImplementation(async (url: string, init: RequestInit) => {
        if (url.endsWith('/auth/refresh')) {
          llamadasRefresh += 1;
          const { refresh_token } = JSON.parse(init.body as string);
          return refresh_token === 'ref-123' ? refreshDeA : respuestaJson({ access_token: 'tok-b2', refresh_token: 'ref-b2' });
        }
        const auth = (init.headers as Record<string, string>).Authorization;
        return auth === 'Bearer tok-b2' ? respuestaJson({ ok: true }) : respuestaJson({ message: 'no autenticado' }, 401);
      });
      const peticionA = http('/auth/me').catch(() => undefined);
      await vi.waitFor(() => expect(llamadasRefresh).toBe(1));

      // Mientras tanto se entra con la cuenta B, cuyo token también es rechazado.
      Object.assign(sesion, { token: 'tok-b', refreshToken: 'ref-b', idSesion: 2 });
      await expect(http('/auth/me')).resolves.toEqual({ ok: true });
      expect(llamadasRefresh).toBe(2);
      expect(renovarTokens).toHaveBeenCalledWith('tok-b2', 'ref-b2');

      responderA(respuestaJson({ access_token: 'tok-a2', refresh_token: 'ref-a2' }));
      await peticionA;
      // La renovación tardía de A no pisa la sesión de B.
      expect(renovarTokens).not.toHaveBeenCalledWith('tok-a2', 'ref-a2');
    });

    it('una petición de la cuenta anterior que recibe 401 no se repite con el token de la cuenta nueva', async () => {
      // La petición de A sale y, antes de que responda, se entra con la cuenta B.
      let responderA: (r: Response) => void = () => {};
      fetchMock.mockImplementation(async (url: string) => {
        if (url.endsWith('/auth/refresh')) return respuestaJson({ access_token: 'x', refresh_token: 'y' });
        return new Promise<Response>((r) => (responderA = r));
      });
      const peticionA = http('/reportes', { method: 'POST', body: JSON.stringify({ titulo: 'de A' }) });
      await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
      Object.assign(sesion, { token: 'tok-b', refreshToken: 'ref-b', idSesion: 2 });

      responderA(respuestaJson({ message: 'no autenticado' }, 401));
      await expect(peticionA).rejects.toMatchObject({ status: 401 });
      // Ni se renovó la sesión de B ni se volvió a mandar el reporte de A con el token de B.
      expect(fetchMock).toHaveBeenCalledTimes(1);
      expect(renovarTokens).not.toHaveBeenCalled();
    });

    it('sin red durante la renovación no cierra la sesión: se podrá renovar después', async () => {
      servidor(() => Promise.reject(new TypeError('Network request failed')));

      await expect(http('/auth/me')).rejects.toBeInstanceOf(ErrorRed);
      expect(expirarSesion).not.toHaveBeenCalled();
    });

    it('un error del servidor al renovar (500) tampoco cierra la sesión', async () => {
      servidor(() => respuestaJson({ message: 'boom' }, 500));

      await expect(http('/auth/me')).rejects.toMatchObject({ status: 500 });
      expect(expirarSesion).not.toHaveBeenCalled();
    });

    it('si la petición repetida vuelve a fallar con 401, no renueva otra vez y cierra la sesión', async () => {
      servidor(() => respuestaJson({ access_token: 'tok-nuevo', refresh_token: 'ref-nuevo' }), 'ninguno');

      await expect(http('/auth/me')).rejects.toMatchObject({ status: 401 });
      expect(llamadasA('/auth/refresh')).toHaveLength(1);
      expect(expirarSesion).toHaveBeenCalledWith('tok-nuevo');
    });

    it('sin refresh token (sesión de antes) no intenta renovar', async () => {
      sesion.refreshToken = null;
      servidor(() => respuestaJson({ access_token: 'tok-nuevo' }));

      await expect(http('/auth/me')).rejects.toMatchObject({ status: 401 });
      expect(llamadasA('/auth/refresh')).toHaveLength(0);
      expect(expirarSesion).toHaveBeenCalledWith('tok-123');
    });

    it('tampoco se renueva si quien llama pone a mano el mismo token que la sesión', async () => {
      servidor(() => respuestaJson({ access_token: 'tok-nuevo' }));

      await expect(http('/auth/me', { headers: { authorization: 'Bearer tok-123' } })).rejects.toMatchObject({ status: 401 });
      expect(llamadasA('/auth/refresh')).toHaveLength(0);
    });

    it('un token puesto por quien llama no se renueva', async () => {
      servidor(() => respuestaJson({ access_token: 'tok-nuevo' }));

      await expect(http('/auth/me', { headers: { Authorization: 'Bearer otro' } })).rejects.toMatchObject({ status: 401 });
      expect(llamadasA('/auth/refresh')).toHaveLength(0);
    });
  });
});
