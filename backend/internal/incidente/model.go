package incidente

import (
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

// Nuevo es lo que pide el servicio para dar de alta un incidente,
// tal como llega del cliente: los opcionales son nil si no se mandaron, y el
// servicio les pone su valor por defecto.
type Nuevo struct {
	Nombre       string
	Etiqueta     *string
	Color        *string
	EstaActivo   *bool
	TiempoLimite *int
	Radio        *float64
	Icono        *string
	Tags         []NuevoTag
}

// Actualizar es lo que pide el servicio para modificar un incidente
// existente. A diferencia de Nuevo, es un reemplazo completo: Nombre,
// Etiqueta, Color y EstaActivo se mandan siempre, así que el cliente debe
// mandarlos todos aunque no hayan cambiado. TiempoLimite y Radio son
// opcionales: nil los deja sin valor (NULL) en la base de datos. Icono nil
// conserva el que ya tenía.
//
// Nombre es el identificador del incidente y no se puede cambiar: debe ser el
// que ya tiene. Lo que ve la gente es Etiqueta.
//
// Tags es el catálogo completo tal como debe quedar (ver TagEditado); nil
// deja los tags como están, y una lista vacía los elimina todos.
type Actualizar struct {
	Nombre       string
	Etiqueta     string
	Color        string
	EstaActivo   bool
	TiempoLimite *int
	Radio        *float64
	Icono        *string
	Tags         *[]TagEditado
	// VersionTags es la version_tags que el cliente leyó; obligatoria con Tags.
	VersionTags *int
}

// TagEditado es un tag del catálogo tal como debe quedar al actualizar el
// incidente. Con ID edita ese tag; con ID nil es un tag nuevo. Los tags que
// ya existían y no vienen se eliminan.
type TagEditado struct {
	ID     *int
	Nombre string
	Peso   int
}

// UpdateTxParams agrupa el UPDATE del incidente, los tags (ya validados por
// el servicio; nil si no se tocan) y quién lo hace, para ejecutarlo todo
// junto con el historial en una transacción.
//
// Nombre solo se compara con el que ya tiene el incidente. Un Incidente.Icono
// vacío conserva el actual.
type UpdateTxParams struct {
	Nombre    string
	Incidente sqlc.UpdateIncidenteParams
	Tags      *[]TagEditado
	// VersionTags se compara con la del incidente bloqueado antes de tocar
	// los tags (no nil cuando Tags no es nil).
	VersionTags *int
	ActorID     uuid.UUID
}

// planTags es lo que hay que hacer con el catálogo de un incidente para
// llegar a los tags pedidos: lo calcula planearTags comparando con los que
// ya existen.
type planTags struct {
	Crear     []sqlc.CreateTagParams
	Modificar []tagModificado
	Borrar    []sqlc.Tag
}

// tagModificado es un tag existente (Antes) con su nombre y peso nuevos.
type tagModificado struct {
	Antes  sqlc.Tag
	Nombre string
	Peso   int
}

// NuevoTag es un tag del catálogo que se crea junto con su incidente.
type NuevoTag struct {
	Nombre string
	Peso   *int
}

// CreateTxParams agrupa el incidente y sus tags para crearlos en la
// misma transacción. El IncidenteID de cada tag se llena dentro de la
// transacción, una vez que existe el incidente.
type CreateTxParams struct {
	Incidente sqlc.CreateIncidenteParams
	Tags      []sqlc.CreateTagParams
	ActorID   uuid.UUID
}

// Detalle agrupa el incidente con los tags de su catálogo.
type Detalle struct {
	Incidente sqlc.Incidente
	Tags      []sqlc.Tag
}

// CreateTagsTxParams agrupa los tags que se agregan al catálogo de un
// incidente existente y quién los agrega, para el historial.
type CreateTagsTxParams struct {
	IncidenteID int
	Tags        []sqlc.CreateTagParams
	ActorID     uuid.UUID
}
