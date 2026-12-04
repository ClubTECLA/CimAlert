import { env } from './env';
import { useSessionStore } from './session';

// Sin respuesta en este tiempo se da la petición por perdida: sin esto, una red que "conecta"
// pero no entrega (señal débil, wifi con portal cautivo) deja la pantalla cargando para siempre.
const TIEMPO_LIMITE_MS = 15_000;

export class ApiError extends Error {
  constructor(
    public readonly status: number,
    message: string,
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

/** La petición no llegó al servidor (sin internet, servidor caído o tiempo agotado). */
export class ErrorRed extends Error {
  constructor(message = 'No hay conexión con el servidor.') {
    super(message);
    this.name = 'ErrorRed';
  }
}

/** `fetch` que convierte los fallos de red y el tiempo agotado en `ErrorRed`. */
export async function fetchConRed(
  url: string,
  init: RequestInit = {},
  tiempoLimiteMs: number = TIEMPO_LIMITE_MS,
): Promise<Response> {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), tiempoLimiteMs);
  // La señal del llamador también cancela, sin quitarle el tiempo límite a la petición.
  const delLlamador = init.signal;
  const cancelar = () => controller.abort();
  if (delLlamador?.aborted) controller.abort();
  else delLlamador?.addEventListener('abort', cancelar);
  try {
    return await fetch(url, { ...init, signal: controller.signal });
  } catch (err) {
    // Cancelación pedida por el llamador: no es un fallo de red.
    if (delLlamador?.aborted) throw err;    // `fetch` solo rechaza cuando no hubo respuesta: los errores HTTP llegan como `response.ok === false`.
    throw new ErrorRed();
  } finally {
    clearTimeout(timer);
    delLlamador?.removeEventListener('abort', cancelar);
  }
}

export async function http<T>(
  path: string,
  init: RequestInit = {},
  {
    tiempoLimiteMs,
    auth = true,
    reintento = false,
  }: {
    tiempoLimiteMs?: number;
    /** `false` en las rutas públicas (login, registro, recuperación): no se manda el token de la sesión,
     * así que su 401 (p. ej. contraseña incorrecta) nunca se confunde con una sesión vencida. */
    auth?: boolean;
    /** Uso interno: la petición ya se repitió tras renovar el token, así que no se renueva otra vez. */
    reintento?: boolean;
  } = {},
): Promise<T> {
  const { token: tokenSesion, idSesion } = useSessionStore.getState();
  const token = auth ? tokenSesion : null;
  // Con un formulario (subir una foto) `fetch` fija el Content-Type con su boundary; forzar JSON lo rompería.
  const esFormulario = init.body instanceof FormData;

  const headers: Record<string, string> = {
    ...(!esFormulario && { 'Content-Type': 'application/json' }),
    ...(token && { Authorization: `Bearer ${token}` }),
  };
  // Los headers de quien llama van al final y reemplazan a los de arriba aunque cambien las mayúsculas
  // ("authorization" sustituye a "Authorization"): HTTP no las distingue y no deben quedar las dos.
  // `new Headers` acepta las tres formas de RequestInit.headers: objeto, lista de pares o Headers.
  new Headers(init.headers).forEach((valor, nombre) => {
    for (const k of Object.keys(headers)) if (k.toLowerCase() === nombre.toLowerCase()) delete headers[k];
    headers[nombre] = valor;
  });
  // Quien llama puso su propio Authorization: ese token no es el de la sesión aunque valga lo mismo, así que
  // no se renueva (al repetir la petición volvería a mandar el suyo).
  let autorizacionPropia = false;
  new Headers(init.headers).forEach((_, nombre) => {
    if (nombre.toLowerCase() === 'authorization') autorizacionPropia = true;
  });
  // El token que de verdad se mandó: quien llama puede poner su propio Authorization.
  const autorizacion = Object.entries(headers).find(([k]) => k.toLowerCase() === 'authorization')?.[1];
  const tokenEnviado = autorizacion?.startsWith('Bearer ') ? autorizacion.slice('Bearer '.length) : null;

  const response = await fetchConRed(`${env.apiUrl}${path}`, { ...init, headers }, tiempoLimiteMs);

  if (!response.ok) {
    // Un 401 con el token de la sesión significa que venció (a las 24 h): se renueva con el refresh token
    // y se repite la petición una vez. Un token puesto por quien llama no se renueva.
    if (response.status === 401 && auth && tokenEnviado && !autorizacionPropia && !reintento) {
      const nuevo = await renovarSesion(tokenEnviado, idSesion);
      // Solo se repite dentro de la misma sesión: si mientras tanto se entró con otra cuenta, repetir la
      // petición la haría a nombre de esa cuenta (p. ej. publicar un reporte de la anterior).
      if (nuevo && useSessionStore.getState().idSesion === idSesion) {
        return http<T>(path, init, { tiempoLimiteMs, auth, reintento: true });
      }
    }
    // Si no se pudo renovar (o se cambió la contraseña), se cierra la sesión en el teléfono en vez de
    // seguir fallando en cada pantalla. Solo si el rechazado fue el token de la sesión: expirarSesion
    // además ignora uno que ya no es el actual.
    // Nunca en una ruta pública (`auth: false`): ahí un 401 es de credenciales, no de la sesión.
    if (response.status === 401 && auth && tokenEnviado) useSessionStore.getState().expirarSesion(tokenEnviado);
    const body = (await response.json().catch(() => null)) as { message?: string } | null;
    throw new ApiError(response.status, body?.message ?? `HTTP ${response.status}`);
  }

  // Sin cuerpo (204, o 202 de POST /auth/recovery) no hay JSON que leer.
  const cuerpo = await response.text();
  return (cuerpo ? JSON.parse(cuerpo) : undefined) as T;
}

