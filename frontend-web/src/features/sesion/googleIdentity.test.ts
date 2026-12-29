import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

beforeEach(() => {
    // googleClientId se calcula al importar: cada prueba necesita su propio valor de entorno.
    vi.resetModules()
})

afterEach(() => {
    vi.unstubAllEnvs()
    vi.unstubAllGlobals()
})

function stubGoogleApi() {
    const initialize = vi.fn()
    const renderButton = vi.fn()
    vi.stubGlobal('window', {
        google: { accounts: { id: { initialize, renderButton } } },
        setTimeout: globalThis.setTimeout,
        clearTimeout: globalThis.clearTimeout,
    })
    return { initialize, renderButton }
}

describe('renderGoogleSignInButton', () => {
    it('rechaza con un mensaje claro si no hay client ID configurado', async () => {
        vi.stubEnv('VITE_GOOGLE_CLIENT_ID', '')
        const { renderGoogleSignInButton } = await import('./googleIdentity')

        await expect(renderGoogleSignInButton({
            container: {} as HTMLElement,
            onCredential: vi.fn(),
        })).rejects.toMatchObject({
            code: 'unconfigured',
            message: 'El acceso con Google no está configurado en este sitio. Usa tu correo y contraseña.',
        })
    })

    it('monta el botón del SDK y entrega el credential al callback', async () => {
        vi.stubEnv('VITE_GOOGLE_CLIENT_ID', 'web-client.apps.googleusercontent.com')
        const { initialize, renderButton } = stubGoogleApi()
        const { renderGoogleSignInButton } = await import('./googleIdentity')
        const onCredential = vi.fn()
        const container = {} as HTMLElement

        await expect(renderGoogleSignInButton({ container, onCredential })).resolves.toBeUndefined()

        const config = initialize.mock.calls[0][0] as {
            client_id: string
            callback: (response: { credential?: string }) => void
            use_fedcm_for_button: boolean
        }
        expect(config.client_id).toBe('web-client.apps.googleusercontent.com')
        expect(config.use_fedcm_for_button).toBe(true)
        expect(renderButton).toHaveBeenCalledWith(container, expect.objectContaining({
            type: 'standard',
            text: 'continue_with',
            shape: 'pill',
        }))

        config.callback({ credential: 'id-token' })
        expect(onCredential).toHaveBeenCalledWith('id-token')
    })

    it('carga el SDK una sola vez aunque se monte el botón dos veces', async () => {
        vi.stubEnv('VITE_GOOGLE_CLIENT_ID', 'web-client.apps.googleusercontent.com')
        const api = { initialize: vi.fn(), renderButton: vi.fn() }
        const win: {
            google?: { accounts: { id: typeof api } }
            setTimeout: typeof globalThis.setTimeout
            clearTimeout: typeof globalThis.clearTimeout
        } = { setTimeout: globalThis.setTimeout, clearTimeout: globalThis.clearTimeout }
        vi.stubGlobal('window', win)
        const listeners: Record<string, () => void> = {}
        const script = {
            id: '',
            src: '',
            async: false,
            isConnected: false,
            addEventListener: vi.fn((event: string, callback: () => void) => {
                listeners[event] = callback
            }),
            remove: vi.fn(),
        }
        const createElement = vi.fn(() => script)
        const appendChild = vi.fn((node: { isConnected: boolean }) => {
            node.isConnected = true
        })
        vi.stubGlobal('document', {
            getElementById: vi.fn(() => null),
            createElement,
            head: { appendChild },
        })

        const { renderGoogleSignInButton } = await import('./googleIdentity')
        const options = { container: {} as HTMLElement, onCredential: vi.fn() }
        const first = renderGoogleSignInButton(options)
        await vi.waitFor(() => expect(listeners.load).toBeDefined())
        win.google = { accounts: { id: api } }
        listeners.load()
        await expect(first).resolves.toBeUndefined()

        await expect(renderGoogleSignInButton(options)).resolves.toBeUndefined()

        expect(api.initialize).toHaveBeenCalledTimes(2)
        expect(api.renderButton).toHaveBeenCalledTimes(2)
        expect(createElement).toHaveBeenCalledOnce()
        expect(appendChild).toHaveBeenCalledOnce()
        expect(script.src).toBe('https://accounts.google.com/gsi/client')
    })

    it('rechaza y permite reintentar si el SDK tarda demasiado en cargar', async () => {
        vi.stubEnv('VITE_GOOGLE_CLIENT_ID', 'web-client.apps.googleusercontent.com')
        const timeoutCallbacks: Array<() => void> = []
        vi.stubGlobal('window', {
            setTimeout: vi.fn((callback: () => void) => {
                timeoutCallbacks.push(callback)
                return 1
            }),
            clearTimeout: vi.fn(),
        })
        const script = {
            id: '',
            src: '',
            async: false,
            isConnected: false,
            addEventListener: vi.fn(),
            remove: vi.fn(),
        }
        const getElementById = vi.fn(() => null)
        const createElement = vi.fn(() => script)
        vi.stubGlobal('document', {
            getElementById,
            createElement,
            head: { appendChild: vi.fn() },
        })

        const { renderGoogleSignInButton } = await import('./googleIdentity')
        const pending = renderGoogleSignInButton({
            container: {} as HTMLElement,
            onCredential: vi.fn(),
        })
        await vi.waitFor(() => expect(timeoutCallbacks).toHaveLength(1))
        timeoutCallbacks[0]()

        await expect(pending).rejects.toMatchObject({ code: 'unavailable' })
        expect(script.remove).toHaveBeenCalledOnce()
        expect(getElementById).toHaveBeenCalledOnce()
    })
})

describe('googleErrorCopy', () => {
    it('traduce los estados del backend y los fallos del SDK a mensajes en español', async () => {
        const { googleErrorCopy, GoogleIdentityError } = await import('./googleIdentity')

        expect(googleErrorCopy(Object.assign(new Error(), { status: 401 })).title).toBe('Cuenta no válida')
        expect(googleErrorCopy(Object.assign(new Error(), { status: 403 })).message).toContain('no se puede usar aquí')
        expect(googleErrorCopy(Object.assign(new Error(), { status: 409 })).title).toBe('Cuenta vinculada')
        expect(googleErrorCopy(Object.assign(new Error(), { status: 429 })).message).toContain('Demasiados intentos')
        expect(googleErrorCopy(Object.assign(new Error(), { status: 503 })).message).toContain('no está disponible')

        const unconfigured = googleErrorCopy(new GoogleIdentityError('unconfigured', 'Sin configurar'))
        expect(unconfigured).toEqual({ title: 'Google no disponible', message: 'Sin configurar', color: 'yellow' })
    })

    it('a un ciudadano o a una cuenta que habría que crear les dice que no tienen acceso al panel', async () => {
        const { googleErrorCopy, CiudadanoSinAccesoError } = await import('./googleIdentity')

        const ciudadano = googleErrorCopy(new CiudadanoSinAccesoError())
        expect(ciudadano.title).toBe('Sin acceso al panel')
        expect(ciudadano.message).toContain('usa la app CimAlert')
        expect(googleErrorCopy(Object.assign(new Error(), { status: 428 }))).toEqual(ciudadano)
    })
})
