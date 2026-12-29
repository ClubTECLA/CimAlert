package centro

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/geo"
	"github.com/google/uuid"
)

type store interface {
	CreateTipoCentroTx(ctx context.Context, arg CreateTipoCentroTxParams) (sqlc.TiposCentro, error)
	ListTiposCentro(ctx context.Context) ([]sqlc.TiposCentro, error)
	GetTipoCentroById(ctx context.Context, id int) (sqlc.TiposCentro, error)
	CreateCentroTx(ctx context.Context, arg CreateCentroTxParams) (Centro, error)
	GetCentroById(ctx context.Context, id uuid.UUID) (sqlc.GetCentroByIdRow, error)
	ListCentros(ctx context.Context, incluirInactivos bool) ([]sqlc.ListCentrosRow, error)
	ListCentrosEnArea(ctx context.Context, poligono string) ([]sqlc.ListCentrosEnAreaRow, error)
	UpdateOcupacionCentroTx(ctx context.Context, arg UpdateOcupacionCentroTxParams) (Centro, error)
	DeleteCentroTx(ctx context.Context, id uuid.UUID, actorID uuid.UUID) error
}

type Service struct {
	store store
}

func NewService(store store) *Service {
	return &Service{store: store}
}

const (
	maxNombre = 50
	maxInt32  = 1<<31 - 1 // 2147483647
)

var errCantidadMayor = fmt.Errorf("%w: cantidad no puede ser mayor que capacidad", ErrCentroInvalido)

func (s *Service) CrearTipoCentro(ctx context.Context, nuevo NuevoTipoCentro, userID uuid.UUID) (sqlc.TiposCentro, error) {
	nombre := strings.TrimSpace(nuevo.Nombre)
	if nombre == "" || utf8.RuneCountInString(nombre) > maxNombre {
		return sqlc.TiposCentro{}, fmt.Errorf("%w: nombre debe tener entre 1 y %d caracteres", ErrTipoCentroInvalido, maxNombre)
	}

	detalle, err := s.store.CreateTipoCentroTx(ctx, CreateTipoCentroTxParams{
		Nombre:  nombre,
		ActorID: userID,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return sqlc.TiposCentro{}, ErrNameTipoCentroTaken
		}
		return sqlc.TiposCentro{}, err
	}

	return detalle, nil
}

func (s *Service) ListarTiposCentro(ctx context.Context) ([]sqlc.TiposCentro, error) {
	t, err := s.store.ListTiposCentro(ctx)
	if err != nil {
		return nil, err
	}

	if t == nil {
		return []sqlc.TiposCentro{}, nil
	}
	return t, nil
}

func (s *Service) ObtenerTipoCentro(ctx context.Context, id int) (sqlc.TiposCentro, error) {
	t, err := s.store.GetTipoCentroById(ctx, id)
	if err != nil {
		if db.IsNotFound(err) {
			return sqlc.TiposCentro{}, ErrTipoCentroNotFound
		}
		return sqlc.TiposCentro{}, err
	}

	return t, nil
}

func validarCentro(nombre string, tipoCentro int, lat, lng float64, capacidad, cantidad *int) error {
	if nombre == "" || utf8.RuneCountInString(nombre) > maxNombre {
		return fmt.Errorf("%w: nombre debe tener entre 1 y %d caracteres", ErrCentroInvalido, maxNombre)
	}
	if tipoCentro < 1 || tipoCentro > maxInt32 {
		return fmt.Errorf("%w: tipo_centro fuera de rango", ErrCentroInvalido)
	}
	if lat < -90 || lat > 90 {
		return fmt.Errorf("%w: latitude debe estar entre -90 y 90", ErrCentroInvalido)
	}
	if lng < -180 || lng > 180 {
		return fmt.Errorf("%w: longitude debe estar entre -180 y 180", ErrCentroInvalido)
	}
	return validarOcupacion(capacidad, cantidad)
}

func validarOcupacion(capacidad, cantidad *int) error {
	if capacidad != nil && (*capacidad < 0 || *capacidad > maxInt32) {
		return fmt.Errorf("%w: capacidad debe estar entre 0 y %d", ErrCentroInvalido, maxInt32)
	}
	if cantidad != nil && (*cantidad < 0 || *cantidad > maxInt32) {
		return fmt.Errorf("%w: cantidad debe estar entre 0 y %d", ErrCentroInvalido, maxInt32)
	}
	if capacidad != nil && cantidad != nil && *cantidad > *capacidad {
		return errCantidadMayor
	}
	return nil
}

