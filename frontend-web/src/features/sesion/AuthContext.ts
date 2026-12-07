import { createContext } from 'react'
import type { SessionUser } from '@/types/api-types'

// El contexto solo declara el contrato; AuthProvider lo conecta con el cliente de la API.
export interface AuthContextType {
    user: SessionUser | null
    isAuthenticated: boolean
    isLoading: boolean
    login: (email: string, password: string, rememberMe?: boolean) => Promise<void>
    loginWithGoogle: (idToken: string, rememberMe?: boolean,  acepta_terminos?: boolean) => Promise<void>
    register: (email: string, username: string, password: string, aceptaTerminos: boolean,rememberMe?: boolean) => Promise<void>
    logout: () => Promise<void>
}

export const AuthContext = createContext<AuthContextType | undefined>(undefined)
