package dependencia

import (
	"errors"
	"net/http"

	"github.com/ClubTECLA/cimalert/backend/internal/httperr"
)

var (
	ErrDependenciaNotFound = errors.New("dependencia not found")
	ErrNombreTomado        = errors.New("dependencia name taken")
	ErrDependenciaTieneReportes = errors.New("dependencia tiene reportes asignados")
)

// ReglasHTTP dice con qué status y mensaje responde la API cada error de
// arriba. Al agregar un Err…, agrégale aquí su regla.
var ReglasHTTP = []httperr.Regla{
	{Err: ErrDependenciaNotFound, Status: http.StatusNotFound, Message: "dependencia no encontrada"},
	{Err: ErrNombreTomado, Status: http.StatusConflict, Message: "ya existe una dependencia con ese nombre"},
	{Err: ErrDependenciaTieneReportes, Status: http.StatusBadRequest, Message: "no se puede borrar una dependencia que tiene reportes asignados"},
}
