import type {
    ApiCrearComentarioResponse,
    ApiCrearReporteRequest,
    ApiCrearReporteResponse,
    ApiListarReportesResponse,
    ApiListarReportesQuery,
    ApiListarReportesCercanosQuery,
    ApiListarReportesCercanosResponse,
    ApiAgregarAvistamientoResponse,
    ApiEstadoReporte,
    ApiExportarReportesQuery,
    ApiFormatoExportacion,
    ApiObtenerReporteResponse,
    ApiReporte,
    ApiSubirMultimediaResponse,
} from '@/types/api-types'
import type { ArchivoExportado } from '@/components/ui/ExportarMenu'
import { nombreDeArchivo } from '@/features/riesgo/datasets'
import { apiRequest, apiResponse } from '@/lib/http'

// El id va codificado: un valor con "/" o "?" no debe poder cambiar la ruta de la petición.
const reportePath = (reporteId: string) => `/reportes/${encodeURIComponent(reporteId)}`

// Una foto de 3 MiB en una conexión lenta tarda más que el límite general de lib/http.
const UPLOAD_TIMEOUT_MS = 60_000

// GET /reportes (todos los no históricos, en cualquier estado)
export async function listarReportes(query?: ApiListarReportesQuery): Promise<ApiListarReportesResponse> {
    return apiRequest('/reportes', { query })
}

// GET /reportes/cercanos
export async function listarReportesCercanos(
    query: ApiListarReportesCercanosQuery,
): Promise<ApiListarReportesCercanosResponse> {
    return apiRequest('/reportes/cercanos', { query })
}

// GET /reportes/exportar: los reportes del filtro en CSV o XLSX (cualquier rol menos ciudadano), con el nombre que pone el backend.
export async function exportarReportes(
    formato: ApiFormatoExportacion,
    query?: Omit<ApiExportarReportesQuery, 'formato'>,
): Promise<ArchivoExportado> {
    const response = await apiResponse('/reportes/exportar', { query: { ...query, formato } })
    return {
        nombre: nombreDeArchivo(response.headers.get('Content-Disposition'), `reportes.${formato}`),
        contenido: await response.blob(),
    }
}

// GET /reportes/{reporteId}: detalle con comentarios, etiquetas, ubicaciones y multimedia
export async function obtenerReporte(reporteId: string): Promise<ApiObtenerReporteResponse> {
    return apiRequest(reportePath(reporteId))
}

// POST /reportes. Con es_oficial: true, el backend responde 403 si quien lo crea es ciudadano.
export async function crearReporte(
    body: ApiCrearReporteRequest,
): Promise<ApiCrearReporteResponse> {
    return apiRequest('/reportes', { method: 'POST', json: body })
}

// PATCH /reportes/{reporteId}/estado (cualquier rol menos ciudadano)
export async function cambiarEstadoReporte(
    reporteId: string,
    estado: ApiEstadoReporte,
): Promise<ApiReporte> {
    return apiRequest(`${reportePath(reporteId)}/estado`, { method: 'PATCH', json: { estado } })
}

// PATCH /reportes/{reporteId}/dependencia (cualquier rol menos ciudadano): asigna una dependencia, o la quita con null.
// `visto` es el reporte que se mostraba al pedirlo: si otra persona lo cambió mientras tanto (la dependencia, el estado o
// el histórico), el backend responde 409.
export async function asignarDependenciaReporte(
    reporteId: string,
    dependenciaId: string | null,
    visto: Pick<ApiReporte, 'dependencia_id' | 'updated_at'>,
): Promise<ApiReporte> {
    return apiRequest(`${reportePath(reporteId)}/dependencia`, {
        method: 'PATCH',
        json: {
            dependencia_id: dependenciaId,
            dependencia_id_esperada: visto.dependencia_id,
            updated_at_esperado: visto.updated_at,
        },
    })
}

// PUT /reportes/{reporteId}/historico (marcar) y DELETE (desmarcar), cualquier rol menos ciudadano.
// Un reporte histórico sale de Incidentes y pasa a contar para el riesgo.
export async function cambiarHistoricoReporte(reporteId: string, esHistorico: boolean): Promise<ApiReporte> {
    return apiRequest(`${reportePath(reporteId)}/historico`, { method: esHistorico ? 'PUT' : 'DELETE' })
}

// PUT /reportes/{reporteId}/tags: reemplaza las etiquetas que el usuario confirmó; deben ser del catálogo de su categoría.
export async function actualizarTagsReporte(reporteId: string, tagIds: number[]): Promise<ApiReporte> {
    return apiRequest(`${reportePath(reporteId)}/tags`, { method: 'PUT', json: { tag_ids: tagIds } })
}

// POST /reportes/{reporteId}/comentarios
export async function crearComentario(
    reporteId: string,
    comentario: string,
): Promise<ApiCrearComentarioResponse> {
    return apiRequest(`${reportePath(reporteId)}/comentarios`, { method: 'POST', json: { comentario } })
}

// PATCH /reportes/{reporteId}/avistamientos
export async function agregarAvistamiento(reporteId: string): Promise<ApiAgregarAvistamientoResponse> {
    return apiRequest(`${reportePath(reporteId)}/avistamientos`, { method: 'PATCH' })
}

// POST /reportes/{reporteId}/multimedia: la foto o el video del reporte. Lo puede subir
// su creador, o cualquier rol oficial (no ciudadano). Un solo archivo por usuario por reporte.
// El backend distingue el tipo por el contenido, no por el nombre.
export async function subirMultimedia(
    reporteId: string,
    file: Blob,
): Promise<ApiSubirMultimediaResponse> {
    const formData = new FormData()
    formData.append('file', file, file.type === 'video/mp4' ? 'video.mp4' : 'foto.jpg')

    return apiRequest(`${reportePath(reporteId)}/multimedia`, {
        method: 'POST',
        body: formData,
        signal: AbortSignal.timeout(UPLOAD_TIMEOUT_MS),
    })
}

// DELETE /reportes/{reporteId}/multimedia/{multimediaId}: borra la foto o el video del reporte.
// Lo puede borrar cualquier rol menos ciudadano. Responde 204 cuando el archivo ya no se sirve.
export async function borrarMultimedia(
    reporteId: string,
    multimediaId: number,
): Promise<void> {
    return apiRequest(`${reportePath(reporteId)}/multimedia/${encodeURIComponent(String(multimediaId))}`, {
        method: 'DELETE',
    })
}
