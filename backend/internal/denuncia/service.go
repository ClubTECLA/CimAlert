package denuncia

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

// store es lo que el servicio necesita de Store; los tests lo cumplen con un
// falso en memoria.
type store interface {
	ListarMotivos(ctx context.Context, incluirInactivos bool) ([]sqlc.MotivosDenuncium, error)
	ObtenerMotivo(ctx context.Context, id int) (sqlc.MotivosDenuncium, error)
	CrearMotivoTx(ctx context.Context, actorID uuid.UUID, nombre string, descripcion *string) (sqlc.MotivosDenuncium, error)
	ActualizarMotivoTx(ctx context.Context, actorID uuid.UUID, id int, nombre *string, descripcion *string, estaActivo *bool) (sqlc.MotivosDenuncium, error)
	BorrarMotivo(ctx context.Context, actorID uuid.UUID, id int) error
	CrearDenunciaComentario(ctx context.Context, arg CrearDenunciaParams) (DenunciaConMotivos, error)
	CrearDenunciaMultimedia(ctx context.Context, arg CrearDenunciaParams) (DenunciaConMotivos, error)
}

// Service implementa las reglas de negocio de motivos y denuncias.
type Service struct {
	store store
}

func NewService(store store) *Service {
	return &Service{store: store}
}

// --- Catálogo de motivos ---------------------------------------------------

func (s *Service) ListarMotivos(ctx context.Context, incluirInactivos bool) ([]sqlc.MotivosDenuncium, error) {
	motivos, err := s.store.ListarMotivos(ctx, incluirInactivos)
	if err != nil {
		return nil, err
	}
	if motivos == nil {
		return []sqlc.MotivosDenuncium{}, nil
	}
	return motivos, nil
}

func (s *Service) ObtenerMotivo(ctx context.Context, id int) (sqlc.MotivosDenuncium, error) {
	m, err := s.store.ObtenerMotivo(ctx, id)
	if err != nil {
		if db.IsNotFound(err) {
			return sqlc.MotivosDenuncium{}, ErrMotivoNotFound
		}
		return sqlc.MotivosDenuncium{}, err
	}
	return m, nil
}

func (s *Service) CrearMotivo(ctx context.Context, actorID uuid.UUID, nuevo NuevoMotivo) (sqlc.MotivosDenuncium, error) {
	nombre := strings.TrimSpace(nuevo.Nombre)
	if nombre == "" || utf8.RuneCountInString(nombre) > maxMotivoNombre {
		return sqlc.MotivosDenuncium{}, fmt.Errorf("%w: nombre debe tener entre 1 y %d caracteres", ErrMotivoInvalido, maxMotivoNombre)
	}

	m, err := s.store.CrearMotivoTx(ctx, actorID, nombre, nuevo.Descripcion)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return sqlc.MotivosDenuncium{}, ErrNombreMotivoTaken
		}
		return sqlc.MotivosDenuncium{}, err
	}
	return m, nil
}

func (s *Service) ActualizarMotivo(ctx context.Context, actorID uuid.UUID, id int, act ActualizarMotivoParams) (sqlc.MotivosDenuncium, error) {
	if act.Nombre != nil {
		n := strings.TrimSpace(*act.Nombre)
		if n == "" || utf8.RuneCountInString(n) > maxMotivoNombre {
			return sqlc.MotivosDenuncium{}, fmt.Errorf("%w: nombre debe tener entre 1 y %d caracteres", ErrMotivoInvalido, maxMotivoNombre)
		}
		act.Nombre = &n
	}

	m, err := s.store.ActualizarMotivoTx(ctx, actorID, id, act.Nombre, act.Descripcion, act.EstaActivo)
	if err != nil {
		if db.IsNotFound(err) {
			return sqlc.MotivosDenuncium{}, ErrMotivoNotFound
		}
		if db.IsUniqueViolation(err) {
			return sqlc.MotivosDenuncium{}, ErrNombreMotivoTaken
		}
		return sqlc.MotivosDenuncium{}, err
	}
	return m, nil
}

// BorrarMotivo borra un motivo que ninguna denuncia usa.
func (s *Service) BorrarMotivo(ctx context.Context, actorID uuid.UUID, id int) error {
	err := s.store.BorrarMotivo(ctx, actorID, id)
	if db.IsNotFound(err) {
		return ErrMotivoNotFound
	}
	return err
}

// --- Denuncias --------------------------------------------------------------

// CrearDenunciaComentario registra la denuncia de un comentario o, si el
// usuario ya lo había denunciado, le agrega los motivos nuevos. Que el
// comentario sea del reporte y que los motivos sigan activos lo comprueba el
// store, dentro de la transacción que escribe.
func (s *Service) CrearDenunciaComentario(ctx context.Context, arg CrearDenunciaParams) (DenunciaConMotivos, error) {
	arg, err := normalizarDenuncia(arg)
	if err != nil {
		return DenunciaConMotivos{}, err
	}
	return s.store.CrearDenunciaComentario(ctx, arg)
}

// CrearDenunciaMultimedia hace lo mismo que CrearDenunciaComentario con un
// archivo multimedia.
func (s *Service) CrearDenunciaMultimedia(ctx context.Context, arg CrearDenunciaParams) (DenunciaConMotivos, error) {
	arg, err := normalizarDenuncia(arg)
	if err != nil {
		return DenunciaConMotivos{}, err
	}
	return s.store.CrearDenunciaMultimedia(ctx, arg)
}

// normalizarDenuncia quita los motivos repetidos y los espacios de los extremos
// del detalle, y valida los límites. Un detalle en blanco llega al store como
// vacío, no como nil: nil es que no se envió.
func normalizarDenuncia(arg CrearDenunciaParams) (CrearDenunciaParams, error) {
	if len(arg.MotivoIDs) == 0 {
		return arg, ErrMotivosVacios
	}
	ids := slices.Clone(arg.MotivoIDs)
	slices.Sort(ids)
	arg.MotivoIDs = slices.Compact(ids)

	if arg.Detalle != nil {
		detalle := strings.TrimSpace(*arg.Detalle)
		if utf8.RuneCountInString(detalle) > maxDetalle {
			return arg, ErrDetalleMuyLargo
		}
		arg.Detalle = &detalle
	}
	return arg, nil
}
