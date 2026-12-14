import type {
    ApiBuscarUsuarioResponse,
    ApiCambiarRolRequest,
    ApiCambiarRolResponse,
    ApiListarRolesResponse,
    ApiListarUsuariosResponse,
} from '@/types/api-types'
import { apiRequest } from '@/lib/http'

// GET /users (administradores)
export async function listarUsuarios(): Promise<ApiListarUsuariosResponse> {
    return apiRequest('/users')
}

// GET /roles (administradores)
export async function listarRoles(): Promise<ApiListarRolesResponse> {
    return apiRequest('/roles')
}

// GET /users/buscar?email=... (administradores)
export async function buscarUsuarioPorCorreo(email: string): Promise<ApiBuscarUsuarioResponse> {
    return apiRequest('/users/buscar', { query: { email } })
}

// PATCH /users/{userId}/rol (administradores)
export async function cambiarRolUsuario(
    userId: string,
    request: ApiCambiarRolRequest,
): Promise<ApiCambiarRolResponse> {
    return apiRequest(`/users/${encodeURIComponent(userId)}/rol`, {
        method: 'PATCH',
        json: request,
    })
}

// DELETE /auth/{userId} (administradores)
export async function eliminarUsuario(userId: string): Promise<void> {
    await apiRequest(`/auth/${encodeURIComponent(userId)}`, {
        method: 'DELETE',
    })
}