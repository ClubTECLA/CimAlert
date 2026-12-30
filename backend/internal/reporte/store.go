package reporte

import (
	"context"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/historial"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store expone las consultas que sqlc genera y añade las operaciones de
// reportes que necesitan más de una sentencia dentro de una transacción.
type Store struct {
	*sqlc.Queries
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{Queries: sqlc.New(pool), pool: pool}
}

// validarDependenciaActiva comprueba, dentro de la transacción que va a
// escribir, que la dependencia existe y sigue activa. El FOR UPDATE evita que
// un administrador la desactive entre esta comprobación y el INSERT/UPDATE.
func validarDependenciaActiva(ctx context.Context, q *sqlc.Queries, dependenciaID *uuid.UUID) error {
	if dependenciaID == nil {
		return nil
	}
	d, err := q.LockDependenciaById(ctx, *dependenciaID)
	if err != nil {
		if db.IsNotFound(err) {
			return ErrDependenciaNotFound
		}
		return err
	}
	if !d.EstaActiva {
		return ErrDependenciaInactiva
	}
	return nil
}

// puedeTocarReporteTx reporta si el usuario puede mutar el reporte dentro de
// la transacción que escribe. admin bypasa todo; un gestor (PuedeGestionar)
// toca reportes de su propia dependencia, o cualquier reporte sin
// dependencia o de una sin gerentes activos, que de otro modo solo podría
// atender un admin; un ciudadano o rol no gestor nunca. Devuelve false (sin
// error) cuando no está autorizado.
//
// El rol y la dependencia se leen de la base de datos dentro de la transacción
// con FOR SHARE, no se confía en el rol que trae el JWT. FOR SHARE permite
// que varias transacciones lean al mismo actor sin bloquearse entre sí,
// evitando 500 cuando dos peticiones tocan al mismo usuario (p. ej. borrar y
// asignar una dependencia a la vez). El orden de bloqueo es usuario ->
// dependencia -> reporte: quien la llama ya bloqueó al actor con
// bloquearActorTx antes que el reporte.
func puedeTocarReporteTx(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, reporteDependenciaID *uuid.UUID) (bool, error) {
	gestor, propio, err := permisosReporteTx(ctx, q, userID, reporteDependenciaID)
	if err != nil || !gestor || propio {
		return propio, err
	}
	// Reporte de otra dependencia: solo si ahí no hay quien lo atienda.
	n, err := q.CountGerentesByDependenciaId(ctx, reporteDependenciaID)
	if err != nil {
		return false, err
	}
	return n == 0, nil
}

// puedeEliminarReporteTx es puedeTocarReporteTx sin la excepción de las
// dependencias sin gerentes activos: borrar no se puede deshacer, así que un
// reporte asignado solo lo borra su dependencia o un admin.
func puedeEliminarReporteTx(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, reporteDependenciaID *uuid.UUID) (bool, error) {
	_, propio, err := permisosReporteTx(ctx, q, userID, reporteDependenciaID)
	return propio, err
}

// PuedeEliminarReporte reporta si el usuario puede borrar el reporte (o su
// multimedia) dentro de una transacción. admin bypasa todo; un gestor solo sus
// propios reportes o los que no tienen dependencia asignada. Un usuario de la
// dependencia B no puede borrar multimedia de un reporte de la dependencia A.
func (s *Store) PuedeEliminarReporte(ctx context.Context, userID uuid.UUID, reporteID uuid.UUID) (bool, error) {
	var reporteDependenciaID *uuid.UUID
	var puede bool

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := bloquearActorTx(ctx, q, userID); err != nil {
			return err
		}

		var err error
		reporteDependenciaID, err = q.GetDependenciaIdByReporteId(ctx, reporteID)
		if err != nil {
			return err
		}

		puede, err = puedeEliminarReporteTx(ctx, q, userID, reporteDependenciaID)
		return err
	})
	if err != nil {
		return false, err
	}

	return puede, nil
}

// PuedeEliminarReporteEnTx es como PuedeEliminarReporte pero usa una
// transacción ya iniciada (q). Así el check de permiso y el borrado del
// archivo/fila comparten el mismo row lock en el reporte, impidiendo que una
// reasignación concurrente de dependencia se cuele entre medio.
func (s *Store) PuedeEliminarReporteEnTx(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, reporteID uuid.UUID) (bool, error) {
	if err := bloquearActorTx(ctx, q, userID); err != nil {
		return false, err
	}

	reporteDependenciaID, err := q.GetDependenciaIdByReporteId(ctx, reporteID)
	if err != nil {
		return false, err
	}

	return puedeEliminarReporteTx(ctx, q, userID, reporteDependenciaID)
}

