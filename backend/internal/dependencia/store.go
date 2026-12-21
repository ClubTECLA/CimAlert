package dependencia

import (
	"context"
	"strings"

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
			dependencia.ID.String(), map[string]any{"nombre": dependencia.Nombre})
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
		// Bloquear la fila de la dependencia siempre que se cambie su estado
		// activo (tanto al activar como al desactivar), para serializar con
		// asignaciones de usuarios y desactivaciones concurrentes (FOR UPDATE
		// se mantiene hasta el commit).
		if arg.EstaActiva != nil {
			if _, err := q.LockDependenciaById(ctx, arg.ID); err != nil {
				if db.IsNotFound(err) {
					return ErrDependenciaNotFound
				}
				return err
			}
			// Solo al desactivar hay que verificar que no quede sin usuarios.
			if !*arg.EstaActiva {
				n, err := q.CountUsuariosByDependenciaId(ctx, &arg.ID)
				if err != nil {
					return err
				}
				if n > 0 {
					return ErrDependenciaTieneUsuarios
				}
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
			dependencia.ID.String(),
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
func (s *Store) DeleteDependenciaTx(ctx context.Context, id uuid.UUID, actorID uuid.UUID) error {
	return db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		// Bloquear la fila de la dependencia para serializar con asignaciones
		// de usuarios concurrentes (AsignarDependenciaUsuarioTx también la
		// bloquea con LockDependenciaById). Así el conteo de usuarios y el
		// DELETE son atómicos respecto a otras peticiones sobre la misma
		// dependencia, evitando que un asignamiento se meta entre medio y deje
		// una FK huérfana o un error de FK no mapeado (500).
		if _, err := q.LockDependenciaById(ctx, id); err != nil {
			if db.IsNotFound(err) {
				return pgx.ErrNoRows
			}
			return err
		}

		n, err := q.CountUsuariosByDependenciaId(ctx, &id)
		if err != nil {
			return err
		}
		if n > 0 {
			return ErrDependenciaTieneUsuarios
		}

		// Verificar que no tenga reportes asignados antes de borrar, para
		// devolver un error de dominio claro en lugar de una violación de FK
		// de base de datos (500 no mapeado).
		nReportes, err := q.CountReportesByDependenciaId(ctx, &id)
		if err != nil {
			return err
		}
		if nReportes > 0 {
			return ErrDependenciaTieneReportes
		}

		affected, err := q.DeleteDependencia(ctx, id)
		if err != nil {
			return err
		}
		if affected == 0 {
			return pgx.ErrNoRows
		}
		return historial.Registrar(ctx, q, actorID, "dependencia.borrar", "dependencia",
			id.String(), nil)
	})
}

