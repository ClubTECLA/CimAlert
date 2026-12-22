package reporte

import (
	"errors"
	"net/http"

	"github.com/ClubTECLA/cimalert/backend/internal/httperr"
)

var (
	ErrNotFound                      = errors.New("reporte not found")
	ErrIncidenteNotFound             = errors.New("incidente not found")
	ErrDependenciaNotFound           = errors.New("dependencia not found")
	ErrDependenciaInactiva           = errors.New("dependencia inactiva")
	ErrAreaIncompleta                = errors.New("area incompleta")
	ErrAreaInvalida                  = errors.New("area invalida")
	ErrCoordenadaInvalida            = errors.New("coordenada fuera de la zona permitida")
	ErrEstadoInvalido                = errors.New("estado invalido")
	ErrTransicionInvalida            = errors.New("transicion invalida")
	ErrOficialNoPermitido            = errors.New("rol no puede crear reportes oficiales")
	ErrEstadoNoPermitido             = errors.New("rol no puede cambiar el estado de reportes")
	ErrHistoricoNoPermitido          = errors.New("rol no puede marcar reportes como históricos")
	ErrTagInvalido                   = errors.New("tag no es del incidente del reporte")
	ErrDemasiadosTags                = errors.New("demasiados tags")
	ErrEliminarNoPermitido           = errors.New("usuario no puede eliminar el reporte")
	ErrReporteYaConfirmado           = errors.New("el usuario ya confirmo este reporte")
	ErrAsignarDependenciaNoPermitido = errors.New("rol no puede asignar dependencia al reporte")
	ErrDependenciaConflicto          = errors.New("dependencia actual no coincide")
	ErrDependenciaSinPermiso         = errors.New("el usuario no pertenece a la dependencia del reporte")
	// ErrReabrirSinGerentes: quitar la marca de histórico dejaría abierto un
	// reporte de una dependencia sin gerentes activos.
	ErrReabrirSinGerentes  = errors.New("la dependencia del reporte no tiene gerentes activos")
	ErrReporteModificado   = errors.New("el reporte fue modificado por otra operacion")
	ErrExportarNoPermitido = errors.New("rol no puede exportar reportes")
	ErrPeriodoInvalido     = errors.New("periodo invalido")
	ErrIncidenteInvalido   = errors.New("incidente_id fuera de rango")
	ErrDemasiadosReportes  = errors.New("demasiados reportes para exportar")
)

// ReglasHTTP dice con qué status y mensaje responde la API cada error de
// arriba. Al agregar un Err…, agrégale aquí su regla.
var ReglasHTTP = []httperr.Regla{
	{Err: ErrNotFound, Status: http.StatusNotFound, Message: "reporte no encontrado"},
	{Err: ErrTransicionInvalida, Status: http.StatusConflict, Message: "transicion no valida"},
	{Err: ErrIncidenteNotFound, Status: http.StatusNotFound, Message: "incidente no encontrado"},
	{Err: ErrAreaIncompleta, Status: http.StatusBadRequest, Message: "area incompleta"},
	{Err: ErrAreaInvalida, Status: http.StatusBadRequest, Message: "area invalida"},
	{Err: ErrCoordenadaInvalida, Status: http.StatusBadRequest, Message: "coordenada invalida"},
	{Err: ErrEstadoInvalido, Status: http.StatusBadRequest, Message: "estado invalido"},
	{Err: ErrOficialNoPermitido, Status: http.StatusForbidden, Message: "un ciudadano no puede crear reportes oficiales"},
	{Err: ErrEstadoNoPermitido, Status: http.StatusForbidden, Message: "un ciudadano no puede cambiar el estado de un reporte"},
	{Err: ErrHistoricoNoPermitido, Status: http.StatusForbidden, Message: "un ciudadano no puede marcar reportes como históricos"},
	{Err: ErrTagInvalido, Status: http.StatusBadRequest, Message: "algun tag no pertenece al tipo de incidente del reporte"},
	{Err: ErrDemasiadosTags, Status: http.StatusBadRequest, Message: "demasiados tags"},
	{Err: ErrEliminarNoPermitido, Status: http.StatusForbidden, Message: "solo un rol distinto de ciudadano puede eliminar reportes"},
	{Err: ErrReporteYaConfirmado, Status: http.StatusConflict, Message: "el usuario ya confirmo este reporte"},
	{Err: ErrDependenciaNotFound, Status: http.StatusNotFound, Message: "dependencia no encontrada"},
	{Err: ErrDependenciaInactiva, Status: http.StatusBadRequest, Message: "la dependencia indicada no está activa"},
	{Err: ErrAsignarDependenciaNoPermitido, Status: http.StatusForbidden, Message: "un ciudadano no puede asignar una dependencia al reporte"},
	{Err: ErrDependenciaConflicto, Status: http.StatusConflict, Message: "la dependencia actual del reporte no coincide con la esperada"},
	{Err: ErrDependenciaSinPermiso, Status: http.StatusForbidden, Message: "el usuario no pertenece a la dependencia del reporte"},
	{Err: ErrReabrirSinGerentes, Status: http.StatusConflict, Message: "la dependencia del reporte no tiene gerentes activos; asígnale uno o cambia la dependencia del reporte"},
	{Err: ErrReporteModificado, Status: http.StatusConflict, Message: "el reporte fue modificado por otra operacion, vuelve a leerlo e intenta de nuevo"},
	{Err: ErrExportarNoPermitido, Status: http.StatusForbidden, Message: "un ciudadano no puede exportar reportes"},
	{Err: ErrPeriodoInvalido, Status: http.StatusBadRequest, Message: "el periodo es inválido: desde no puede ser posterior a hasta"},
	{Err: ErrIncidenteInvalido, Status: http.StatusBadRequest, Message: "incidente_id inválido: fuera del rango de los ids"},
	{Err: ErrDemasiadosReportes, Status: http.StatusUnprocessableEntity, Message: "hay más de 50,000 reportes con estos filtros; acota por fecha, categoría o estado"},
}
