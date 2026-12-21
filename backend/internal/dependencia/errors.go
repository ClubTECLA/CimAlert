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
	ErrUsuarioNotFound          = errors.New("usuario not found")
	ErrUsuarioYaTieneDependencia = errors.New("usuario ya tiene esa dependencia asignada")
	ErrUsuarioEsCiudadano       = errors.New("no se puede asignar una dependencia a un ciudadano")
	// ErrDependenciaSinGerentes: al quitar o mover a un gerente se dejaría a
	// su dependencia sin ningún gerente activo.
	ErrDependenciaSinGerentes = errors.New("no se puede dejar la dependencia sin gerentes")
	// ErrActorYaNoEsAdmin: el actor que realiza la asignación/desasignación
	// ya no es administrador al momento de ejecutar la transacción.
	ErrActorYaNoEsAdmin = errors.New("el actor ya no es administrador")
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
	{Err: ErrUsuarioNotFound, Status: http.StatusNotFound, Message: "usuario no encontrado"},
	{Err: ErrUsuarioYaTieneDependencia, Status: http.StatusBadRequest, Message: "el usuario ya tiene esa dependencia asignada"},
	{Err: ErrUsuarioEsCiudadano, Status: http.StatusBadRequest, Message: "no se puede asignar una dependencia a un ciudadano"},
	{Err: ErrDependenciaSinGerentes, Status: http.StatusConflict, Message: "no se puede dejar la dependencia sin gerentes"},
	{Err: ErrActorYaNoEsAdmin, Status: http.StatusForbidden, Message: "solo un administrador puede asignar o quitar dependencias"},
}
