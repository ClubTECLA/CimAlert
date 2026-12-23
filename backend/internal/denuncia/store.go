package denuncia

import (
	"context"
	"strconv"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/historial"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store expone las consultas que sqlc genera y añade las operaciones de
// motivos y denuncias que necesitan más de una sentencia dentro de una
// transacción.
type Store struct {
	*sqlc.Queries
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{Queries: sqlc.New(pool), pool: pool}
}

// --- Catálogo de motivos ---------------------------------------------------

func (s *Store) ListarMotivos(ctx context.Context, incluirInactivos bool) ([]sqlc.MotivosDenuncium, error) {
	return s.Queries.ListMotivosDenuncia(ctx, incluirInactivos)
}

func (s *Store) ObtenerMotivo(ctx context.Context, id int) (sqlc.MotivosDenuncium, error) {
	return s.Queries.GetMotivoDenunciaById(ctx, id)
}

func (s *Store) CrearMotivoTx(ctx context.Context, actorID uuid.UUID, nombre string, descripcion *string) (sqlc.MotivosDenuncium, error) {
	var motivo sqlc.MotivosDenuncium

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := validarAutoridadGestion(ctx, actorID, q); err != nil {
			return err
		}
		var err error
		motivo, err = q.CreateMotivoDenuncia(ctx, sqlc.CreateMotivoDenunciaParams{
			Nombre:      nombre,
			Descripcion: descripcion,
		})
		if err != nil {
			return err
		}

		return historial.Registrar(ctx, q, actorID, "motivo_denuncia.crear", "motivo_denuncia", strconv.Itoa(motivo.ID),
			map[string]any{"nombre": motivo.Nombre})
	})
	if err != nil {
		return sqlc.MotivosDenuncium{}, err
	}

	return motivo, nil
}

func (s *Store) ActualizarMotivoTx(ctx context.Context, actorID uuid.UUID, id int, nombre *string, descripcion *string, estaActivo *bool) (sqlc.MotivosDenuncium, error) {
	var motivo sqlc.MotivosDenuncium

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := validarAutoridadGestion(ctx, actorID, q); err != nil {
			return err
		}
		var err error
		motivo, err = q.UpdateMotivoDenuncia(ctx, sqlc.UpdateMotivoDenunciaParams{
			ID:          id,
			Nombre:      nombre,
			Descripcion: descripcion,
			EstaActivo:  estaActivoPG(estaActivo),
		})
		if err != nil {
			return err
		}

		return historial.Registrar(ctx, q, actorID, "motivo_denuncia.actualizar", "motivo_denuncia", strconv.Itoa(motivo.ID),
			map[string]any{"nombre": nombre, "descripcion": descripcion, "esta_activo": estaActivo})
	})
	if err != nil {
		return sqlc.MotivosDenuncium{}, err
	}

	return motivo, nil
}

func (s *Store) BorrarMotivo(ctx context.Context, actorID uuid.UUID, id int) error {
	if err := validarAutoridadGestion(ctx, actorID, s.Queries); err != nil {
		return err
	}
	rowsAffected, err := s.Queries.DeleteMotivoDenuncia(ctx, id)
	if err != nil &&
		(db.IsForeignKeyViolation(err, "comentario_denuncia_motivos_motivo_id_fkey") ||
			db.IsForeignKeyViolation(err, "multimedia_denuncia_motivos_motivo_id_fkey")) {
		return ErrMotivoReferenciado
	}
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrMotivoNotFound
	}
	return nil
}

// validarAutoridadGestion revalida dentro del límite de escritura que el actor
// aún puede gestionar el catálogo de motivos. Evita que una petición admitida
// con rol de gestión siga escribiendo si el actor fue degradado a ciudadano
// entre el ingreso y la escritura.
func validarAutoridadGestion(ctx context.Context, actorID uuid.UUID, q *sqlc.Queries) error {
	rol, err := q.GetRolNombreDeUsuario(ctx, actorID)
	if err != nil {
		if db.IsNotFound(err) {
			return ErrNoGestionaMotivos
		}
		return err
	}
	if !PuedeGestionar(rol) {
		return ErrNoGestionaMotivos
	}
	return nil
}

func (s *Store) ListarMotivosPorIDs(ctx context.Context, motivoIDs []int) ([]sqlc.MotivosDenuncium, error) {
	return s.Queries.ListMotivosDenunciaByIds(ctx, motivoIDs)
}

// --- Denuncias de comentarios ---------------------------------------------

func (s *Store) ComentarioPerteneceAReporte(ctx context.Context, comentarioID int, reporteID uuid.UUID) error {
	_, err := s.Queries.GetComentarioPertenecienteAReporte(ctx, sqlc.GetComentarioPertenecienteAReporteParams{
		ComentarioID: comentarioID,
		ReporteID:    reporteID,
	})
	return err
}

func (s *Store) DenunciaComentarioPorUsuario(ctx context.Context, comentarioID int, userID uuid.UUID) (sqlc.ComentarioDenuncia, error) {
	return s.Queries.GetComentarioDenunciaByUsuario(ctx, sqlc.GetComentarioDenunciaByUsuarioParams{
		ComentarioID: comentarioID,
		UserID:       userID,
	})
}

