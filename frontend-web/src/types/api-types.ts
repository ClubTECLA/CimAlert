import type { components, operations } from '@cimalert/shared'

// Shared API schemas
export type ApiComentario = components['schemas']['comentario']
export type ApiCrearComentarioRequest = components['schemas']['crear_comentario_request']
export type ApiReporte = components['schemas']['reporte']
// shortcut: created_at aún no está en reporte_resumen; quitar el añadido cuando el backend lo incluya en el contrato.
export type ApiReporteResumen = components['schemas']['reporte_resumen'] & { created_at?: string }
export type ApiEstadoReporte = components['schemas']['estado_reporte']
export type ApiDependencia = components['schemas']['dependencia']
export type ApiMultimedia = components['schemas']['multimedia']
export type ApiTag = components['schemas']['tag']
export type ApiTagCatalogo = components['schemas']['tag_catalogo']
export type ApiCrearTagRequest = components['schemas']['crear_tag_request']
export type ApiLocation = components['schemas']['location']
export type ApiCrearReporteRequest = components['schemas']['crear_reporte_request']
export type ApiRegisterRequest = components['schemas']['register_request']
export type ApiLoginRequest = components['schemas']['login_request']
export type ApiAuthResponse = components['schemas']['auth_response']
export type ApiUsuario = components['schemas']['usuario']
export type ApiUsuarioMeResponse = components['schemas']['usuario_me_response']
export type ApiIncidente = components['schemas']['incidente']
export type ApiCrearIncidenteRequest = components['schemas']['crear_incidente_request']
export type ApiActualizarIncidenteRequest = components['schemas']['actualizar_incidente_request']
export type ApiIcono = components['schemas']['icono']
export type ApiCentro = components['schemas']['centro']
export type ApiTipoCentro = components['schemas']['tipos_centro']
export type ApiCrearCentroRequest = components['schemas']['crear_centro_request']
export type ApiActualizarCentroRequest = components['schemas']['actualizar_centro_request']
export type ApiPoligono = components['schemas']['poligono']
export type ApiBuscarAreaRequest = components['schemas']['buscar_area_request']
export type ApiBuscarAreaResponse = components['schemas']['buscar_area_response']
/** Contrato propuesto para GET /estadisticas, pendiente de publicar en shared/openapi. */
export type ApiEstadisticasPublicas = {
    reportes_activos: number
    usuarios_activos: number
}

// Report endpoint query, path, and response types
export type ApiListarReportesQuery = operations['listarReportes']['parameters']['query']
export type ApiListarReportesResponse =
    operations['listarReportes']['responses'][200]['content']['application/json']
export type ApiListarReportesCercanosQuery =
    operations['listarReportesCercanos']['parameters']['query']
export type ApiListarReportesCercanosResponse =
    operations['listarReportesCercanos']['responses'][200]['content']['application/json']
export type ApiExportarReportesQuery = NonNullable<operations['exportarReportes']['parameters']['query']>
export type ApiCrearReporteResponse =
    operations['crearReporte']['responses'][201]['content']['application/json']
export type ApiObtenerReporteParams = operations['obtenerReporte']['parameters']['path']
export type ApiObtenerReporteResponse =
    operations['obtenerReporte']['responses'][200]['content']['application/json']
export type ApiAgregarAvistamientoParams =
    operations['agregarAvistamiento']['parameters']['path']
export type ApiAgregarAvistamientoResponse =
    operations['agregarAvistamiento']['responses'][200]['content']['application/json']
export type ApiCrearComentarioParams =
    operations['crearComentario']['parameters']['path']
export type ApiCrearComentarioResponse =
    operations['crearComentario']['responses'][201]['content']['application/json']
export type ApiSubirMultimediaResponse =
    operations['subirMultimedia']['responses'][201]['content']['application/json']

// Authentication endpoint request and response types
export type LoginResponse = operations['login']['responses'][200]['content']['application/json']
export type RegisterResponse = operations['register']['responses'][201]['content']['application/json']
export type GoogleLoginResponse = operations['loginGoogle']['responses'][200]['content']['application/json']
export type RefreshResponse = operations['refresh']['responses'][200]['content']['application/json']
export type MeResponse = operations['me']['responses'][200]['content']['application/json']
export type ApiRecoveryRequest =
    operations['solicitarRecuperacion']['requestBody']['content']['application/json']
export type ApiVerifyRecoveryRequest =
    operations['verificarRecuperacion']['requestBody']['content']['application/json']
export type ApiVerifyRecoveryResponse =
    operations['verificarRecuperacion']['responses'][200]['content']['application/json']
