import type {
    ApiDatasetHistorico,
    ApiExportarRiesgoQuery,
    ApiMapaCalor,
    ApiObtenerMapaCalorQuery,
    ApiObtenerResumenRiesgoQuery,
    ApiResumenRiesgo,
} from '@/types/api-types'
import { apiRequest, apiResponse } from '@/lib/http'
import { nombreDeArchivo } from './datasets'

// Mismo límite que lib/http: un signal propio (para cancelar al mover el mapa) reemplaza el suyo, así que se combinan.
const REQUEST_TIMEOUT_MS = 15_000

// Sin signal no se pasa la opción: un `signal: undefined` también quitaría el tiempo límite de apiRequest.
const signalOption = (signal?: AbortSignal) =>
    signal ? { signal: AbortSignal.any([signal, AbortSignal.timeout(REQUEST_TIMEOUT_MS)]) } : {}

// GET /riesgo/mapa-calor: peso de los reportes históricos del área visible, en celdas según el zoom.
export async function obtenerMapaCalor(query: ApiObtenerMapaCalorQuery, signal?: AbortSignal): Promise<ApiMapaCalor> {
    return apiRequest('/riesgo/mapa-calor', { query, ...signalOption(signal) })
}

// GET /riesgo/resumen: zonas, colonias y conteo por categoría de toda la ciudad.
export async function obtenerResumenRiesgo(query?: ApiObtenerResumenRiesgoQuery, signal?: AbortSignal): Promise<ApiResumenRiesgo> {
    return apiRequest('/riesgo/resumen', { query, ...signalOption(signal) })
}

// Importar 50 000 filas tarda unos segundos en el backend, más la subida: más margen que los 15 s de lib/http.
const IMPORT_TIMEOUT_MS = 60_000

// GET /riesgo/datasets: los archivos importados (sha256) con cuántos reportes quedan de cada uno.
export async function listarDatasets(signal?: AbortSignal): Promise<ApiDatasetHistorico[]> {
    return apiRequest('/riesgo/datasets', signalOption(signal))
}

// POST /riesgo/datasets: cada fila del archivo se guarda como un reporte histórico. Si alguna es inválida no guarda
// nada y lanza un error con status 422 y data = ErrorImportacion (ver datasets.resultadoDeError).
export async function importarDataset(archivo: File): Promise<ApiDatasetHistorico> {
    const body = new FormData()
    body.append('file', archivo)
    return apiRequest('/riesgo/datasets', { method: 'POST', body, signal: AbortSignal.timeout(IMPORT_TIMEOUT_MS) })
}

// DELETE /riesgo/datasets/{sha256}: borra todos los reportes que se importaron de ese archivo.
export async function eliminarDataset(sha256: string): Promise<void> {
    return apiRequest(`/riesgo/datasets/${encodeURIComponent(sha256)}`, { method: 'DELETE' })
}

export type FormatoExportacion = NonNullable<ApiExportarRiesgoQuery['formato']>

export interface ArchivoExportado {
    nombre: string
    contenido: Blob
}

// GET /riesgo/exportar: los reportes históricos en CSV o XLSX, con el nombre que pone el backend.
export async function exportarRiesgo(formato: FormatoExportacion, query?: Omit<ApiExportarRiesgoQuery, 'formato'>): Promise<ArchivoExportado> {
    const response = await apiResponse('/riesgo/exportar', { query: { ...query, formato } })
    return {
        nombre: nombreDeArchivo(response.headers.get('Content-Disposition'), `riesgo-historico.${formato}`),
        contenido: await response.blob(),
    }
}
