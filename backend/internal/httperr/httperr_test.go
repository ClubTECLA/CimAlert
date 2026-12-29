package httperr_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/ClubTECLA/cimalert/backend/internal/almacen"
	"github.com/ClubTECLA/cimalert/backend/internal/area"
	"github.com/ClubTECLA/cimalert/backend/internal/centro"
	"github.com/ClubTECLA/cimalert/backend/internal/comentario"
	"github.com/ClubTECLA/cimalert/backend/internal/httperr"
	"github.com/ClubTECLA/cimalert/backend/internal/incidente"
	"github.com/ClubTECLA/cimalert/backend/internal/multimedia"
	"github.com/ClubTECLA/cimalert/backend/internal/reporte"
	"github.com/ClubTECLA/cimalert/backend/internal/riesgo"
	"github.com/ClubTECLA/cimalert/backend/internal/usuario"
)

// tabla es la que arma el servidor: las reglas de dominio y las de transporte.
var tabla = httperr.NewTabla(reporte.ReglasHTTP, incidente.ReglasHTTP, comentario.ReglasHTTP, usuario.ReglasHTTP, multimedia.ReglasHTTP, centro.ReglasHTTP, area.ReglasHTTP, riesgo.ReglasHTTP)

func TestResolver(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantMessage string
	}{
		{"reporte no encontrado", reporte.ErrNotFound, http.StatusNotFound, "reporte no encontrado"},
		{"transición inválida", reporte.ErrTransicionInvalida, http.StatusConflict, "transicion no valida"},
		{"email registrado", usuario.ErrEmailTaken, http.StatusConflict, "el email ya está registrado"},
		{"credenciales inválidas", usuario.ErrInvalidCredentials, http.StatusUnauthorized, "credenciales invalidas"},
		{"usuario no encontrado", usuario.ErrUserNotFound, http.StatusUnauthorized, "no autenticado"},
		// Los mensajes de Google son parte del contrato (G10).
		{"token de Google inválido", usuario.ErrTokenGoogleInvalido, http.StatusUnauthorized, "token de Google inválido"},
		{"email de Google no verificado", usuario.ErrEmailGoogleNoVerificado, http.StatusUnauthorized, "email de Google no verificado"},
		{"email de Google no admitido", usuario.ErrGoogleEmailNoAdmitido, http.StatusForbidden, "este email de Google no se puede usar aquí; regístrate o inicia sesión con email y contraseña"},
		{"usuario suspendido", usuario.ErrUsuarioSuspendido, http.StatusForbidden, "usuario suspendido"},
		{"otra cuenta de Google", usuario.ErrGoogleCuentaDistinta, http.StatusConflict, "la cuenta ya está vinculada a otra cuenta de Google"},
		{"vínculo con Google no permitido", usuario.ErrGoogleVinculoNoPermitido, http.StatusConflict, "esta cuenta no puede vincularse con Google; inicia sesión con tu contraseña"},
		{"Google no configurado", usuario.ErrGoogleNoConfigurado, http.StatusServiceUnavailable, "login con Google no configurado"},
		{"Google no disponible", usuario.ErrGoogleNoDisponible, http.StatusServiceUnavailable, "login con Google no disponible"},
		{"email inválido", usuario.ErrEmailInvalido, http.StatusBadRequest, "email inválido"},
		{"usuario no encontrado por correo", usuario.ErrUsuarioNoEncontrado, http.StatusNotFound, "usuario no encontrado"},
		{"suspenderse a sí mismo", usuario.ErrSuspenderPropio, http.StatusForbidden, "no puedes suspender tu propia cuenta"},
		{"suspender al administrador principal", usuario.ErrSuspenderAdminPrincipal, http.StatusForbidden, "no se puede suspender al administrador principal"},
		{"suspender a un administrador", usuario.ErrSuspenderAdmin, http.StatusForbidden, "no se puede suspender a un administrador"},
		{"suspender al último de una dependencia", usuario.ErrUltimoDeDependencia, http.StatusConflict, "no se puede suspender al último usuario activo de su dependencia"},
		{"suspender sin ser admin", usuario.ErrSuspenderNoPermitido, http.StatusForbidden, "solo un administrador puede suspender o reactivar usuarios"},
		{"multimedia ya existe", multimedia.ErrYaExiste, http.StatusConflict, "multimedia ya existe"},
		{"multimedia no encontrada", multimedia.ErrNotFound, http.StatusNotFound, "multimedia no encontrada"},
		{"borrar multimedia sin permiso", multimedia.ErrBorrarNoPermitido, http.StatusForbidden, "solo un rol distinto de ciudadano puede borrar multimedia"},
		{"archivo inválido", multimedia.ErrArchivoInvalido, http.StatusBadRequest, "archivo invalido"},
		{"archivo muy grande", multimedia.ErrArchivoMuyGrande, http.StatusRequestEntityTooLarge, "archivo muy grande"},
		{"imagen muy grande", multimedia.ErrImagenMuyGrande, http.StatusUnprocessableEntity, "imagen muy grande"},
		{"video muy largo", multimedia.ErrVideoMuyLargo, http.StatusUnprocessableEntity, "video muy largo"},
		{"almacén no disponible", almacen.ErrNoDisponible, http.StatusServiceUnavailable, "almacenamiento no disponible, intenta más tarde"},
		{"incidente no encontrado", incidente.ErrNotFound, http.StatusNotFound, "incidente no encontrado"},
		{"incidente inválido", incidente.ErrInvalido, http.StatusBadRequest, "invalid incidente"},
		{"nombre de incidente repetido", incidente.ErrNameTaken, http.StatusConflict, "ya existe un incidente con ese nombre"},
		{"nombre de tag repetido", incidente.ErrTagNameTaken, http.StatusConflict, "el incidente ya tiene un tag con ese nombre"},
		{"área incompleta", reporte.ErrAreaIncompleta, http.StatusBadRequest, "area incompleta"},
		{"área inválida", reporte.ErrAreaInvalida, http.StatusBadRequest, "area invalida"},
		{"coordenada inválida", reporte.ErrCoordenadaInvalida, http.StatusBadRequest, "coordenada invalida"},
		{"estado inválido", reporte.ErrEstadoInvalido, http.StatusBadRequest, "estado invalido"},
		{"oficial no permitido", reporte.ErrOficialNoPermitido, http.StatusForbidden, "un ciudadano no puede crear reportes oficiales"},
		{"estado no permitido", reporte.ErrEstadoNoPermitido, http.StatusForbidden, "un ciudadano no puede cambiar el estado de un reporte"},
		{"tag inválido", reporte.ErrTagInvalido, http.StatusBadRequest, "algun tag no pertenece al tipo de incidente del reporte"},
		{"demasiados tags", reporte.ErrDemasiadosTags, http.StatusBadRequest, "demasiados tags"},
		{"eliminar no permitido", reporte.ErrEliminarNoPermitido, http.StatusForbidden, "solo un rol distinto de ciudadano puede eliminar reportes"},
		{"no autenticado", httperr.ErrNoAutenticado, http.StatusUnauthorized, "no autenticado"},
		{"token inválido", httperr.ErrTokenInvalido, http.StatusUnauthorized, "token invalido"},
		{"prohibido", httperr.ErrProhibido, http.StatusForbidden, "prohibido"},
		{"body muy grande", httperr.ErrBodyMuyGrande, http.StatusRequestEntityTooLarge, "body muy grande"},
		{"body inválido", httperr.ErrBodyInvalido, http.StatusBadRequest, "body invalido"},
		{"tipo de centro no encontrado", centro.ErrTipoCentroNotFound, http.StatusNotFound, "tipo de centro no encontrado"},
		{"nombre de tipo de centro repetido", centro.ErrNameTipoCentroTaken, http.StatusConflict, "ya existe un tipo de centro con ese nombre"},
		{"tipo de centro inválido con detalle", fmt.Errorf("%w: nombre vacío", centro.ErrTipoCentroInvalido), http.StatusBadRequest, "invalid tipo de centro: nombre vacío"},
		{"tipo de centro inexistente", centro.ErrTipoCentroInexistente, http.StatusBadRequest, "el tipo de centro indicado no existe"},
		{"área de búsqueda inválida", fmt.Errorf("%w: el anillo no está cerrado", area.ErrAreaInvalida), http.StatusBadRequest, "área inválida: el anillo no está cerrado"},

		// El orden de la tabla y errors.Is existen para esto: los servicios
		// envuelven los sentinels con contexto.
		{"envuelto", fmt.Errorf("x: %w", reporte.ErrNotFound), http.StatusNotFound, "reporte no encontrado"},
		// Las reglas sin mensaje fijo pasan el detalle del servicio tal cual.
		{"incidente inválido con detalle", fmt.Errorf("%w: radio no puede ser negativo", incidente.ErrInvalido), http.StatusBadRequest, "invalid incidente: radio no puede ser negativo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := tabla.Resolver(tt.err)
			if status != tt.wantStatus {
				t.Errorf("status = %d, quería %d", status, tt.wantStatus)
			}
			if body.Message != tt.wantMessage {
				t.Errorf("message = %q, quería %q", body.Message, tt.wantMessage)
			}
		})
	}
}