export type ApiResetPasswordRequest =
    operations['restablecerContrasena']['requestBody']['content']['application/json']
export type AuthResponse = LoginResponse | RegisterResponse | GoogleLoginResponse
export type AuthEndpoint = 'login' | 'register' | 'google'
// La operación generada de /auth/google se llama loginGoogle; la ruta y el resto usan el mismo nombre.
type AuthOperation<T extends AuthEndpoint> = T extends 'google' ? 'loginGoogle' : T
export type AuthRequest<T extends AuthEndpoint> =
    operations[AuthOperation<T>]['requestBody']['content']['application/json']
export type AuthResponseFor<T extends AuthEndpoint> =
    T extends 'google' ? GoogleLoginResponse : T extends 'login' ? LoginResponse : RegisterResponse
/** Usuario de la sesión: lo que devuelve GET /auth/me (id, email, username y rol_name). */
export type SessionUser = MeResponse
export type ApiErrorResponse = components['schemas']['error_response']

export type ApiLoginResponse = LoginResponse
export type ApiRegisterResponse = RegisterResponse
export type ApiMeResponse = MeResponse
export type ApiLogoutResponse = operations['logout']['responses'][204]

// Incident endpoint query, path, and response types
export type ApiListarIncidentesQuery =
    operations['listarIncidentes']['parameters']['query']
export type ApiListarIncidentesResponse =
    operations['listarIncidentes']['responses'][200]['content']['application/json']
export type ApiListarUsuariosResponse =
    operations['listarUsuarios']['responses'][200]['content']['application/json']
export type ApiBuscarUsuarioResponse =
    operations['buscarUsuarioPorCorreo']['responses'][200]['content']['application/json']
export type ApiCambiarRolRequest =
    operations['cambiarRolUsuario']['requestBody']['content']['application/json']
export type ApiCambiarRolResponse =
    operations['cambiarRolUsuario']['responses'][200]['content']['application/json']
export type ApiListarRolesResponse =
    operations['listarRoles']['responses'][200]['content']['application/json']
export type ApiCrearIncidenteResponse =
    operations['crearIncidente']['responses'][201]['content']['application/json']
export type ApiActualizarIncidenteResponse =
    operations['actualizarIncidente']['responses'][200]['content']['application/json']
export type ApiObtenerIncidenteParams =
    operations['obtenerIncidente']['parameters']['path']
export type ApiObtenerIncidenteResponse =
    operations['obtenerIncidente']['responses'][200]['content']['application/json']
export type ApiListarIconosResponse =
    operations['listarIconos']['responses'][200]['content']['application/json']
export type ApiSubirIconoResponse =
    operations['subirIcono']['responses'][201]['content']['application/json']
export type ApiAgregarTagsParams = operations['agregarTags']['parameters']['path']
export type ApiAgregarTagsRequest =
    operations['agregarTags']['requestBody']['content']['application/json']
export type ApiAgregarTagsResponse =
    operations['agregarTags']['responses'][201]['content']['application/json']

// Formato de los archivos que se descargan (reportes y riesgo)
export type ApiFormatoExportacion = components['schemas']['formato_exportacion']

// Riesgo e histórico: mapa de calor, zonas, colonias y conteo por categoría (solo reportes históricos)
export type ApiNivelRiesgo = components['schemas']['nivel_riesgo']
export type ApiCeldaCalor = components['schemas']['celda_calor']
export type ApiMapaCalor = components['schemas']['mapa_calor']
export type ApiZonaRiesgo = components['schemas']['zona_riesgo']
export type ApiColoniaRiesgo = components['schemas']['colonia_riesgo']
export type ApiConteoCategoria = components['schemas']['conteo_categoria']
export type ApiResumenRiesgo = components['schemas']['resumen_riesgo']
export type ApiObtenerMapaCalorQuery = operations['obtenerMapaCalor']['parameters']['query']
export type ApiObtenerResumenRiesgoQuery = NonNullable<operations['obtenerResumenRiesgo']['parameters']['query']>

// Datasets históricos importados y exportación del riesgo
export type ApiDatasetHistorico = components['schemas']['dataset_historico']
export type ApiErrorImportacion = components['schemas']['error_importacion']
export type ApiErrorFilaImportacion = components['schemas']['error_fila_importacion']
export type ApiExportarRiesgoQuery = NonNullable<operations['exportarRiesgo']['parameters']['query']>

// Roles
export type ApiRol = components['schemas']['rol']
export type ApiCrearRolRequest = components['schemas']['crear_rol_request']