func (s *Service) CrearCentro(ctx context.Context, nuevo NuevoCentro, userID uuid.UUID) (Centro, error) {
	nombre := strings.TrimSpace(nuevo.Nombre)
	if err := validarCentro(nombre, nuevo.TipoCentro, nuevo.Latitude, nuevo.Longitude, nuevo.Capacidad, nuevo.Cantidad); err != nil {
		return Centro{}, err
	}

	activo := true
	if nuevo.Activo != nil {
		activo = *nuevo.Activo
	}

	row, err := s.store.CreateCentroTx(ctx, CreateCentroTxParams{
		Centro: sqlc.CreateCentroParams{
			TipoCentro:  nuevo.TipoCentro,
			Nombre:      nombre,
			Descripcion: nuevo.Descripcion,
			Latitude:    nuevo.Latitude,
			Longitude:   nuevo.Longitude,
			Capacidad:   nuevo.Capacidad,
			Cantidad:    nuevo.Cantidad,
			Activo:      activo,
		},
		ActorID: userID,
	})
	if db.IsForeignKeyViolation(err, "centros_tipo_centros_id_fkey") {
		return Centro{}, ErrTipoCentroInexistente
	}
	if err != nil {
		return Centro{}, err
	}
	return Centro(row), nil
}

func (s *Service) ObtenerCentro(ctx context.Context, id uuid.UUID) (Centro, error) {
	row, err := s.store.GetCentroById(ctx, id)
	if err != nil {
		if db.IsNotFound(err) {
			return Centro{}, ErrCentroNotFound
		}
		return Centro{}, err
	}
	return Centro(row), nil
}

// ActualizarOcupacion cambia la capacidad y/o la cantidad de personas de un
// centro. Solo administradores.
func (s *Service) ActualizarOcupacion(ctx context.Context, id uuid.UUID, ocupacion OcupacionCentro, userID uuid.UUID) (Centro, error) {
	if ocupacion.Capacidad == nil && ocupacion.Cantidad == nil {
		return Centro{}, fmt.Errorf("%w: envía capacidad o cantidad", ErrCentroInvalido)
	}
	if err := validarOcupacion(ocupacion.Capacidad, ocupacion.Cantidad); err != nil {
		return Centro{}, err
	}

	c, err := s.store.UpdateOcupacionCentroTx(ctx, UpdateOcupacionCentroTxParams{ID: id, Ocupacion: ocupacion, ActorID: userID})
	switch {
	case db.IsNotFound(err):
		return Centro{}, ErrCentroNotFound
	// Si solo llega uno de los dos, el otro lo tiene la base: la compara ella.
	case db.IsCheckViolation(err, "centros_cantidad_check"):
		return Centro{}, errCantidadMayor
	case err != nil:
		return Centro{}, err
	}
	return c, nil
}

// EliminarCentro borra un centro de forma definitiva. Solo administradores.
func (s *Service) EliminarCentro(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	err := s.store.DeleteCentroTx(ctx, id, userID)
	if db.IsNotFound(err) {
		return ErrCentroNotFound
	}
	return err
}

func (s *Service) ListarCentros(ctx context.Context, incluirInactivos bool) ([]Centro, error) {
	rows, err := s.store.ListCentros(ctx, incluirInactivos)
	if err != nil {
		return nil, err
	}
	out := make([]Centro, 0, len(rows))
	for _, r := range rows {
		out = append(out, Centro(r))
	}
	return out, nil
}

// ListarEnArea devuelve los centros cuyo punto cae dentro del polígono
// (GeoJSON en texto).
// centro/service.go
func (s *Service) ListarEnArea(ctx context.Context, p geo.Poligono) ([]Centro, error) {
	rows, err := s.store.ListCentrosEnArea(ctx, p.GeoJSON())
	if err != nil {
		return nil, err
	}
	out := make([]Centro, 0, len(rows))
	for _, r := range rows {
		out = append(out, Centro(r))
	}
	return out, nil
}
