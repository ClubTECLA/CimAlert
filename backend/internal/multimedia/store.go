package multimedia

import (
	"context"
	"strconv"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/historial"
	"github.com/ClubTECLA/cimalert/backend/internal/reporte"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store expone las consultas de sqlc y añade las operaciones de
// multimedia que necesitan una transacción.
type Store struct {
	*sqlc.Queries
	pool      *pgxpool.Pool
	reporte   *reporte.Store
}

func NewStore(pool *pgxpool.Pool, reporteStore *reporte.Store) *Store {
	return &Store{Queries: sqlc.New(pool), pool: pool, reporte: reporteStore}
}

// PuedeEliminarReporte delega en reporte.Store para verificar si el usuario
// puede borrar multimedia de un reporte dado su dependencia.
func (s *Store) PuedeEliminarReporte(ctx context.Context, userID uuid.UUID, reporteID uuid.UUID) (bool, error) {
	return s.reporte.PuedeEliminarReporte(ctx, userID, reporteID)
}

// EliminarMultimedia borra la fila del archivo y registra quién la borró
// en el historial, en la misma transacción. Devuelve pgx.ErrNoRows si la
// fila ya no existe.
func (s *Store) EliminarMultimedia(ctx context.Context, arg EliminarTxParams) error {
	return db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		m, err := q.DeleteMultimediaDeReporte(ctx, sqlc.DeleteMultimediaDeReporteParams{
			ID:        arg.ID,
			ReporteID: arg.ReporteID,
		})
		if err != nil {
			return err // pgx.ErrNoRows, lo mapea IsNotFound en el service
		}
		return historial.Registrar(ctx, q, arg.ActorID, "multimedia.eliminar", "multimedia", strconv.Itoa(m.ID), map[string]any{
			"reporte_id":  m.ReporteID,
			"path":        m.Path,
			"uploader_id": m.UserID,
			"rol":         arg.Rol,
		})
	})
}
