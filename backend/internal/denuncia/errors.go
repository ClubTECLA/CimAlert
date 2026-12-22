package denuncia

import (
	"errors"
	"net/http"

	"github.com/ClubTECLA/cimalert/backend/internal/httperr"
)

var (
	ErrMotivoNotFound       = errors.New("motivo de denuncia no encontrado")
	ErrMotivoInactivo       = errors.New("motivo de denuncia inactivo")
	ErrNombreMotivoTaken    = errors.New("ya existe un motivo de denuncia con ese nombre")
	ErrMotivoInvalido       = errors.New("motivo de denuncia inválido")
	ErrNoGestionaMotivos    = errors.New("el usuario no puede gestionar motivos de denuncia")
	ErrComentarioNotFound   = errors.New("comentario no encontrado")
	ErrMultimediaNotFound   = errors.New("multimedia no encontrada")
	ErrContenidoNoPertenece = errors.New("el contenido no pertenece al reporte indicado")
	ErrDenunciaDuplicada    = errors.New("ya existe una denuncia con los mismos motivos para este usuario y contenido")
	ErrMotivosVacios        = errors.New("debe indicar al menos un motivo de denuncia")
	ErrDetalleMuyLargo      = errors.New("el detalle no puede exceder los 500 caracteres")
	ErrMotivoReferenciado   = errors.New("no se puede borrar porque hay denuncias que lo referencian")
)

// ReglasHTTP traduce cada error de dominio a su status y mensaje HTTP.
var ReglasHTTP = []httperr.Regla{
	{Err: ErrMotivoNotFound, Status: http.StatusNotFound, Message: "motivo de denuncia no encontrado"},
	{Err: ErrMotivoInactivo, Status: http.StatusBadRequest, Message: "el motivo de denuncia indicado no está activo"},
	{Err: ErrNombreMotivoTaken, Status: http.StatusConflict, Message: "ya existe un motivo de denuncia con ese nombre"},
	{Err: ErrMotivoInvalido, Status: http.StatusBadRequest, Message: "motivo de denuncia inválido"},
	{Err: ErrNoGestionaMotivos, Status: http.StatusForbidden, Message: "el usuario no puede gestionar motivos de denuncia"},
	{Err: ErrComentarioNotFound, Status: http.StatusNotFound, Message: "comentario no encontrado"},
	{Err: ErrMultimediaNotFound, Status: http.StatusNotFound, Message: "multimedia no encontrada"},
	{Err: ErrContenidoNoPertenece, Status: http.StatusNotFound, Message: "el contenido no pertenece al reporte indicado"},
	{Err: ErrDenunciaDuplicada, Status: http.StatusConflict, Message: "ya existe una denuncia con los mismos motivos para este usuario y contenido"},
	{Err: ErrMotivosVacios, Status: http.StatusBadRequest, Message: "debe indicar al menos un motivo de denuncia"},
	{Err: ErrDetalleMuyLargo, Status: http.StatusBadRequest, Message: "el detalle no puede exceder los 500 caracteres"},
	{Err: ErrMotivoReferenciado, Status: http.StatusBadRequest, Message: "no se puede borrar porque hay denuncias que lo referencian"},
}