// AsignarDependenciaUsuarioTx asigna una dependencia a un usuario (o la
// desasigna, con dependenciaID nil) dentro de una transacción. Verifica que
// el usuario exista y que la dependencia, si se asigna, exista y esté activa.
// No deja sin gerentes activos a la dependencia anterior si tiene reportes
// abiertos. Registra el cambio en el historial. Idempotente: si el usuario ya
// tiene esa dependencia, no escribe ni registra historial.
func (s *Store) AsignarDependenciaUsuarioTx(ctx context.Context, arg AsignarDependenciaUsuarioTxParams) (sqlc.User, error) {
	var usuario sqlc.User

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		// Serializar con CambiarRolTx (advisory lock de transacción) para que
		// una degradación del actor no pueda comprometerse entre la
		// revalidación y la mutación de membresía.
		if err := q.LockCambioRol(ctx); err != nil {
			return err
		}

		// Bloquear la fila del usuario para evitar carreras entre dos peticiones
		// que modifiquen la misma dependencia de usuario al mismo tiempo.
		u, err := q.GetUserByIDForUpdate(ctx, arg.UserID)
		if err != nil {
			if db.IsNotFound(err) {
				return ErrUsuarioNotFound
			}
			return err
		}

		// Revalidar que el actor siga siendo administrador activo dentro de la
		// transacción, bloqueando su fila (FOR UPDATE) para eliminar la ventana
		// TOCTOU con CambiarRolTx. Entre que el middleware admitió la petición
		// y esta obtiene el bloqueo, el actor pudo ser destituido.
		rolActor, err := q.GetUserRolNameForUpdate(ctx, arg.ActorID)
		if err != nil {
			if db.IsNotFound(err) {
				return ErrActorYaNoEsAdmin
			}
			return err
		}
		if !strings.EqualFold(rolActor.RolName, "admin") || rolActor.Suspendido {
			return ErrActorYaNoEsAdmin
		}

		// Idempotencia: si ya tiene esa dependencia, no hacer nada.
		if igualUUIDPtr(u.DependenciaID, arg.DependenciaID) {
			usuario = u
			return nil
		}

		// Si el usuario deja su dependencia actual (asigna nil o una diferente)
		// y es gerente de ella, verificar que no sea el último gerente elegible.
		// Una dependencia puede quedar sin gerente si no tiene reportes que
		// requieran dueño rutinario.
		if u.DependenciaID != nil && !igualUUIDPtr(u.DependenciaID, arg.DependenciaID) {
			rolNombre, err := q.GetRolNombreDeUsuario(ctx, arg.UserID)
			if err != nil {
				return err
			}
			if !strings.EqualFold(rolNombre, "ciudadano") {
				// Bloquear la fila de la dependencia origen antes de contar
				// gerentes elegibles y reportes, para serializar con
				// CreateReporte/AsignarDependenciaReporte (que también hacen
				// LockDependenciaById) y evitar dejar un reporte huérfano.
				if _, err := q.LockDependenciaById(ctx, *u.DependenciaID); err != nil {
					if !db.IsNotFound(err) {
						return err
					}
					// La dependencia ya no existe: no hay gerentes ni reportes
					// que proteger.
				} else {
					otrosElegibles, err := q.CountOtrosGerentesElegiblesByDependenciaId(ctx, sqlc.CountOtrosGerentesElegiblesByDependenciaIdParams{
						DependenciaID: u.DependenciaID,
						ID:            arg.UserID,
					})
					if err != nil {
						return err
					}
					if otrosElegibles == 0 {
						nReportes, err := q.CountReportesByDependenciaId(ctx, u.DependenciaID)
						if err != nil {
							return err
						}
						if nReportes > 0 {
							return ErrDependenciaSinGerentes
						}
					}
				}
			}
		}

		// Si se asigna una dependencia, verificar que exista y esté activa,
		// y que el usuario no sea ciudadano (un ciudadano no puede gestionar
		// reportes, así que no puede tener una dependencia asignada).
		if arg.DependenciaID != nil {
			// Un ciudadano no puede tener una dependencia asignada.
			rolNombre, err := q.GetRolNombreDeUsuario(ctx, arg.UserID)
			if err != nil {
				return err
			}
			if strings.EqualFold(rolNombre, "ciudadano") {
				return ErrUsuarioEsCiudadano
			}

			// Bloquear la fila de la dependencia destino (FOR UPDATE, se
			// mantiene hasta el commit) antes de chequear que esté activa, para
			// serializar con desactivaciones y borrados concurrentes.
			d, err := q.LockDependenciaById(ctx, *arg.DependenciaID)
			if err != nil {
				if db.IsNotFound(err) {
					return ErrDependenciaNotFound
				}
				return err
			}
			if !d.EstaActiva {
				return ErrDependenciaNotFound
			}
		}

		if err := ValidarQuedanGerentes(ctx, q, u); err != nil {
			return err
		}

		// Asignar (o desasignar, con nil).
		u, err = q.AsignarDependenciaUsuario(ctx, sqlc.AsignarDependenciaUsuarioParams{
			DependenciaID: arg.DependenciaID,
			ID:            arg.UserID,
		})
		if err != nil {
			return err
		}
		usuario = u

		return historial.Registrar(ctx, q, arg.ActorID, "dependencia.asignar_usuario", "usuario",
			arg.UserID.String(),
			map[string]any{"dependencia_id": arg.DependenciaID})
	})
	if err != nil {
		return sqlc.User{}, err
	}

	return usuario, nil
}

