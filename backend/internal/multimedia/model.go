package multimedia

import "github.com/google/uuid"

// EliminarTxParams dice qué archivo borrar y quién lo borra.
type EliminarTxParams struct {
	ID        int
	ReporteID uuid.UUID
	ActorID   uuid.UUID
	Rol       string
}
