package denuncia

import (
	"context"
	"strconv"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/historial"
	"github.com/ClubTECLA/cimalert/backend/internal/httperr"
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

// BorrarMotivo borra un motivo que ninguna denuncia usa y lo registra en el
// historial, en la misma transacción. Devuelve pgx.ErrNoRows si no existe y
// ErrMotivoReferenciado si alguna denuncia lo usa.
func (s *Store) BorrarMotivo(ctx context.Context, actorID uuid.UUID, id int) error {
	return db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := validarAutoridadGestion(ctx, actorID, q); err != nil {
			return err
		}
		nombre, err := q.DeleteMotivoDenuncia(ctx, id)
		if db.IsForeignKeyViolation(err, "comentario_denuncia_motivos_motivo_id_fkey") ||
			db.IsForeignKeyViolation(err, "multimedia_denuncia_motivos_motivo_id_fkey") {
			return ErrMotivoReferenciado
		}
		if err != nil {
			return err
		}
		return historial.Registrar(ctx, q, actorID, "motivo_denuncia.borrar", "motivo_denuncia", strconv.Itoa(id),
			map[string]any{"nombre": nombre})
	})
}

// validarAutoridadGestion revalida dentro de la transacción que el actor sigue
// siendo admin, el único que gestiona el catálogo de motivos. Bloquea su fila
// (FOR SHARE) hasta el final: si lo degradan a la vez, o el cambio de rol espera
// a que esto termine o esto ve el rol nuevo.
func validarAutoridadGestion(ctx context.Context, actorID uuid.UUID, q *sqlc.Queries) error {
	actor, err := q.GetUserRolNameForShare(ctx, actorID)
	if db.IsNotFound(err) {
		return ErrNoGestionaMotivos
	}
	if err != nil {
		return err
	}
	if actor.Suspendido || actor.RolName != rolAdmin {
		return ErrNoGestionaMotivos
	}
	return nil
}

// --- Denuncias --------------------------------------------------------------

// prepararDenuncia bloquea lo que la denuncia necesita que siga existiendo: el
// usuario, el reporte, el contenido (con bloquearContenido) y los motivos. Va
// siempre en ese orden, el mismo del borrado de cuentas y de reportes; al revés
// se esperarían entre sí y una petición acabaría en 500.
func prepararDenuncia(ctx context.Context, q *sqlc.Queries, arg CrearDenunciaParams, bloquearContenido func() error, noExiste error) error {
	actor, err := q.GetUserRolNameForShare(ctx, arg.UserID)
	if db.IsNotFound(err) {
		return httperr.ErrNoAutenticado // borró su cuenta mientras tanto
	}
	if err != nil {
		return err
	}
	if actor.Suspendido {
		return ErrUsuarioSuspendido
	}

	if _, err := q.LockReporteParaDenuncia(ctx, arg.ReporteID); err != nil {
		if db.IsNotFound(err) {
			return noExiste
		}
		return err
	}
	if err := bloquearContenido(); err != nil {
		if db.IsNotFound(err) {
			return noExiste
		}
		return err
	}

	activos, err := q.LockMotivosDenunciaActivos(ctx, arg.MotivoIDs)
	if err != nil {
		return err
	}
	if len(activos) != len(arg.MotivoIDs) {
		return ErrMotivoInvalido
	}
	return nil
}

// CrearDenunciaComentario registra la denuncia de un comentario. Si el usuario ya
// lo había denunciado, le agrega los motivos que falten y, si manda un detalle,
// reemplaza el anterior (vacío, lo borra); devuelve ErrDenunciaDuplicada si no
// hay motivos nuevos.
// Todo va en una transacción, con la respuesta leída dentro, para no responder
// un error después de haber guardado. arg.MotivoIDs no debe traer repetidos.
func (s *Store) CrearDenunciaComentario(ctx context.Context, arg CrearDenunciaParams) (DenunciaConMotivos, error) {
	var out DenunciaConMotivos

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := prepararDenuncia(ctx, q, arg, func() error {
			_, err := q.LockComentarioParaDenuncia(ctx, sqlc.LockComentarioParaDenunciaParams{
				ComentarioID: arg.ContenidoID,
				ReporteID:    arg.ReporteID,
			})
			return err
		}, ErrComentarioNotFound); err != nil {
			return err
		}

		accion := "comentario.denunciar"
		d, err := q.CreateComentarioDenuncia(ctx, sqlc.CreateComentarioDenunciaParams{
			ComentarioID: arg.ContenidoID,
			ReporteID:    arg.ReporteID,
			UserID:       arg.UserID,
			Detalle:      arg.Detalle,
		})
		existia := db.IsNotFound(err)
		if existia {
			accion = "comentario.ampliar_denuncia"
			d, err = q.GetComentarioDenunciaForUpdate(ctx, sqlc.GetComentarioDenunciaForUpdateParams{
				ComentarioID: arg.ContenidoID,
				UserID:       arg.UserID,
			})
		}
		if err != nil {
			return err
		}

		nuevos, err := q.CreateComentarioDenunciaMotivos(ctx, sqlc.CreateComentarioDenunciaMotivosParams{
			DenunciaID: d.ID,
			MotivoIds:  arg.MotivoIDs,
		})
		if err != nil {
			return err
		}
		if len(nuevos) == 0 {
			return ErrDenunciaDuplicada
		}
		if existia && arg.Detalle != nil {
			d.Detalle, err = q.UpdateComentarioDenunciaDetalle(ctx, sqlc.UpdateComentarioDenunciaDetalleParams{ID: d.ID, Detalle: *arg.Detalle})
			if err != nil {
				return err
			}
		}

		if err := historial.Registrar(ctx, q, arg.UserID, accion, "comentario_denuncia", strconv.Itoa(d.ID),
			map[string]any{"comentario_id": arg.ContenidoID, "motivos": nuevos}); err != nil {
			return err
		}

		motivos, err := q.ListMotivosDeDenunciaComentario(ctx, d.ID)
		if err != nil {
			return err
		}
		out = DenunciaConMotivos{
			ID:          d.ID,
			ContenidoID: d.ComentarioID,
			ReporteID:   d.ReporteID,
			UserID:      d.UserID,
			Detalle:     d.Detalle,
			CreatedAt:   d.CreatedAt,
		}
		for _, m := range motivos {
			out.Motivos = append(out.Motivos, MotivoItem{ID: m.ID, Nombre: m.Nombre})
		}
		return nil
	})
	if err != nil {
		return DenunciaConMotivos{}, err
	}

	return out, nil
}

