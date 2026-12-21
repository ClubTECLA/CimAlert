package dependencia

import (
	"errors"
	"net/http"

	"github.com/ClubTECLA/cimalert/backend/internal/httperr"
)

var (
	ErrDependenciaNotFound      = errors.New("dependencia not found")
	ErrNombreTomado             = errors.New("dependencia name taken")
	ErrNombreInvalido           = errors.New("dependencia name invalid")
	ErrDependenciaTieneReportes = errors.New("dependencia tiene reportes asignados")
	ErrDependenciaTieneUsuarios = errors.New("dependencia tiene usuarios ligados")
	ErrDependenciaSinUsuarios   = errors.New("dependencia sin usuarios ligados")
)

// ReglasHTTP dice con qué status y mensaje responde la API cada error de
// arriba. Al agregar un Err…, agrégale aquí su regla.
var ReglasHTTP = []httperr.Regla{
	{Err: ErrDependenciaNotFound, Status: http.StatusNotFound, Message: "dependencia no encontrada"},
	{Err: ErrNombreTomado, Status: http.StatusConflict, Message: "ya existe una dependencia con ese nombre"},
	{Err: ErrNombreInvalido, Status: http.StatusBadRequest, Message: "nombre de dependencia inválido"},
	{Err: ErrDependenciaTieneReportes, Status: http.StatusBadRequest, Message: "no se puede borrar una dependencia que tiene reportes asignados"},
	{Err: ErrDependenciaTieneUsuarios, Status: http.StatusBadRequest, Message: "no se puede desactivar ni borrar una dependencia que tiene usuarios ligados"},
	{Err: ErrDependenciaSinUsuarios, Status: http.StatusBadRequest, Message: "no se puede asignar un reporte a una dependencia sin usuarios ligados"},
}
