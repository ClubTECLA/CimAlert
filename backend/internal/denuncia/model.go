package denuncia

import (
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

// NuevoMotivo agrupa los datos para crear un motivo de denuncia.
type NuevoMotivo struct {
	Nombre      string
	Descripcion *string
}

// ActualizarMotivoParams agrupa los datos para editar un motivo.
// Los punteros permiten enviar solo los campos que se quieren cambiar.
type ActualizarMotivoParams struct {
	ID          int
	Nombre      *string
	Descripcion *string
	EstaActivo  *bool
}

// CrearDenunciaComentarioParams agrupa lo que se necesita para denunciar
// un comentario.
type CrearDenunciaComentarioParams struct {
	ComentarioID int
	ReporteID    uuid.UUID
	UserID       uuid.UUID
	Detalle      *string
	MotivoIDs    []int
}

// CrearDenunciaMultimediaParams agrupa lo que se necesita para denunciar
// un archivo multimedia.
type CrearDenunciaMultimediaParams struct {
	MultimediaID int
	ReporteID    uuid.UUID
	UserID       uuid.UUID
	Detalle      *string
	MotivoIDs    []int
}

// DenunciaConMotivos es una denuncia ya creada junto con sus motivos.
type DenunciaConMotivos struct {
	ID          int
	ContenidoID int
	ReporteID   uuid.UUID
	UserID      uuid.UUID
	Detalle     *string
	CreatedAt   time.Time
	Motivos     []MotivoItem
}

// MotivoItem es un motivo resumido para devolver en el detalle de una denuncia.
type MotivoItem struct {
	ID     int
	Nombre string
}

const (
	maxMotivoNombre = 100
	maxDetalle      = 500
	rolCiudadano    = "ciudadano"
)

// PuedeGestionar reporta si el rol puede administrar el catálogo de motivos:
// cualquier rol distinto de ciudadano. Un rol vacío cuenta como ciudadano.
func PuedeGestionar(rol string) bool {
	return rol != "" && rol != rolCiudadano
}

func toMotivoItem(m sqlc.MotivosDenuncium) MotivoItem {
	return MotivoItem{ID: m.ID, Nombre: m.Nombre}
}
