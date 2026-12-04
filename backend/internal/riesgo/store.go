package riesgo

import (
	"context"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/historial"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store expone las consultas de sqlc y agrega la lectura del resumen, que hace
// varias consultas sobre la misma foto de la base, y las operaciones de
// datasets, que guardan o borran varios reportes y el historial en una
// transacción.
type Store struct {
	*sqlc.Queries
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{Queries: sqlc.New(pool), pool: pool}
}

// LeerMismaFoto corre fn en una transacción de solo lectura REPEATABLE READ:
// todas sus consultas ven los mismos datos aunque otra petición pase un
// reporte a histórico entre una y otra (con READ COMMITTED, el default, cada
// consulta vería lo último guardado). Siempre termina con rollback, porque no
// escribe nada.
func (s *Store) LeerMismaFoto(ctx context.Context, fn func(consultas) error) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	return fn(sqlc.New(tx))
}

// ImportarDataset guarda cada fila como un reporte histórico (con su location;
// el trigger crea su puntos_origen), anota de qué archivo salió en
// dataset_historico y registra un solo evento en el historial; si algo falla
// no queda nada. Si ese sha256 ya está importado devuelve ErrDatasetDuplicado.
func (s *Store) ImportarDataset(ctx context.Context, arg ImportarTxParams) (Dataset, error) {
	n := len(arg.Filas)
	var (
		ids           = make([]uuid.UUID, n)
		incidenteIDs  = make([]int, n)
		direcciones   = make([]string, n)
		avistamientos = make([]int, n)
		fechas        = make([]time.Time, n)
		latitudes     = make([]float64, n)
		longitudes    = make([]float64, n)
	)
	for i, f := range arg.Filas {
		r := ReporteDeFila(f)
		ids[i] = uuid.New()
		incidenteIDs[i] = f.IncidenteID
		direcciones[i] = r.Direccion
		avistamientos[i] = r.Avistamientos
		fechas[i] = r.CreatedAt
		latitudes[i] = f.Latitude
		longitudes[i] = f.Longitude
	}

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		// El lock dura hasta el fin de la transacción: otra importación del
		// mismo archivo espera aquí y luego ve que ya existe.
		if err := q.BloquearDataset(ctx, arg.Sha256); err != nil {
			return err
		}
		existe, err := q.ExisteDataset(ctx, arg.Sha256)
		if err != nil {
			return err
		}
		if existe {
			return ErrDatasetDuplicado
		}
		if err := q.CreateReportesHistoricos(ctx, sqlc.CreateReportesHistoricosParams{
			Ids:           ids,
			IncidenteIds:  incidenteIDs,
			Direcciones:   direcciones,
			Avistamientos: avistamientos,
			Fechas:        fechas,
		}); err != nil {
			return err
		}
		if err := q.CreateLocationsHistoricas(ctx, sqlc.CreateLocationsHistoricasParams{
			UserID:     arg.ActorID,
			ReporteIds: ids,
			Latitudes:  latitudes,
			Longitudes: longitudes,
		}); err != nil {
			return err
		}
		if err := q.CreateDatasetHistorico(ctx, sqlc.CreateDatasetHistoricoParams{ReporteIds: ids, Sha256: arg.Sha256}); err != nil {
			return err
		}
		return historial.Registrar(ctx, q, arg.ActorID, "riesgo.importar_dataset", "dataset_historico", arg.Sha256,
			map[string]any{"archivo": arg.Archivo, "reportes": n})
	})
	if err != nil {
		return Dataset{}, err
	}
	return Dataset{Sha256: arg.Sha256, Reportes: n}, nil
}

// EliminarDataset borra todos los reportes del archivo en una sola sentencia y
// lo registra en el historial. Si no había ninguno devuelve pgx.ErrNoRows.
func (s *Store) EliminarDataset(ctx context.Context, sha256 string, actorID uuid.UUID) error {
	return db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		n, err := q.DeleteDatasetHistorico(ctx, sha256)
		if err != nil {
			return err
		}
		if n == 0 {
			return pgx.ErrNoRows
		}
		return historial.Registrar(ctx, q, actorID, "riesgo.eliminar_dataset", "dataset_historico", sha256,
			map[string]any{"reportes": n})
	})
}
