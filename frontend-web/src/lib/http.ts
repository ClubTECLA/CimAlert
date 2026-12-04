// Cliente de la API: todas las peticiones del web pasan por aquí. El access token vive solo en memoria y la sesión
// persistente la guarda el backend en una cookie HttpOnly (refresh_token). Si un token es rechazado (401), se pide
// uno nuevo con la cookie una sola vez y se reintenta; si la cookie ya no sirve, se cierra la sesión y se avisa.

const configuredApiUrl = import.meta.env.VITE_API_URL?.trim()

/** Base de la API: VITE_API_URL o /api/v1 (en desarrollo Vite la reenvía al backend; en producción, nginx). */
export const apiUrl = (configuredApiUrl || '/api/v1').replace(/\/+$/, '')

const accessTokenKey = 'access_token'

let accessToken: string | null = null
let expiredNotified = false
// Cambia al entrar, salir o expirar; NO cambia cuando solo rota el access token. Así distingue peticiones
// de una sesión vieja aunque ambas usen tokens distintos.
let sessionGeneration = 0

/** Sesiones anteriores guardaban el token en localStorage; ya no se usa y se limpia al tocar la sesión. */
function removeLegacyToken() {
    try {
        localStorage.removeItem(accessTokenKey)
    } catch {
        // Almacenamiento no disponible: no hay nada que limpiar.
    }
}
removeLegacyToken()

/** El token de la sesión solo se guarda y se lee aquí; AuthProvider lo pone al entrar y lo quita al salir. */
export const sessionToken = {
    get: () => accessToken,
    generation: () => sessionGeneration,
    /** Entrada o salida: cambia la identidad de la sesión e invalida peticiones en vuelo de la anterior. */
    set: (token: string) => {
        accessToken = token
        sessionGeneration += 1
        expiredNotified = false
        removeLegacyToken()
    },
    /** Rotación de access token dentro de la misma sesión: conserva la generación. */
    renew: (token: string) => {
        accessToken = token
        expiredNotified = false
        removeLegacyToken()
    },
    clear: () => {
        accessToken = null
        sessionGeneration += 1
        expiredNotified = false
        removeLegacyToken()
    },
}

const expiredListeners = new Set<() => void>()

/** Se llama cuando la sesión ya no se puede renovar: la interfaz debe reflejarlo. */
export function onSessionExpired(listener: () => void): () => void {
    expiredListeners.add(listener)
    return () => { expiredListeners.delete(listener) }
}

// Solo se avisa una vez: las peticiones en paralelo que llegaron con el token viejo no vuelven a notificar.
// La generación evita que un fallo de una sesión anterior cierre la que la reemplazó.
function expireSession(token?: string, generation = sessionToken.generation()) {
    if (generation !== sessionToken.generation()) return
    if (token !== undefined && accessToken !== token) return
    if (expiredNotified) return
    sessionToken.clear()
    expiredNotified = true
    for (const listener of expiredListeners) listener()
}

// Varias peticiones pueden recibir 401 a la vez: todas esperan la misma renovación, pero solo de su sesión.
type RefreshResult = 'renewed' | 'invalid' | 'unavailable'
let refreshing: { generation: number; promise: Promise<RefreshResult> } | null = null

function refreshAccess(generation: number): Promise<RefreshResult> {
    if (refreshing?.generation === generation) return refreshing.promise

    const promise = (async (): Promise<RefreshResult> => {
        try {
            // Sin body: el backend distingue web (cookie) de móvil (token en el cuerpo).
            const data = await apiRequest<{ access_token: string }>('/auth/refresh', {
                method: 'POST',
                auth: false,
            })
            if (sessionToken.generation() !== generation) return 'unavailable'
            sessionToken.renew(data.access_token)
            return 'renewed'
        } catch (error) {
            // Un 401 del refresh significa que la cookie fue revocada o expiró; el backend ya la borró.
            // 429, 500 y fallos de red no cierran la sesión: se podrá intentar de nuevo en la próxima petición.
            if (error instanceof Error && 'status' in error && error.status === 401) {
                expireSession(undefined, generation)
                return 'invalid'
            }
            return 'unavailable'
        } finally {
            if (refreshing?.generation === generation) refreshing = null
        }
    })()

    refreshing = { generation, promise }
    return promise
}

async function throwApiError(response: Response): Promise<never> {
    const responseBody = await response.text()
    let message = response.statusText || 'No se pudo completar la solicitud.'
    // El cuerpo JSON completo, para quien necesite más que el mensaje (p. ej. los errores por fila al importar).
    let data: unknown

    if (responseBody) {
        try {
            const errorData: unknown = JSON.parse(responseBody)
            data = errorData
            if (
                typeof errorData === 'object'
                && errorData !== null
                && 'message' in errorData
                && typeof errorData.message === 'string'
            ) {
                message = errorData.message
            } else {
                message = responseBody
            }
        } catch {
            message = responseBody
        }
    }

    throw Object.assign(new Error(message), { status: response.status, data })
}

