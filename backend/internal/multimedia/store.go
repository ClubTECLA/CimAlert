package multimedia

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/historial"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store expone las consultas de sqlc y añade las operaciones de
// multimedia que necesitan una transacción.
type Store struct {
	*sqlc.Queries
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{Queries: sqlc.New(pool), pool: pool}
}

// EliminarMultimediaTx borra la fila del archivo y registra quién la borró
// en el historial, dentro de una transacción ya iniciada (q). Devuelve
// pgx.ErrNoRows si la fila ya no existe.
func (s *Store) EliminarMultimediaTx(ctx context.Context, q *sqlc.Queries, arg EliminarTxParams) error {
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
}

// EliminarMultimedia borra la fila del archivo y registra quién la borró
// en el historial, en su propia transacción. Devuelve pgx.ErrNoRows si la
// fila ya no existe.
func (s *Store) EliminarMultimedia(ctx context.Context, arg EliminarTxParams) error {
	return db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		return s.EliminarMultimediaTx(ctx, q, arg)
	})
}

// BorrarMultimedia borra el archivo multimediaID del reporte reporteID dentro
// de una misma transacción de base de datos. Primero verifica el permiso del
// usuario sobre la dependencia del reporte, luego obtiene el archivo, lo borra
// del servicio multimedia y finalmente borra la fila y registra el historial.
// Todo ocurre bajo un row lock en el reporte, impidiendo que una
// reasignación concurrente de dependencia cambie el dueño entre el check y el
// borrado.
func (s *Store) BorrarMultimedia(ctx context.Context, reporteStore reportePermissioner, multimediaClient Cliente, reporteID uuid.UUID, multimediaID int, userID uuid.UUID, rol string) error {
	// Un solo contexto detached y con tiempo acotado para todo el flujo de
	// borrado: check de permiso, borrado del archivo, borrado de la fila e
	// historial. Así, si el cliente cancela la petición, la transacción de base
	// de datos y la llamada HTTP al servicio multimedia terminan igual.
	borrarCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()

	return db.ExecTx(borrarCtx, s.pool, func(q *sqlc.Queries) error {
		// Check de permiso dentro de la misma transacción que el borrado.
		puede, err := reporteStore.PuedeEliminarReporteEnTx(borrarCtx, q, userID, reporteID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound // el reporte no existe
			}
			return err
		}
		if !puede {
			return ErrBorrarNoPermitido
		}

		var m sqlc.Multimedia
		m, err = q.GetMultimediaDeReporte(borrarCtx, sqlc.GetMultimediaDeReporteParams{
			ID:        multimediaID,
			ReporteID: reporteID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}

		// Borrar el archivo del servicio multimedia. Usa el mismo contexto
		// detached para que termine aunque el cliente haya cancelado.
		if err := multimediaClient.Borrar(borrarCtx, m.Path); err != nil {
			return err
		}

		if err := s.EliminarMultimediaTx(borrarCtx, q, EliminarTxParams{
			ID:        multimediaID,
			ReporteID: reporteID,
			ActorID:   userID,
			Rol:       rol,
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound // otra petición la borró primero
			}
			return err
		}
		return nil
	})
}
