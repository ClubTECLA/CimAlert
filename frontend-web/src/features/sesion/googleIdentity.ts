// Google Identity Services: carga el SDK una sola vez, monta el botón oficial y entrega el ID token a /auth/google.
// El client ID es público (se compila en el bundle); la validación real la hace el backend contra GOOGLE_CLIENT_IDS.

/** Client ID web compilado en el bundle. Vacío: el formulario avisa de que Google no está configurado. */
export const googleClientId = import.meta.env.VITE_GOOGLE_CLIENT_ID?.trim() ?? ''

export type GoogleIdentityErrorCode = 'unconfigured' | 'unavailable'

export class GoogleIdentityError extends Error {
    readonly code: GoogleIdentityErrorCode

    constructor(code: GoogleIdentityErrorCode, message: string) {
        super(message)
        this.name = 'GoogleIdentityError'
        this.code = code
    }
}

export type GoogleSignInCopy = {
    title: string
    message: string
    color: 'red' | 'yellow'
}

export class CiudadanoSinAccesoError extends Error {
    constructor() {
        super('Los ciudadanos no tienen acceso al panel')
        this.name = 'CiudadanoSinAccesoError'
    }
}

const sinAccesoAlPanel: GoogleSignInCopy = {
    title: 'Sin acceso al panel',
    message: 'Si eres ciudadano, usa la app CimAlert para reportar incidentes.',
    color: 'red',
}

/** Traduce fallos del SDK y del backend a copy propia, sin exponer detalles técnicos. */
export function googleErrorCopy(error: unknown): GoogleSignInCopy {
    if (error instanceof GoogleIdentityError) {
        return {
            title: 'Google no disponible',
            message: error.message,
            color: error.code === 'unavailable' ? 'red' : 'yellow',
        }
    }

    if (error instanceof CiudadanoSinAccesoError) return sinAccesoAlPanel

    const status = error instanceof Error && 'status' in error ? error.status : undefined

    switch (status) {
        case 401:
            return {
                title: 'Cuenta no válida',
                message: 'No se pudo verificar tu cuenta de Google. Comprueba que tu correo esté verificado o usa tu contraseña.',
                color: 'red',
            }
        case 403:
            return {
                title: 'Correo no permitido',
                message: 'Este correo de Google no se puede usar aquí. Inicia sesión con tu correo y contraseña.',
                color: 'red',
            }
        case 428:
            return sinAccesoAlPanel
        case 409:
            return {
                title: 'Cuenta vinculada',
                message: 'Esta cuenta ya está vinculada a otra cuenta de Google. Usa tu correo y contraseña.',
                color: 'red',
            }
        case 429:
            return {
                title: 'Sin intentos',
                message: 'Demasiados intentos. Espera un momento antes de volver a intentarlo.',
                color: 'yellow',
            }
        case 503:
            return {
                title: 'Google no disponible',
                message: 'El acceso con Google no está disponible en este momento. Usa tu correo y contraseña.',
                color: 'yellow',
            }
        default:
            return {
                title: 'Error al iniciar sesión',
                message: error instanceof Error && error.message
                    ? error.message
                    : 'No se pudo iniciar sesión con Google. Inténtalo de nuevo.',
                color: 'red',
            }
    }
}

// Tipos mínimos del SDK: no añadimos dependencias ni librerías de tipos para un único botón.
type GoogleCredentialResponse = { credential?: string }

type GoogleIdConfiguration = {
    client_id: string
    callback: (response: GoogleCredentialResponse) => void
    use_fedcm_for_button?: boolean
}

type GsiButtonConfiguration = {
    type: 'standard' | 'icon'
    theme?: 'outline' | 'filled_blue' | 'filled_black'
    size?: 'large' | 'medium' | 'small'
    shape?: 'pill' | 'rectangular' | 'circle' | 'square'
    text?: 'signin_with' | 'signup_with' | 'continue_with' | 'signin'
    width?: number
    logo_alignment?: 'left' | 'center'
}

type GoogleIdApi = {
    initialize: (configuration: GoogleIdConfiguration) => void
    renderButton: (parent: HTMLElement, options: GsiButtonConfiguration) => void
}

declare global {
    interface Window {
        google?: { accounts?: { id?: GoogleIdApi } }
    }
}

const scriptId = 'google-identity-services'
const scriptSrc = 'https://accounts.google.com/gsi/client'
// Sin este límite, un script bloqueado dejaría el formulario deshabilitado para siempre.
const scriptTimeoutMs = 15_000

let loadingScript: Promise<GoogleIdApi> | null = null

function googleIdApi(): GoogleIdApi | undefined {
    return window.google?.accounts?.id
}

function loadGoogleIdentity(): Promise<GoogleIdApi> {
    const ready = googleIdApi()
    if (ready) return Promise.resolve(ready)
    if (loadingScript) return loadingScript

    loadingScript = new Promise<GoogleIdApi>((resolve, reject) => {
        let script = document.getElementById(scriptId) as HTMLScriptElement | null
        if (!script) {
            script = document.createElement('script')
            script.id = scriptId
            script.src = scriptSrc
            script.async = true
        }
        const currentScript = script
        const deadline: { id?: number } = {}

        const fail = (message: string) => {
            if (deadline.id !== undefined) window.clearTimeout(deadline.id)
            // Si el script falló (bloqueo de red, CSP…), quitamos la etiqueta para poder reintentar.
            currentScript.remove()
            loadingScript = null
            reject(new GoogleIdentityError('unavailable', message))
        }

        currentScript.addEventListener('load', () => {
            const api = googleIdApi()
            if (api) {
                if (deadline.id !== undefined) window.clearTimeout(deadline.id)
                resolve(api)
            } else {
                fail('No se pudo cargar el acceso con Google. Inténtalo de nuevo.')
            }
        }, { once: true })
        currentScript.addEventListener('error', () => fail('No se pudo cargar el acceso con Google. Revisa tu conexión e inténtalo de nuevo.'), { once: true })
        deadline.id = window.setTimeout(() => fail('No se pudo cargar el acceso con Google. Revisa tu conexión e inténtalo de nuevo.'), scriptTimeoutMs)

        if (!currentScript.isConnected) document.head.appendChild(currentScript)
    })

    return loadingScript
}

export type GoogleSignInButtonOptions = {
    container: HTMLElement
    onCredential: (idToken: string) => void
}

/**
 * Monta el botón oficial de Google en `container`. A diferencia de One Tap (`prompt()`), este botón funciona
 * aunque el usuario no tenga una sesión activa de Google: el SDK abre el selector de cuenta en un popup.
 * initialize() solo se llama una vez por carga del SDK; el callback de Google entrega el ID token.
 */
export function renderGoogleSignInButton({ container, onCredential }: GoogleSignInButtonOptions): Promise<void> {
    if (!googleClientId) {
        return Promise.reject(new GoogleIdentityError(
            'unconfigured',
            'El acceso con Google no está configurado en este sitio. Usa tu correo y contraseña.',
        ))
    }

    return loadGoogleIdentity().then((id) => {
        id.initialize({
            client_id: googleClientId,
            callback: (response) => {
                if (response?.credential) onCredential(response.credential)
            },
            use_fedcm_for_button: true,
        })
        id.renderButton(container, {
            type: 'standard',
            theme: 'outline',
            size: 'large',
            shape: 'pill',
            text: 'continue_with',
            width: 300,
            logo_alignment: 'center',
        })
    })
}
