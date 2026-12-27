import type { ApiDependencia } from '@/types/api-types'
import { apiRequest } from '@/lib/http'

// GET /dependencias. Las inactivas ya no admiten reportes, pero alguno puede conservarla: se piden para mostrar su nombre.
export async function listarDependencias(): Promise<ApiDependencia[]> {
    return apiRequest('/dependencias', { query: { incluir_inactivas: true } })
}
