import { useCallback, useEffect, useRef, useState } from 'react'
import type { ReactNode } from 'react'
import type {
    AuthEndpoint,
    AuthRequest,
    AuthResponseFor,
    RefreshResponse,
    SessionUser,
} from '@/types/api-types'
import { apiRequest, onSessionExpired, sessionToken } from '@/lib/http'
import { useSysMessage } from '@/components/ui/SysMessageContext'
import { AuthContext } from './AuthContext.ts'
import { CiudadanoSinAccesoError } from './googleIdentity'

/**
 * Sesión del usuario: restaura la sesión al recargar y expone login, Google, registro y logout. El access token se guarda
 * solo en memoria (lib/http.ts); la persistencia la hace el backend con una cookie HttpOnly de refresh token.
 * El usuario siempre sale de GET /auth/me (también tras login y registro), que es el único que trae el rol.
 */
export function AuthProvider({ children }: { children: ReactNode }) {
    const { showMessage } = useSysMessage()
    const [user, setUser] = useState<SessionUser | null>(null)
    // Al recargar no se puede saber si hay cookie: siempre se intenta renovar antes de mostrar la app.
    const [isLoading, setIsLoading] = useState(true)
    const restoredRef = useRef(false)

    const loadUser = useCallback(async (soloPersonal = false): Promise<void> => {
        if (!sessionToken.get()) return
        // La generación identifica la sesión aunque el access token rote durante el /auth/me.
        const generation = sessionToken.generation()

        try {
            const currentUser = await apiRequest<SessionUser>('/auth/me')
            if (soloPersonal && currentUser.rol_name === 'ciudadano') throw new CiudadanoSinAccesoError()
            // Si mientras tanto se cerró o entró otra sesión, la respuesta ya no es de este usuario.
            if (sessionToken.generation() === generation) setUser(currentUser)
        } finally {
            setIsLoading(false)
        }
    }, [])

    const restoreSession = useCallback(async (): Promise<void> => {
        // La interfaz ya es interactiva mientras se restaura: si un login/Google abre sesión antes de que
        // responda el refresh, esa sesión es la vigente y la restauración vieja debe descartarse.
        const restoreGeneration = sessionToken.generation()
        try {
            // Sin body: en web el refresh viaja en la cookie HttpOnly. Un 401 aquí es "no hay sesión",
            // no una expiración que deba avisarse (el usuario aún no vio la app).
            const data = await apiRequest<RefreshResponse>('/auth/refresh', { method: 'POST', auth: false })
            if (sessionToken.generation() !== restoreGeneration) return
            sessionToken.set(data.access_token)
            await loadUser()
        } catch (error) {
            const status = error instanceof Error && 'status' in error ? error.status : undefined
            if (status !== 401) console.error('Failed to restore session:', error)
        } finally {
            setIsLoading(false)
        }
    }, [loadUser])

    useEffect(() => {
        if (restoredRef.current) return
        restoredRef.current = true
        void restoreSession()
    }, [restoreSession])

    useEffect(() => onSessionExpired(() => {
        setUser(null)
        showMessage('Tu sesión expiró. Vuelve a iniciar sesión para seguir.', { color: 'yellow', type: 'float', title: 'Sesión' })
    }), [showMessage])

    const authenticate = async <T extends AuthEndpoint>(endpoint: T, body: AuthRequest<T>, rememberMe = false, soloPersonal = false) => {
        setUser(null)
        const data = await apiRequest<AuthResponseFor<T>>(`/auth/${endpoint}`, {
            method: 'POST',
            json: { ...body, remember_me: rememberMe, client: 'web' },
            auth: false,
        })
        sessionToken.set(data.access_token)
        const attemptGeneration = sessionToken.generation()
        try {
            await loadUser(soloPersonal)
        } catch (error) {
            // Solo limpiamos si esta sigue siendo la sesión vigente: otro formulario pudo entrar mientras
            // esperaba el /auth/me, y revocar su cookie sería un efecto colateral.
            if (sessionToken.generation() !== attemptGeneration) throw error
            // El backend ya abrió la sesión con cookie: revocarla evita que al recargar vuelva una sesión
            // que el usuario no vio abrirse. El 204 llega aunque no haya usuario cargado.
            try {
                await apiRequest('/auth/logout', { method: 'POST', auth: false })
            } catch (logoutError) {
                console.error('Logout after failed login load:', logoutError)
                showMessage('No se pudo cerrar la sesión en el servidor; puede seguir activa.', {
                    type: 'float', color: 'yellow', title: 'Sesión',
                })
            }
            sessionToken.clear()
            throw error
        }
    }

    const login = (email: string, password: string, rememberMe = false) =>
        authenticate('login', { email, password }, rememberMe)

    /** El id_token lo obtiene el web con Google Identity Services; la sesión se abre igual que en login. */
    const loginWithGoogle = (idToken: string, rememberMe = false) =>
        authenticate('google', { id_token: idToken }, rememberMe, true)

    const register = (email: string, username: string, password: string, aceptaTerminos: boolean, rememberMe = false) =>
        authenticate('register', { email, username, password, acepta_terminos: aceptaTerminos }, rememberMe)

    /**
     * Cierra la sesión en el backend (revoca la cookie) y solo entonces borra el token en memoria.
     * Si falla la petición se propaga: borrar el estado local dejaría la cookie válida y al recargar volvería la sesión.
     */
    const logout = async () => {
        // auth:false porque el access token no hace falta: el backend identifica la sesión por la cookie.
        await apiRequest('/auth/logout', { method: 'POST', auth: false })
        sessionToken.clear()
        setUser(null)
    }

    return (
        <AuthContext.Provider value={{ user, isAuthenticated: !!user, isLoading, login, loginWithGoogle, register, logout }}>
            {children}
        </AuthContext.Provider>
    )
}