// permisosReporteTx dice si el usuario gestiona reportes (gestor) y si este en
// concreto le corresponde (propio): a un admin, todos; a un gestor, los de su
// dependencia y los que no tienen. Quien no gestiona nunca tiene propio.
func permisosReporteTx(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, reporteDependenciaID *uuid.UUID) (gestor, propio bool, err error) {
	actor, err := q.GetUserRolNameForShare(ctx, userID)
	if err != nil {
		if db.IsNotFound(err) {
			return false, false, nil
		}
		return false, false, err
	}
	if actor.Suspendido || !PuedeGestionar(actor.RolName) {
		return false, false, nil
	}
	propio = actor.RolName == "admin" ||
		reporteDependenciaID == nil ||
		igualUUIDPtr(actor.DependenciaID, reporteDependenciaID)
	return true, propio, nil
}

// bloquearActorTx bloquea la fila del actor (FOR SHARE) hasta el final de la
// transacción. Va antes de bloquear la dependencia y el reporte: quitarle la
// dependencia o el rol a un usuario bloquea primero al usuario y luego la
// dependencia, y con el orden contrario las dos transacciones se esperarían
// entre sí y una acabaría en 500.
func bloquearActorTx(ctx context.Context, q *sqlc.Queries, actorID uuid.UUID) error {
	_, err := q.GetUserRolNameForShare(ctx, actorID)
	if db.IsNotFound(err) {
		return ErrDependenciaSinPermiso
	}
	return err
}

// CreateReporte inserta un reporte con su ubicación inicial y asociación al
// usuario en la misma transacción. Devuelve el detalle completo leído dentro
// de la transacción para evitar un re-read post-commit que pueda fallar después
// de persistir el reporte (y su posible dependencia asignada).
func (s *Store) CreateReporte(ctx context.Context, arg CreateTxParams) (Detalle, error) {
	var detalle Detalle

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := validarDependenciaActiva(ctx, q, arg.Reporte.DependenciaID); err != nil {
			return err
		}
		reporte, err := q.CreateReporte(ctx, arg.Reporte)
		if err != nil {
			return err
		}

		if _, err = q.CreateLocation(ctx, sqlc.CreateLocationParams{
			ReporteID: reporte.ID,
			UserID:    arg.UserID,
			Latitude:  arg.Latitude,
			Longitude: arg.Longitude,
		}); err != nil {
			return err
		}

		if _, err = q.CreateUserReporte(ctx, sqlc.CreateUserReporteParams{
			UserID:    arg.UserID,
			ReporteID: reporte.ID,
		}); err != nil {
			return err
		}

		if err := historial.Registrar(ctx, q, arg.UserID, "reporte.crear", "reporte", reporte.ID.String(), nil); err != nil {
			return err
		}

		d, err := obtenerDetalleTx(ctx, q, reporte.ID)
		if err != nil {
			return err
		}
		detalle = d
		return nil
	})
	if err != nil {
		return Detalle{}, err
	}

	return detalle, nil
}

