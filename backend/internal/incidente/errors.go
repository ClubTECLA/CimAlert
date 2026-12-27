package incidente

import (
	"errors"
	"net/http"

	"github.com/ClubTECLA/cimalert/backend/internal/httperr"
)

var (
	ErrNotFound     = errors.New("incidente not found")
	ErrInvalido     = errors.New("invalid incidente")
	ErrNameTaken    = errors.New("incidente name taken")
	ErrTagNameTaken = errors.New("tag name taken")
	// ErrCatalogoCambio: el PUT trae una version_tags que ya no es la actual.
	ErrCatalogoCambio = errors.New("tag catalog changed")
	// ErrNombreFijo: el PUT trae un nombre distinto del que tiene el incidente.
	ErrNombreFijo = errors.New("incidente name is immutable")

	ErrIconoNotFound = errors.New("icono not found")
	ErrIconoInvalido = errors.New("invalid icono")
)

// ReglasHTTP dice con qué status y mensaje responde la API cada error de
// arriba. Al agregar un Err…, agrégale aquí su regla.
var ReglasHTTP = []httperr.Regla{
	{Err: ErrNotFound, Status: http.StatusNotFound, Message: "incidente no encontrado"},
	{Err: ErrInvalido, Status: http.StatusBadRequest}, // con el detalle del servicio
	{Err: ErrNameTaken, Status: http.StatusConflict, Message: "ya existe un incidente con ese nombre"},
	{Err: ErrTagNameTaken, Status: http.StatusConflict, Message: "el incidente ya tiene un tag con ese nombre"},
	{Err: ErrCatalogoCambio, Status: http.StatusConflict, Message: "los tags del incidente cambiaron desde que se leyeron; vuelve a cargarlos"},
	{Err: ErrNombreFijo, Status: http.StatusBadRequest, Message: "el nombre identifica al incidente y no se puede cambiar; cambia la etiqueta"},
	{Err: ErrIconoNotFound, Status: http.StatusNotFound, Message: "icono no encontrado"},
	{Err: ErrIconoInvalido, Status: http.StatusBadRequest}, // con el detalle del servicio
}
