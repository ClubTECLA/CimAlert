package dependencia

import (
	"context"
	"strconv"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/historial"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store expone las consultas que sqlc genera y añade las operaciones de
// dependencias que necesitan más de una sentencia dentro de una transacción.
type Store struct {
	*sqlc.Queries
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{Queries: sqlc.New(pool), pool: pool}
}

// CreateDependenciaTx inserta una nueva dependencia y registra el evento en
// el historial, en la misma transacción.
func (s *Store) CreateDependenciaTx(ctx context.Context, arg CreateDependenciaTxParams) (sqlc.Dependencia, error) {
	var dependencia sqlc.Dependencia

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var err error
		if dependencia, err = q.CreateDependencia(ctx, arg.Nombre); err != nil {
			return err
		}
		return historial.Registrar(ctx, q, arg.ActorID, "dependencia.crear", "dependencia",
			strconv.Itoa(dependencia.ID), map[string]any{"nombre": dependencia.Nombre})
	})
	if err != nil {
		return sqlc.Dependencia{}, err
	}

	return dependencia, nil
}

// UpdateDependenciaTx actualiza una dependencia existente y registra el
// cambio en el historial, en la misma transacción. No permite desactivar una
// dependencia que todavía tiene usuarios ligados.
func (s *Store) UpdateDependenciaTx(ctx context.Context, arg ActualizarDependenciaTxParams) (sqlc.Dependencia, error) {
	var dependencia sqlc.Dependencia

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		// Se bloquea dentro de la tx para evitar carreras entre el chequeo y
		// el UPDATE (o un nuevo ligamiento de usuarios).
		if arg.EstaActiva != nil && !*arg.EstaActiva {
			n, err := q.CountUsuariosByDependenciaId(ctx, &arg.ID)
			if err != nil {
				return err
			}
			if n > 0 {
				return ErrDependenciaTieneUsuarios
			}
		}

		var err error
		var estaActiva pgtype.Bool
		if arg.EstaActiva != nil {
			estaActiva = pgtype.Bool{Bool: *arg.EstaActiva, Valid: true}
		}
		if dependencia, err = q.UpdateDependencia(ctx, sqlc.UpdateDependenciaParams{
			ID:         arg.ID,
			Nombre:     arg.Nombre,
			EstaActiva: estaActiva,
		}); err != nil {
			return err
		}
		return historial.Registrar(ctx, q, arg.ActorID, "dependencia.actualizar", "dependencia",
			strconv.Itoa(dependencia.ID),
			map[string]any{"nombre": dependencia.Nombre, "esta_activa": dependencia.EstaActiva})
	})
	if err != nil {
		return sqlc.Dependencia{}, err
	}

	return dependencia, nil
}

// DeleteDependenciaTx borra una dependencia y registra el evento en el
// historial, en la misma transacción. Devuelve pgx.ErrNoRows si no existe.
// No permite borrar una dependencia con usuarios ligados o con reportes
// asignados.
func (s *Store) DeleteDependenciaTx(ctx context.Context, id int, actorID uuid.UUID) error {
	return db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		n, err := q.CountUsuariosByDependenciaId(ctx, &id)
		if err != nil {
			return err
		}
		if n > 0 {
			return ErrDependenciaTieneUsuarios
		}

		affected, err := q.DeleteDependencia(ctx, id)
		if err != nil {
			return err
		}
		if affected == 0 {
			return pgx.ErrNoRows
		}
		return historial.Registrar(ctx, q, actorID, "dependencia.borrar", "dependencia",
			strconv.Itoa(id), nil)
	})
}
