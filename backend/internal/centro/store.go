package centro

import (
	"context"
	"strconv"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/historial"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	*sqlc.Queries
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{Queries: sqlc.New(pool), pool: pool}
}

func (s *Store) CreateTipoCentroTx(ctx context.Context, arg CreateTipoCentroTxParams) (sqlc.TiposCentro, error) {
	detalle := sqlc.TiposCentro{}

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var err error
		if detalle, err = q.CreateTipoCentro(ctx, arg.Nombre); err != nil {
			return err
		}

		return historial.Registrar(ctx, q, arg.ActorID, "tipo_centro.crear", "tipo_centro", strconv.Itoa(detalle.ID),
			map[string]any{"nombre": detalle.Nombre})
	})
	if err != nil {
		return sqlc.TiposCentro{}, err
	}

	return detalle, nil
}

func (s *Store) CreateCentroTx(ctx context.Context, arg CreateCentroTxParams) (Centro, error) {
	var centro Centro

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var err error
		centro, err = q.CreateCentro(ctx, arg.Centro)
		if err != nil {
			return err
		}

		return historial.Registrar(ctx, q, arg.ActorID, "centro.crear", "centro", centro.ID.String(),
			map[string]any{"nombre": centro.Nombre})
	})
	if err != nil {
		return Centro{}, err
	}

	return centro, nil
}

// UpdateOcupacionCentroTx cambia la capacidad y/o la cantidad de un centro y
// lo registra en el historial. Devuelve pgx.ErrNoRows si no existe.
func (s *Store) UpdateOcupacionCentroTx(ctx context.Context, arg UpdateOcupacionCentroTxParams) (Centro, error) {
	var centro Centro

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		row, err := q.UpdateOcupacionCentro(ctx, sqlc.UpdateOcupacionCentroParams{
			ID:        arg.ID,
			Capacidad: arg.Ocupacion.Capacidad,
			Cantidad:  arg.Ocupacion.Cantidad,
		})
		if err != nil {
			return err
		}
		centro = Centro(row)

		return historial.Registrar(ctx, q, arg.ActorID, "centro.actualizar", "centro", centro.ID.String(),
			map[string]any{"nombre": centro.Nombre, "capacidad": centro.Capacidad, "cantidad": centro.Cantidad})
	})
	if err != nil {
		return Centro{}, err
	}

	return centro, nil
}

// DeleteCentroTx borra un centro y deja sus datos en el historial, que es lo
// único que queda de él. Devuelve pgx.ErrNoRows si no existe.
func (s *Store) DeleteCentroTx(ctx context.Context, id uuid.UUID, actorID uuid.UUID) error {
	return db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		row, err := q.DeleteCentro(ctx, id)
		if err != nil {
			return err
		}

		return historial.Registrar(ctx, q, actorID, "centro.eliminar", "centro", id.String(),
			map[string]any{
				"nombre":      row.Nombre,
				"tipo_centro": row.TipoCentro,
				"descripcion": row.Descripcion,
				"latitude":    row.Latitude,
				"longitude":   row.Longitude,
				"capacidad":   row.Capacidad,
				"cantidad":    row.Cantidad,
			})
	})
}
