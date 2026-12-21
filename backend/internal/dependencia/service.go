package dependencia

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

const (
	maxNombre = 100
)

// store es lo que el servicio necesita de Store; los tests lo cumplen con un
// falso en memoria.
type store interface {
	ListDependencias(ctx context.Context, incluirInactivas bool) ([]sqlc.Dependencia, error)
	GetDependenciaPorId(ctx context.Context, id uuid.UUID) (sqlc.Dependencia, error)
	CreateDependenciaTx(ctx context.Context, arg CreateDependenciaTxParams) (sqlc.Dependencia, error)
	UpdateDependenciaTx(ctx context.Context, arg ActualizarDependenciaTxParams) (sqlc.Dependencia, error)
	DeleteDependenciaTx(ctx context.Context, id uuid.UUID, actorID uuid.UUID) error
	CountUsuariosByDependenciaId(ctx context.Context, dependenciaID *uuid.UUID) (int, error)
	CountOtrosGerentesElegiblesByDependenciaId(ctx context.Context, arg sqlc.CountOtrosGerentesElegiblesByDependenciaIdParams) (int, error)
	CountReportesByDependenciaId(ctx context.Context, dependenciaID *uuid.UUID) (int, error)
	GetRolNombreDeUsuario(ctx context.Context, userID uuid.UUID) (string, error)
	AsignarDependenciaUsuarioTx(ctx context.Context, arg AsignarDependenciaUsuarioTxParams) (sqlc.User, error)
	DesasignarDependenciaUsuarioTx(ctx context.Context, userID uuid.UUID, actorID uuid.UUID) (sqlc.User, error)
}

type Service struct {
	store store
}

func NewService(store store) *Service {
	return &Service{store: store}
}

// ListarDependencias devuelve las dependencias. Por defecto solo las activas.
func (s *Service) ListarDependencias(ctx context.Context, incluirInactivas bool) ([]Dependencia, error) {
	rows, err := s.store.ListDependencias(ctx, incluirInactivas)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		return []Dependencia{}, nil
	}
	out := make([]Dependencia, 0, len(rows))
	for _, r := range rows {
		out = append(out, toDependencia(r))
	}
	return out, nil
}

// ObtenerDependencia devuelve una dependencia por su id.
func (s *Service) ObtenerDependencia(ctx context.Context, id uuid.UUID) (Dependencia, error) {
	d, err := s.store.GetDependenciaPorId(ctx, id)
	if err != nil {
		if db.IsNotFound(err) {
			return Dependencia{}, ErrDependenciaNotFound
		}
		return Dependencia{}, err
	}
	return toDependencia(d), nil
}

// CrearDependencia da de alta una nueva dependencia. Valida el nombre y
// rechaza duplicados con un error claro en vez de un 500 de la base.
func (s *Service) CrearDependencia(ctx context.Context, actorID uuid.UUID, nombre string) (Dependencia, error) {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" || utf8.RuneCountInString(nombre) > maxNombre {
		return Dependencia{}, ErrNombreInvalido
	}

	d, err := s.store.CreateDependenciaTx(ctx, CreateDependenciaTxParams{
		Nombre:  nombre,
		ActorID: actorID,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return Dependencia{}, ErrNombreTomado
		}
		return Dependencia{}, err
	}
	return toDependencia(d), nil
}

// ActualizarDependencia actualiza una dependencia existente. Solo se puede
// cambiar el nombre y el estado activo. Los campos nil no se modifican.
func (s *Service) ActualizarDependencia(ctx context.Context, actorID uuid.UUID, id uuid.UUID, nombre *string, estaActiva *bool) (Dependencia, error) {
	var nombreNorm *string
	if nombre != nil {
		n := strings.TrimSpace(*nombre)
		if n == "" || utf8.RuneCountInString(n) > maxNombre {
			return Dependencia{}, ErrNombreInvalido
		}
		nombreNorm = &n
	}

	d, err := s.store.UpdateDependenciaTx(ctx, ActualizarDependenciaTxParams{
		ID:         id,
		Nombre:     nombreNorm,
		EstaActiva: estaActiva,
		ActorID:    actorID,
	})
	if err != nil {
		if db.IsNotFound(err) {
			return Dependencia{}, ErrDependenciaNotFound
		}
		if db.IsUniqueViolation(err) {
			return Dependencia{}, ErrNombreTomado
		}
		return Dependencia{}, err
	}
	return toDependencia(d), nil
}

// BorrarDependencia borra una dependencia. No se puede borrar si tiene
// reportes asignados ni usuarios ligados.
func (s *Service) BorrarDependencia(ctx context.Context, actorID uuid.UUID, id uuid.UUID) error {
	if err := s.store.DeleteDependenciaTx(ctx, id, actorID); err != nil {
		if db.IsNotFound(err) {
			return ErrDependenciaNotFound
		}
		if db.IsForeignKeyViolation(err, "reporte_dependencia_id_fkey") {
			return ErrDependenciaTieneReportes
		}
		if db.IsForeignKeyViolation(err, "users_dependencia_id_fkey") {
			return ErrDependenciaTieneUsuarios
		}
		return err
	}
	return nil
}

// AsignarDependenciaUsuario asigna (o desasigna, con dependenciaID nil) una
// dependencia a un usuario. Solo administradores. Verifica que el usuario
// exista y que la dependencia exista y esté activa. Idempotente.
func (s *Service) AsignarDependenciaUsuario(ctx context.Context, actorID uuid.UUID, userID uuid.UUID, dependenciaID *uuid.UUID) (sqlc.User, error) {
	u, err := s.store.AsignarDependenciaUsuarioTx(ctx, AsignarDependenciaUsuarioTxParams{
		UserID:        userID,
		DependenciaID: dependenciaID,
		ActorID:       actorID,
	})
	if err != nil {
		if errors.Is(err, ErrUsuarioNotFound) {
			return sqlc.User{}, ErrUsuarioNotFound
		}
		if errors.Is(err, ErrDependenciaNotFound) {
			return sqlc.User{}, ErrDependenciaNotFound
		}
		return sqlc.User{}, err
	}
	return u, nil
}

// DesasignarDependenciaUsuario quita la dependencia de un usuario. Solo
// administradores. Idempotente.
func (s *Service) DesasignarDependenciaUsuario(ctx context.Context, actorID uuid.UUID, userID uuid.UUID) (sqlc.User, error) {
	u, err := s.store.DesasignarDependenciaUsuarioTx(ctx, userID, actorID)
	if err != nil {
		if errors.Is(err, ErrUsuarioNotFound) {
			return sqlc.User{}, ErrUsuarioNotFound
		}
		return sqlc.User{}, err
	}
	return u, nil
}