// Renovaciones en curso, por token de acceso rechazado: las peticiones de una misma sesión rechazadas a la
// vez comparten una sola llamada a /auth/refresh, porque el backend rota el refresh token y el segundo
// intento con el mismo ya no serviría. Van por token y no una sola para todos: si mientras una sesión se
// renueva se entra con otra cuenta, la nueva no debe esperar (ni recibir) la renovación de la anterior.
const renovacionesEnCurso = new Map<string, Promise<string | null>>();

/** Renueva la sesión `idSesion`, cuyo token de acceso `rechazado` devolvió 401. Devuelve el token con el que
 * hay que repetir la petición, o `null` si no hay que repetirla: la sesión ya no se puede renovar, o ya no
 * es la misma (se cerró o se entró con otra cuenta).
 * Un fallo de red o del servidor (429, 500) se lanza sin cerrar la sesión: se podrá renovar después. */
export function renovarSesion(rechazado: string, idSesion: number): Promise<string | null> {
  const sesion = useSessionStore.getState();
  // Otra sesión: la petición era de la anterior y no se repite con las credenciales de esta.
  if (sesion.idSesion !== idSesion) return Promise.resolve(null);
  // Misma sesión, ya renovada por otra petición: se repite con el token nuevo.
  if (sesion.token !== rechazado) return Promise.resolve(sesion.token);
  if (!sesion.refreshToken) return Promise.resolve(null);
  let renovacion = renovacionesEnCurso.get(rechazado);
  if (!renovacion) {
    renovacion = pedirRenovacion(sesion.refreshToken, rechazado, idSesion).finally(() => {
      renovacionesEnCurso.delete(rechazado);
    });
    renovacionesEnCurso.set(rechazado, renovacion);
  }
  return renovacion;
}

async function pedirRenovacion(refreshToken: string, rechazado: string, idSesion: number): Promise<string | null> {
  const response = await fetchConRed(`${env.apiUrl}/auth/refresh`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ refresh_token: refreshToken }),
  });
  if (!response.ok) {
    // 401: la sesión venció o se revocó (cerró sesión en otro lado, cambió la contraseña). No hay más que hacer.
    if (response.status === 401 || response.status === 400) return null;
    const body = (await response.json().catch(() => null)) as { message?: string } | null;
    throw new ApiError(response.status, body?.message ?? `HTTP ${response.status}`);
  }
  const { access_token, refresh_token } = (await response.json()) as { access_token: string; refresh_token?: string };
  const actual = useSessionStore.getState();
  // Mientras se renovaba se cerró la sesión o se entró con otra cuenta: no se pisa ni se repite nada.
  if (actual.idSesion !== idSesion) return null;
  if (actual.token !== rechazado) return actual.token;
  // Dentro de la gracia de rotación (30 s, otra petición ya rotó) el backend responde `refresh_token` vacío:
  // entonces sigue valiendo el que se tiene.
  actual.renovarTokens(access_token, refresh_token || actual.refreshToken);
  return access_token;
}
