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
		// Se bloquea dentro de la tx para evitar carreras entre el chequeo y
		// el UPDATE (o un nuevo ligamiento de usuarios).
		if arg.EstaActiva != nil && !*arg.EstaActiva {
			if err := q.LockDependencias(ctx, []uuid.UUID{arg.ID}); err != nil {
				return err
			}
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
		// Bloquear antes de contar: si a la vez se le asigna un usuario, uno
		// espera al otro en vez de chocar con la clave foránea.
		if err := q.LockDependencias(ctx, []uuid.UUID{id}); err != nil {
			return err
		}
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
		// transacción. FOR SHARE no bloquea escrituras concurrentes sobre el
		// actor (evita 500 al borrar y asignar una dependencia a la vez), pero
		// sí serializa con CambiarRolTx que usa FOR UPDATE sobre la misma fila.
		rolActor, err := q.GetUserRolNameForShare(ctx, arg.ActorID)
		if err != nil {
			if db.IsNotFound(err) {
				return ErrActorYaNoEsAdmin
			}
			return err
		}
		if rolActor.Suspendido || !strings.EqualFold(rolActor.RolName, "admin") {
			return ErrActorYaNoEsAdmin
		}

		// Idempotencia: si ya tiene esa dependencia, no hacer nada.
		if igualUUIDPtr(u.DependenciaID, arg.DependenciaID) {
			usuario = u
			return nil
		}

		// Bloquear las dos dependencias: que nadie desactive la nueva ni quite
		// a otro gerente de la anterior entre los chequeos y el UPDATE.
		var ids []uuid.UUID
		for _, id := range []*uuid.UUID{u.DependenciaID, arg.DependenciaID} {
			if id != nil {
				ids = append(ids, *id)
			}
		}
		if err := q.LockDependencias(ctx, ids); err != nil {
			return err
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

			d, err := q.GetDependenciaActivaById(ctx, *arg.DependenciaID)
			if err != nil {
				if db.IsNotFound(err) {
					return ErrDependenciaNotFound
				}
				return err
			}
			_ = d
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

		// Bloquear la fila del usuario para evitar carreras entre dos peticiones
		// que modifiquen la misma dependencia de usuario al mismo tiempo (p. ej.
		// dos remociones concurrentes que escriban ambas el historial de remoción).
		u, err := q.GetUserByIDForUpdate(ctx, userID)
		if err != nil {
			if db.IsNotFound(err) {
				return ErrUsuarioNotFound
			}
			return err
		}

		// Revalidar que el actor siga siendo administrador activo dentro de la
		// transacción. FOR SHARE no bloquea escrituras concurrentes sobre el
		// actor (evita 500 al borrar y asignar una dependencia a la vez), pero
		// sí serializa con CambiarRolTx que usa FOR UPDATE sobre la misma fila.
		rolActor, err := q.GetUserRolNameForShare(ctx, actorID)
		if err != nil {
			if db.IsNotFound(err) {
				return ErrActorYaNoEsAdmin
			}
			return err
		}
		if rolActor.Suspendido || !strings.EqualFold(rolActor.RolName, "admin") {
			return ErrActorYaNoEsAdmin
		}

		// Idempotencia: si ya no tiene dependencia, no hacer nada.
		if u.DependenciaID == nil {
			usuario = u
			return nil
		}

		if err := q.LockDependencias(ctx, []uuid.UUID{*u.DependenciaID}); err != nil {
			return err
		}
		if err := ValidarQuedanGerentes(ctx, q, u); err != nil {
			return err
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
// Se llama antes de quitarlo o de bajarlo a ciudadano, con la dependencia ya
// bloqueada.
func ValidarQuedanGerentes(ctx context.Context, q *sqlc.Queries, u sqlc.User) error {
	suspendido := u.State.Valid && u.State.UserState == sqlc.UserStateSuspendido
	if u.DependenciaID == nil || suspendido {
		return nil // no se pierde un gerente que hoy pueda operar
	}
	n, err := q.CountGerentesByDependenciaId(ctx, u.DependenciaID)
	if err != nil {
		return err
	}
	if n > 1 {
		return nil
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