// Sin respuesta en este tiempo se aborta; quien sube archivos puede pasar su propio `signal` con más margen.
const REQUEST_TIMEOUT_MS = 15_000

// La cancelación y el tiempo límite pueden llegar al pedir o al leer el cuerpo: en los dos casos se trata igual.
// Cancelada por quien llamó: se propaga tal cual para que la pueda ignorar.
function requestError(error: unknown, message: string): Error {
    if (error instanceof DOMException && error.name === 'AbortError') return error
    if (error instanceof DOMException && error.name === 'TimeoutError') {
        return new Error('El servidor tardó demasiado en responder.', { cause: error })
    }
    return new Error(message, { cause: error })
}

// Los undefined se omiten y los arrays se repiten (?estado=a&estado=b).
function toQueryString(query: object | undefined): string {
    const searchParams = new URLSearchParams()

    for (const [key, value] of Object.entries(query ?? {})) {
        if (value === undefined) continue

        if (Array.isArray(value)) {
            for (const item of value) searchParams.append(key, String(item))
        } else {
            searchParams.set(key, String(value))
        }
    }

    return searchParams.size > 0 ? `?${searchParams.toString()}` : ''
}

export interface ApiRequestInit extends Omit<RequestInit, 'body'> {
    /** Cuerpo JSON: se serializa y lleva Content-Type. */
    json?: unknown
    /** Cuerpo tal cual, p. ej. FormData (sin Content-Type: el navegador lo pone con el boundary). */
    body?: BodyInit
    /** Parámetros de la URL. */
    query?: object
    /**
     * false en login, registro, logout, refresh y recuperación, que no necesitan el access token.
     * Así un 401 de credenciales incorrectas o de una sesión ya cerrada no se confunde con un token caducado.
     */
    auth?: boolean
}

/** Petición a la API: `path` es relativo a apiUrl (p. ej. "/reportes"). Devuelve el JSON, o undefined con 202/204/205. */
export async function apiRequest<T>(path: string, init: ApiRequestInit = {}): Promise<T> {
    const response = await apiResponse(path, init)

    if ([202, 204, 205].includes(response.status)) {
        return undefined as T
    }

    try {
        return await response.json() as T
    } catch (error) {
        throw requestError(error, 'El servidor envió una respuesta inválida.')
    }
}

/**
 * Como apiRequest, pero devuelve la respuesta (ya comprobada) sin leer el cuerpo: para descargar archivos.
 * El tiempo límite cubre la respuesta y también la lectura del cuerpo.
 */
export async function apiResponse(path: string, { json, body, query, auth = true, headers, ...init }: ApiRequestInit = {}): Promise<Response> {
    const startedGeneration = sessionToken.generation()
    const initialToken = auth ? sessionToken.get() : null
    if (auth && !initialToken) {
        throw new Error('Se requiere iniciar sesión.')
    }

    const url = `${apiUrl}${path}${toQueryString(query)}`

    // Se reconstruye la petición en cada intento para que el reintento lleve el token nuevo y un timeout fresco.
    const send = async (token: string | null): Promise<Response> => {
        const requestHeaders = new Headers(headers)
        if (token) requestHeaders.set('Authorization', `Bearer ${token}`)
        if (json !== undefined) requestHeaders.set('Content-Type', 'application/json')

        try {
            return await fetch(url, {
                signal: AbortSignal.timeout(REQUEST_TIMEOUT_MS),
                ...init,
                // La cookie de refresh es HttpOnly: el navegador debe enviarla aunque JS no pueda leerla.
                credentials: 'include',
                headers: requestHeaders,
                body: json !== undefined ? JSON.stringify(json) : body,
            })
        } catch (error) {
            throw requestError(error, 'No hay conexión con el servidor.')
        }
    }

    let response = await send(initialToken)

    if (response.status === 401 && auth && initialToken && path !== '/auth/refresh'
        && sessionToken.generation() === startedGeneration) {
        const result = await refreshAccess(startedGeneration)
        // Si mientras tanto entró otra sesión, esta petición ya no representa al usuario actual: no se reintenta.
        if (sessionToken.generation() !== startedGeneration) {
            // Nada que limpiar: la nueva sesión es la válida.
        } else if (result === 'renewed') {
            const newToken = sessionToken.get()
            if (newToken && newToken !== initialToken) {
                response = await send(newToken)
                if (response.status === 401) expireSession(newToken, startedGeneration)
            } else {
                expireSession(initialToken, startedGeneration)
            }
        } else if (result === 'invalid') {
            expireSession(initialToken, startedGeneration)
        }
        // 'unavailable' conserva el token y deja que la petición original devuelva su 401.
    }

    if (!response.ok) {
        return throwApiError(response)
    }

    return response
}