// CambiarHistorico marca o desmarca el reporte como histórico y lo registra
// en el historial, en la misma transacción. Chequea la autorización primero:
// si el usuario no tiene permiso sobre la dependencia, devuelve 403 aunque el
// valor solicitado ya sea el actual. Solo si está autorizado y no hay cambios
// reales, no escribe en la base de datos ni crea historial (idempotente).
func (s *Store) CambiarHistorico(ctx context.Context, arg CambiarHistoricoTxParams) error {
	return db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := bloquearActorTx(ctx, q, arg.ActorID); err != nil {
			return err
		}

		// Al reabrir, la dependencia se bloquea antes que el reporte, en el
		// mismo orden que CambiarRolTx: si a la vez se va su último gerente, o
		// ve el reporte abierto y no se va, o ya terminó de soltar los suyos.
		var dependenciaBloqueada *uuid.UUID
		if !arg.EsHistorico {
			var err error
			if dependenciaBloqueada, err = q.GetDependenciaIdByReporteId(ctx, arg.ID); err != nil {
				return err
			}
			if dependenciaBloqueada != nil {
				if err := q.LockDependencias(ctx, []uuid.UUID{*dependenciaBloqueada}); err != nil {
					return err
				}
			}
		}

		reporte, err := q.GetReporteForUpdate(ctx, arg.ID)
		if err != nil {
			return err // pgx.ErrNoRows, lo mapea IsNotFound en el service
		}

		// Autorización por dependencia dentro de la misma transacción, antes
		// de decidir si hay cambios reales.
		puede, err := puedeTocarReporteTx(ctx, q, arg.ActorID, reporte.DependenciaID)
		if err != nil {
			return err
		}
		if !puede {
			return ErrDependenciaSinPermiso
		}

		if reporte.EsHistorico == arg.EsHistorico {
			return nil
		}
		// Le cambiaron la dependencia mientras se esperaba el bloqueo.
		if !arg.EsHistorico && !igualUUIDPtr(reporte.DependenciaID, dependenciaBloqueada) {
			return ErrReporteModificado
		}

		if err := q.UpdateHistoricoReporte(ctx, sqlc.UpdateHistoricoReporteParams{
			ID:          arg.ID,
			EsHistorico: arg.EsHistorico,
		}); err != nil {
			return err
		}
		accion := "reporte.desmarcar_historico"
		if arg.EsHistorico {
			accion = "reporte.marcar_historico"
		}
		return historial.Registrar(ctx, q, arg.ActorID, accion, "reporte", arg.ID.String(), nil)
	})
}

// CambiarEstadoReporte actualiza el estado del reporte y registra el cambio
// (estado anterior y nuevo) en el historial, en la misma transacción.
// Devuelve ErrTransicionInvalida si el reporte no puede pasar de su
// estado actual al nuevo (ver ValidarTransicion).
func (s *Store) CambiarEstadoReporte(ctx context.Context, arg CambiarEstadoTxParams) (sqlc.Reporte, error) {
	var reporte sqlc.Reporte

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := bloquearActorTx(ctx, q, arg.ActorID); err != nil {
			return err
		}

		anterior, err := q.GetEstadoReporteForUpdate(ctx, arg.ID)
		if err != nil {
			return err // pgx.ErrNoRows, lo mapea IsNotFound en el service
		}

		// Se valida con la fila bloqueada para que dos cambios simultáneos no
		// partan los dos del mismo estado anterior.
		if err := ValidarTransicion(anterior, arg.Estado); err != nil {
			return err
		}

		// Autorización por dependencia dentro de la misma transacción.
		reporteDependenciaID, err := q.GetDependenciaIdByReporteId(ctx, arg.ID)
		if err != nil {
			return err
		}
		puede, err := puedeTocarReporteTx(ctx, q, arg.ActorID, reporteDependenciaID)
		if err != nil {
			return err
		}
		if !puede {
			return ErrDependenciaSinPermiso
		}

		if reporte, err = q.UpdateEstadoReporte(ctx, sqlc.UpdateEstadoReporteParams{
			ID:           arg.ID,
			EstadoActual: arg.Estado,
		}); err != nil {
			return err
		}

		return historial.Registrar(ctx, q, arg.ActorID, "reporte.cambiar_estado", "reporte", arg.ID.String(),
			map[string]string{"de": string(anterior), "a": string(arg.Estado)})
	})
	if err != nil {
		return sqlc.Reporte{}, err
	}

	return reporte, nil
}