func (s *Store) CrearDenunciaComentario(ctx context.Context, arg CrearDenunciaComentarioParams) (sqlc.ComentarioDenuncia, error) {
	var denuncia sqlc.ComentarioDenuncia

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var err error
		denuncia, err = q.CreateComentarioDenuncia(ctx, sqlc.CreateComentarioDenunciaParams{
			ComentarioID: arg.ComentarioID,
			ReporteID:    arg.ReporteID,
			UserID:       arg.UserID,
			Detalle:      arg.Detalle,
		})
		if err != nil {
			return err
		}

		if len(arg.MotivoIDs) > 0 {
			if err = q.CreateComentarioDenunciaMotivos(ctx, sqlc.CreateComentarioDenunciaMotivosParams{
				DenunciaID: denuncia.ID,
				MotivoIds:  arg.MotivoIDs,
			}); err != nil {
				return err
			}
		}

		return historial.Registrar(ctx, q, arg.UserID, "comentario.denunciar", "comentario_denuncia", strconv.Itoa(denuncia.ID),
			map[string]any{"comentario_id": arg.ComentarioID, "motivos": arg.MotivoIDs})
	})
	if err != nil {
		return sqlc.ComentarioDenuncia{}, err
	}

	return denuncia, nil
}

func (s *Store) ListarMotivosDenunciaComentario(ctx context.Context, denunciaID int) ([]sqlc.MotivosDenuncium, error) {
	return s.Queries.ListMotivosDeDenunciaComentario(ctx, denunciaID)
}

// --- Denuncias de multimedia ----------------------------------------------

func (s *Store) MultimediaPerteneceAReporte(ctx context.Context, multimediaID int, reporteID uuid.UUID) error {
	_, err := s.Queries.GetMultimediaDeReporte(ctx, sqlc.GetMultimediaDeReporteParams{
		ID:        multimediaID,
		ReporteID: reporteID,
	})
	return err
}

func (s *Store) DenunciaMultimediaPorUsuario(ctx context.Context, multimediaID int, userID uuid.UUID) (sqlc.MultimediaDenuncia, error) {
	return s.Queries.GetMultimediaDenunciaByUsuario(ctx, sqlc.GetMultimediaDenunciaByUsuarioParams{
		MultimediaID: multimediaID,
		UserID:       userID,
	})
}

func (s *Store) CrearDenunciaMultimedia(ctx context.Context, arg CrearDenunciaMultimediaParams) (sqlc.MultimediaDenuncia, error) {
	var denuncia sqlc.MultimediaDenuncia

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var err error
		denuncia, err = q.CreateMultimediaDenuncia(ctx, sqlc.CreateMultimediaDenunciaParams{
			MultimediaID: arg.MultimediaID,
			ReporteID:    arg.ReporteID,
			UserID:       arg.UserID,
			Detalle:      arg.Detalle,
		})
		if err != nil {
			return err
		}

		if len(arg.MotivoIDs) > 0 {
			if err = q.CreateMultimediaDenunciaMotivos(ctx, sqlc.CreateMultimediaDenunciaMotivosParams{
				DenunciaID: denuncia.ID,
				MotivoIds:  arg.MotivoIDs,
			}); err != nil {
				return err
			}
		}

		return historial.Registrar(ctx, q, arg.UserID, "multimedia.denunciar", "multimedia_denuncia", strconv.Itoa(denuncia.ID),
			map[string]any{"multimedia_id": arg.MultimediaID, "motivos": arg.MotivoIDs})
	})
	if err != nil {
		return sqlc.MultimediaDenuncia{}, err
	}

	return denuncia, nil
}

func (s *Store) ListarMotivosDenunciaMultimedia(ctx context.Context, denunciaID int) ([]sqlc.MotivosDenuncium, error) {
	return s.Queries.ListMotivosDeDenunciaMultimedia(ctx, denunciaID)
}

func (s *Store) AgregarMotivosDenunciaComentario(ctx context.Context, denunciaID int, motivoIDs []int) error {
	return s.Queries.CreateComentarioDenunciaMotivos(ctx, sqlc.CreateComentarioDenunciaMotivosParams{
		DenunciaID: denunciaID,
		MotivoIds:  motivoIDs,
	})
}

func (s *Store) AgregarMotivosDenunciaMultimedia(ctx context.Context, denunciaID int, motivoIDs []int) error {
	return s.Queries.CreateMultimediaDenunciaMotivos(ctx, sqlc.CreateMultimediaDenunciaMotivosParams{
		DenunciaID: denunciaID,
		MotivoIds:  motivoIDs,
	})
}

// estaActivoPG convierte un *bool a pgtype.Bool para sqlc (boolean nullable).
// Un nil se convierte en un valor no válido (NULL).
func estaActivoPG(v *bool) pgtype.Bool {
	if v == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *v, Valid: true}
}