// DesasignarDependenciaUsuarioTx quita la dependencia de un usuario dentro de
// una transacción. Verifica que el usuario exista y que no deje sin gerentes
// activos a una dependencia con reportes abiertos. Idempotente: si el usuario
// ya no tiene dependencia, no escribe ni registra historial.
func (s *Store) DesasignarDependenciaUsuarioTx(ctx context.Context, userID uuid.UUID, actorID uuid.UUID) (sqlc.User, error) {
	var usuario sqlc.User

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		// Serializar con CambiarRolTx (advisory lock de transacción) para que
		// una degradación del actor no pueda comprometerse entre la
		// revalidación y la mutación de membresía.
		if err := q.LockCambioRol(ctx); err != nil {
			return err
		}

		// Bloquear la fila del actor y revalidar que siga siendo
		// administrador activo dentro de la transacción. FOR UPDATE se
		// mantiene hasta el commit, así que una degradación concurrente se
		// serializa después de esta operación o espera a que termine.
		rolActor, err := q.GetUserRolNameForUpdate(ctx, actorID)
		if err != nil {
			if db.IsNotFound(err) {
				return ErrActorYaNoEsAdmin
			}
			return err
		}
		if rolActor.Suspendido || !strings.EqualFold(rolActor.RolName, "admin") {
			return ErrActorYaNoEsAdmin
		}

		// Bloquear la fila del usuario objetivo para evitar carreras entre
		// dos peticiones que modifiquen la misma dependencia de usuario al
		// mismo tiempo (p. ej. dos remociones concurrentes que escriban ambas
		// el historial de remoción).
		u, err := q.GetUserByIDForUpdate(ctx, userID)
		if err != nil {
			if db.IsNotFound(err) {
				return ErrUsuarioNotFound
			}
			return err
		}

		// Idempotencia: si ya no tiene dependencia, no hacer nada.
		if u.DependenciaID == nil {
			usuario = u
			return nil
		}

		// Si el usuario es gerente de su dependencia, verificar que no sea el
		// último gerente elegible. Una dependencia puede quedar sin gerente
		// si no tiene reportes que requieran dueño rutinario.
		rolNombre, err := q.GetRolNombreDeUsuario(ctx, userID)
		if err != nil {
			return err
		}
		if !strings.EqualFold(rolNombre, "ciudadano") {
			// Bloquear la fila de la dependencia antes de contar gerentes
			// elegibles y reportes, para serializar con
			// CreateReporte/AsignarDependenciaReporte (que también hacen
			// LockDependenciaById) y evitar dejar un reporte huérfano.
			if _, err := q.LockDependenciaById(ctx, *u.DependenciaID); err != nil {
				if !db.IsNotFound(err) {
					return err
				}
				// La dependencia ya no existe: no hay gerentes ni reportes
				// que proteger.
			} else {
				otrosElegibles, err := q.CountOtrosGerentesElegiblesByDependenciaId(ctx, sqlc.CountOtrosGerentesElegiblesByDependenciaIdParams{
					DependenciaID: u.DependenciaID,
					ID:            userID,
				})
				if err != nil {
					return err
				}
				if otrosElegibles == 0 {
					nReportes, err := q.CountReportesByDependenciaId(ctx, u.DependenciaID)
					if err != nil {
						return err
					}
					if nReportes > 0 {
						return ErrDependenciaSinGerentes
					}
				}
			}
		}

		// Desasignar.
		u, err = q.DesasignarDependenciaUsuario(ctx, userID)
		if err != nil {
			return err
		}
		usuario = u

		return historial.Registrar(ctx, q, actorID, "dependencia.desasignar_usuario", "usuario",
			userID.String(), nil)
	})
	if err != nil {
		return sqlc.User{}, err
	}

	return usuario, nil
}

// ValidarQuedanGerentes devuelve ErrDependenciaSinGerentes si el usuario es el
// último gerente activo de su dependencia y esta tiene reportes abiertos: solo
// un admin podría gestionarlos. Sin reportes abiertos sí se permite, porque
// para desactivar o borrar una dependencia hay que quitarle todos los usuarios.
// Bloquea la fila de la dependencia (FOR UPDATE) antes de contar para evitar
// la carrera con CreateReporte/AsignarDependenciaReporte (que también hacen
// LockDependenciaById) y dejar un reporte huérfano sin gerente.
func ValidarQuedanGerentes(ctx context.Context, q *sqlc.Queries, u sqlc.User) error {
	suspendido := u.State.Valid && u.State.UserState == sqlc.UserStateSuspendido
	if u.DependenciaID == nil || suspendido {
		return nil // no se pierde un gerente que hoy pueda operar
	}
	// Bloquear la fila de la dependencia antes de contar gerentes y reportes,
	// para serializar con asignaciones y creaciones de reportes concurrentes.
	if _, err := q.LockDependenciaById(ctx, *u.DependenciaID); err != nil {
		if !db.IsNotFound(err) {
			return err
		}
		// La dependencia ya no existe: no hay gerentes ni reportes que proteger.
		return nil
	}
	otrosElegibles, err := q.CountOtrosGerentesElegiblesByDependenciaId(ctx, sqlc.CountOtrosGerentesElegiblesByDependenciaIdParams{
		DependenciaID: u.DependenciaID,
		ID:            u.ID,
	})
	if err != nil {
		return err
	}
	if otrosElegibles >= 1 {
		return nil // hay otros gerentes elegibles
	}
	abiertos, err := q.TieneReportesAbiertos(ctx, u.DependenciaID)
	if err != nil {
		return err
	}
	if abiertos {
		return ErrDependenciaSinGerentes
	}
	return nil
}

// igualUUIDPtr compara dos punteros a UUID por valor.
func igualUUIDPtr(a, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