// ActualizarTags reemplaza los tags que arg.UserID confirmó en el reporte por
// arg.TagIDs (o, con arg.Sumar, los agrega sin quitar ninguno) y registra lo
// agregado y lo quitado en el historial, en la misma transacción. Devuelve
// pgx.ErrNoRows si el reporte no existe y ErrTagInvalido si algún tag no es del
// catálogo del incidente del reporte. Los conteos y el score los recalcula el
// trigger trg_update_tag_counts.
func (s *Store) ActualizarTags(ctx context.Context, arg ActualizarTagsTxParams) error {
	// pgx manda un slice nil como NULL, y con NULL el DELETE no borraría nada.
	tagIDs := arg.TagIDs
	if tagIDs == nil {
		tagIDs = []int{}
	}

	return db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		// Antes de leer nada: el DELETE y el INSERT de abajo deben ver lo que
		// dejó la petición anterior del mismo usuario, ya confirmado.
		if err := q.LockTagsUsuario(ctx, sqlc.LockTagsUsuarioParams{
			ReporteID: arg.ReporteID,
			UserID:    arg.UserID,
		}); err != nil {
			return err
		}

		incidenteID, err := q.GetIncidenteIdByReporteId(ctx, arg.ReporteID)
		if err != nil {
			return err // pgx.ErrNoRows, lo mapea IsNotFound en el service
		}

		// Antes de validar y de escribir: si un admin está editando el
		// catálogo (pesos o tags eliminados), se espera a que termine y se
		// valida contra el catálogo nuevo. Ver LockTagsIncidenteCompartido.
		if err := q.LockTagsIncidenteCompartido(ctx, incidenteID); err != nil {
			return err
		}

		// Bloquear la fila del reporte para evitar que dos operaciones
		// simultáneas se pisuen mientras se editan las tags. Cualquier
		// usuario autenticado puede reemplazar sus propias confirmaciones de
		// tags, independientemente de la dependencia asignada al reporte.
		if _, err := q.GetReporteForUpdate(ctx, arg.ReporteID); err != nil {
			return err // pgx.ErrNoRows, lo mapea IsNotFound en el service
		}

		validos, err := q.CountTagsByIncidenteId(ctx, sqlc.CountTagsByIncidenteIdParams{
			IncidenteID: incidenteID,
			TagIds:      tagIDs,
		})
		if err != nil {
			return err
		}
		if validos != len(tagIDs) {
			return ErrTagInvalido
		}

		var quitados []int
		if !arg.Sumar {
			quitados, err = q.DeleteTagsUsuarioNotIn(ctx, sqlc.DeleteTagsUsuarioNotInParams{
				ReporteID: arg.ReporteID,
				AddedBy:   arg.UserID,
				TagIds:    tagIDs,
			})
			if err != nil {
				return err
			}
		}

		agregados, err := q.CreateTagsUsuario(ctx, sqlc.CreateTagsUsuarioParams{
			ReporteID: arg.ReporteID,
			AddedBy:   arg.UserID,
			TagIds:    tagIDs,
		})
		if err != nil {
			return err
		}

		// Repetir la misma petición no cambia nada: no ensucia el historial.
		if len(agregados) == 0 && len(quitados) == 0 {
			return nil
		}
		// sqlc devuelve nil sin filas; se guarda [] en vez de null.
		if agregados == nil {
			agregados = []int{}
		}
		if quitados == nil {
			quitados = []int{}
		}
		return historial.Registrar(ctx, q, arg.UserID, "reporte.actualizar_tags", "reporte", arg.ReporteID.String(),
			map[string][]int{"agregados": agregados, "quitados": quitados})
	})
}

// EliminarReporte borra el reporte (lo demás cae por ON DELETE CASCADE) y
// registra quién lo borró en el historial, en la misma transacción. Devuelve
// pgx.ErrNoRows si el reporte no existe.
func (s *Store) EliminarReporte(ctx context.Context, rol string, id, actorID uuid.UUID) error {
	return db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := bloquearActorTx(ctx, q, actorID); err != nil {
			return err
		}

		// Bloquear la fila del reporte para evitar que dos operaciones
		// simultáneas se pisuen, antes de verificar permisos y de borrar.
		reporte, err := q.GetReporteForUpdate(ctx, id)
		if err != nil {
			return err // pgx.ErrNoRows, lo mapea IsNotFound en el service
		}

		// Autorización por dependencia dentro de la misma transacción, antes
		// de borrar.
		puede, err := puedeEliminarReporteTx(ctx, q, actorID, reporte.DependenciaID)
		if err != nil {
			return err
		}
		if !puede {
			return ErrDependenciaSinPermiso
		}

		borrado, err := q.DeleteReporteById(ctx, id)
		if err != nil {
			return err // pgx.ErrNoRows, lo mapea IsNotFound en el service
		}
		return historial.Registrar(ctx, q, actorID, "reporte.eliminar", "reporte", id.String(),
			map[string]int{"incidente_id": borrado.IncidenteID})
	})
}