func TestResolver_ErrorDesconocido(t *testing.T) {
	status, body := tabla.Resolver(errors.New("pq: password authentication failed for user admin"))
	if status != http.StatusInternalServerError {
		t.Errorf("status = %d, quería %d", status, http.StatusInternalServerError)
	}
	if body.Message != "internal server error" {
		t.Errorf("message = %q, no debe filtrar el error original", body.Message)
	}
}

// TestResolver_TodosLosErroresDeDominio falla si a un error de
// una funcionalidad (o del almacén) le falta su regla y acaba como
// 500. La lista se mantiene a mano: al agregar un Err…, agrégalo aquí también.
func TestResolver_TodosLosErroresDeDominio(t *testing.T) {
	errs := []error{
		reporte.ErrNotFound,
		reporte.ErrIncidenteNotFound,
		comentario.ErrReporteNotFound,
		usuario.ErrEmailTaken,
		usuario.ErrInvalidCredentials,
		usuario.ErrUserNotFound,
		usuario.ErrCodigoInvalido,
		usuario.ErrTokenGoogleInvalido,
		usuario.ErrEmailGoogleNoVerificado,
		usuario.ErrGoogleEmailNoAdmitido,
		usuario.ErrUsuarioSuspendido,
		usuario.ErrGoogleCuentaDistinta,
		usuario.ErrGoogleVinculoNoPermitido,
		usuario.ErrGoogleNoConfigurado,
		usuario.ErrGoogleNoDisponible,
		usuario.ErrEmailInvalido,
		usuario.ErrUsuarioNoEncontrado,
		usuario.ErrSuspenderPropio,
		usuario.ErrSuspenderAdminPrincipal,
		usuario.ErrSuspenderAdmin,
		usuario.ErrUltimoDeDependencia,
		usuario.ErrSuspenderNoPermitido,
		usuario.ErrTerminosNoAceptados,
		usuario.ErrTerminosRequeridos,
		multimedia.ErrReporteNotFound,
		incidente.ErrNotFound,
		incidente.ErrInvalido,
		multimedia.ErrArchivoInvalido,
		multimedia.ErrArchivoMuyGrande,
		multimedia.ErrImagenMuyGrande,
		multimedia.ErrVideoMuyLargo,
		multimedia.ErrYaExiste,
		multimedia.ErrNotFound,
		multimedia.ErrBorrarNoPermitido,
		almacen.ErrNoDisponible,
		incidente.ErrNameTaken,
		incidente.ErrTagNameTaken,
		reporte.ErrAreaIncompleta,
		reporte.ErrAreaInvalida,
		reporte.ErrCoordenadaInvalida,
		reporte.ErrEstadoInvalido,
		reporte.ErrTransicionInvalida,
		reporte.ErrOficialNoPermitido,
		reporte.ErrEstadoNoPermitido,
		reporte.ErrTagInvalido,
		reporte.ErrDemasiadosTags,
		reporte.ErrEliminarNoPermitido,
		reporte.ErrExportarNoPermitido,
		reporte.ErrPeriodoInvalido,
		reporte.ErrIncidenteInvalido,
		reporte.ErrDemasiadosReportes,
		centro.ErrTipoCentroNotFound,
		centro.ErrTipoCentroInvalido,
		centro.ErrNameTipoCentroTaken,
		centro.ErrCentroInvalido,
		centro.ErrCentroNotFound,
		centro.ErrTipoCentroInexistente,
		area.ErrAreaInvalida,
		riesgo.ErrAreaInvalida,
		riesgo.ErrPeriodoInvalido,
		riesgo.ErrFormatoInvalido,
		riesgo.ErrDatasetDuplicado,
		riesgo.ErrDatasetNoEncontrado,
	}

	for _, err := range errs {
		status, _ := tabla.Resolver(err)
		// 503 es un estado buscado (almacén caído), no la caída por defecto.
		if status == http.StatusInternalServerError {
			t.Errorf("%q resuelve a 500: falta su regla en ReglasHTTP", err)
		}
	}
}
