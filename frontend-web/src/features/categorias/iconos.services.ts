import { apiRequest, apiUrl } from '@/lib/http'
import type { ApiListarIconosResponse, ApiSubirIconoResponse } from '@/types/api-types'

// GET /iconos
export async function listarIconos(): Promise<ApiListarIconosResponse> {
    return apiRequest('/iconos')
}

// POST /iconos (administradores): imagen es el PNG que devuelve prepararIcono.
export async function subirIcono(nombre: string, imagen: Blob): Promise<ApiSubirIconoResponse> {
    const body = new FormData()
    body.append('nombre', nombre)
    body.append('file', imagen, 'icono.png')
    return apiRequest('/iconos', { method: 'POST', body })
}

/** URL pública de la imagen de un icono subido (GET /iconos/{clave}/imagen). */
export function urlImagenIcono(clave: string): string {
    return `${apiUrl}/iconos/${encodeURIComponent(clave)}/imagen`
}