// AsignarDependenciaReporte asigna (o desasigna, con dependenciaID nil) la
// dependencia de un reporte y registra el cambio en el historial, en la misma
// transacción. Si el reporte ya tiene esa dependencia, no escribe ni registra
// historial (idempotente). Devuelve el detalle completo leído en la misma
// transacción para evitar un re-read post-commit que pueda fallar después de
// persistir el cambio. Devuelve pgx.ErrNoRows si el reporte no existe.
func (s *Store) AsignarDependenciaReporte(ctx context.Context, arg AsignarDependenciaTxParams) (Detalle, bool, error) {
	var detalle Detalle
	cambio := false

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := bloquearActorTx(ctx, q, arg.ActorID); err != nil {
			return err
		}

		// La dependencia destino se bloquea antes que el reporte, en el mismo
		// orden que CambiarHistorico y CambiarRolTx; al revés se esperarían
		// entre sí. Si existe y está activa se comprueba más abajo.
		if arg.DependenciaID != nil {
			if err := q.LockDependencias(ctx, []uuid.UUID{*arg.DependenciaID}); err != nil {
				return err
			}
		}

		reporte, err := q.GetReporteForUpdate(ctx, arg.ReporteID)
		if err != nil {
			return err // pgx.ErrNoRows
		}
		if !igualUUIDPtr(reporte.DependenciaID, arg.DependenciaIDEsperada) {
			return ErrDependenciaConflicto
		}

		// Precondición de concurrencia: si el cliente envió una versión
		// esperada y no coincide con el updated_at actual, alguien más ya
		// modificó el reporte. Rechazar con 409 para no sobrescribir.
		if arg.UpdatedAtEsperado != nil && !reporte.UpdatedAt.Equal(*arg.UpdatedAtEsperado) {
			return ErrReporteModificado
		}

		// Autorización por dependencia dentro de la misma transacción.
		puede, err := puedeTocarReporteTx(ctx, q, arg.ActorID, reporte.DependenciaID)
		if err != nil {
			return err
		}
		if !puede {
			return ErrDependenciaSinPermiso
		}

		if !igualUUIDPtr(reporte.DependenciaID, arg.DependenciaID) {
			if err := validarDependenciaActiva(ctx, q, arg.DependenciaID); err != nil {
				return err
			}
			if reporte, err = q.UpdateDependenciaReporte(ctx, sqlc.UpdateDependenciaReporteParams{
				ID:            arg.ReporteID,
				DependenciaID: arg.DependenciaID,
			}); err != nil {
				return err
			}
			if err := historial.Registrar(ctx, q, arg.ActorID, "reporte.asignar_dependencia", "reporte", arg.ReporteID.String(),
				map[string]any{"dependencia_id": arg.DependenciaID}); err != nil {
				return err
			}
			cambio = true
		}

		d, err := obtenerDetalleTx(ctx, q, arg.ReporteID)
		if err != nil {
			return err
		}
		detalle = d
		return nil
	})
	if err != nil {
		return Detalle{}, false, err
	}

	return detalle, cambio, nil
}

func igualUUIDPtr(a, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// obtenerDetalleTx arma el detalle del reporte dentro de una transacción.
func obtenerDetalleTx(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (Detalle, error) {
	row, err := q.GetReporteById(ctx, id)
	if err != nil {
		return Detalle{}, err
	}
	punto, err := q.GetPuntoOrigenByReporteId(ctx, id)
	if err != nil {
		return Detalle{}, err
	}
	rows, err := q.ListComentariosByReporteId(ctx, id)
	if err != nil {
		return Detalle{}, err
	}
	comentarios := make([]Comentario, 0, len(rows))
	for _, c := range rows {
		comentarios = append(comentarios, Comentario{
			ID: c.ID, ReporteID: c.ReporteID, UserID: c.UserID, Comentario: c.Comentario,
			CreatedAt: c.CreatedAt, Username: c.Username, RolName: c.RolName,
		})
	}
	multimedia, err := q.ListMultimediaByReporteId(ctx, id)
	if err != nil {
		return Detalle{}, err
	}
	if multimedia == nil {
		multimedia = []sqlc.Multimedia{}
	}
	tagRows, err := q.ListTagsByReporteId(ctx, id)
	if err != nil {
		return Detalle{}, err
	}
	tags := make([]TagConteo, 0, len(tagRows))
	for _, t := range tagRows {
		tags = append(tags, TagConteo{ID: t.ID, Nombre: t.Nombre, Count: t.Count})
	}
	locations, err := q.ListLocationsByReporteId(ctx, id)
	if err != nil {
		return Detalle{}, err
	}
	if locations == nil {
		locations = []sqlc.Location{}
	}
	return Detalle{
		Reporte:     row.Reporte,
		Titulo:      Titulo(row.IncidenteEtiqueta, row.Reporte.Direccion),
		Latitude:    punto.Latitude,
		Longitude:   punto.Longitude,
		Comentarios: comentarios,
		Multimedia:  multimedia,
		Tags:        tags,
		Locations:   locations,
	}, nil
}