// CrearDenunciaMultimedia registra la denuncia de un archivo multimedia. Si el usuario ya
// lo había denunciado, le agrega los motivos que falten y, si manda un detalle,
// reemplaza el anterior (vacío, lo borra); devuelve ErrDenunciaDuplicada si no
// hay motivos nuevos.
// Todo va en una transacción, con la respuesta leída dentro, para no responder
// un error después de haber guardado. arg.MotivoIDs no debe traer repetidos.
func (s *Store) CrearDenunciaMultimedia(ctx context.Context, arg CrearDenunciaParams) (DenunciaConMotivos, error) {
	var out DenunciaConMotivos

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := prepararDenuncia(ctx, q, arg, func() error {
			_, err := q.LockMultimediaParaDenuncia(ctx, sqlc.LockMultimediaParaDenunciaParams{
				MultimediaID: arg.ContenidoID,
				ReporteID:    arg.ReporteID,
			})
			return err
		}, ErrMultimediaNotFound); err != nil {
			return err
		}

		accion := "multimedia.denunciar"
		d, err := q.CreateMultimediaDenuncia(ctx, sqlc.CreateMultimediaDenunciaParams{
			MultimediaID: arg.ContenidoID,
			ReporteID:    arg.ReporteID,
			UserID:       arg.UserID,
			Detalle:      arg.Detalle,
		})
		existia := db.IsNotFound(err)
		if existia {
			accion = "multimedia.ampliar_denuncia"
			d, err = q.GetMultimediaDenunciaForUpdate(ctx, sqlc.GetMultimediaDenunciaForUpdateParams{
				MultimediaID: arg.ContenidoID,
				UserID:       arg.UserID,
			})
		}
		if err != nil {
			return err
		}

		nuevos, err := q.CreateMultimediaDenunciaMotivos(ctx, sqlc.CreateMultimediaDenunciaMotivosParams{
			DenunciaID: d.ID,
			MotivoIds:  arg.MotivoIDs,
		})
		if err != nil {
			return err
		}
		if len(nuevos) == 0 {
			return ErrDenunciaDuplicada
		}
		if existia && arg.Detalle != nil {
			d.Detalle, err = q.UpdateMultimediaDenunciaDetalle(ctx, sqlc.UpdateMultimediaDenunciaDetalleParams{ID: d.ID, Detalle: *arg.Detalle})
			if err != nil {
				return err
			}
		}

		if err := historial.Registrar(ctx, q, arg.UserID, accion, "multimedia_denuncia", strconv.Itoa(d.ID),
			map[string]any{"multimedia_id": arg.ContenidoID, "motivos": nuevos}); err != nil {
			return err
		}

		motivos, err := q.ListMotivosDeDenunciaMultimedia(ctx, d.ID)
		if err != nil {
			return err
		}
		out = DenunciaConMotivos{
			ID:          d.ID,
			ContenidoID: d.MultimediaID,
			ReporteID:   d.ReporteID,
			UserID:      d.UserID,
			Detalle:     d.Detalle,
			CreatedAt:   d.CreatedAt,
		}
		for _, m := range motivos {
			out.Motivos = append(out.Motivos, MotivoItem{ID: m.ID, Nombre: m.Nombre})
		}
		return nil
	})
	if err != nil {
		return DenunciaConMotivos{}, err
	}

	return out, nil
}

// estaActivoPG convierte un *bool a pgtype.Bool para sqlc (boolean nullable).
// Un nil se convierte en un valor no válido (NULL).
func estaActivoPG(v *bool) pgtype.Bool {
	if v == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *v, Valid: true}
}
