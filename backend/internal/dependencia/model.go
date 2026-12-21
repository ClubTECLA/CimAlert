package dependencia

import (
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

// CreateDependenciaTxParams agrupa los datos para crear una dependencia
// dentro de una transacción.
type CreateDependenciaTxParams struct {
	Nombre  string
	ActorID uuid.UUID
}

// ActualizarDependenciaTxParams agrupa los datos para actualizar una dependencia.
// Nombre/EstaActiva nil significan "no cambiar".
type ActualizarDependenciaTxParams struct {
	ID         uuid.UUID
	Nombre     *string
	EstaActiva *bool
	ActorID    uuid.UUID
}

// toDependencia convierte una fila de sqlc en el tipo de dominio.
func toDependencia(d sqlc.Dependencia) Dependencia {
	return Dependencia{
		ID:         d.ID,
		Nombre:     d.Nombre,
		EstaActiva: d.EstaActiva,
	}
}

// Dependencia es el tipo de dominio de una dependencia.
type Dependencia struct {
	ID         uuid.UUID
	Nombre     string
	EstaActiva bool
}

// AsignarDependenciaUsuarioTxParams agrupa los datos para asignar una
// dependencia a un usuario. DependenciaID nil desasigna.
type AsignarDependenciaUsuarioTxParams struct {
	UserID        uuid.UUID
	DependenciaID *uuid.UUID
	ActorID       uuid.UUID
}
