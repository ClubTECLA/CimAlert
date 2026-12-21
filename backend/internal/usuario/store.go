package usuario

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/dependencia"
	"github.com/ClubTECLA/cimalert/backend/internal/historial"
	"github.com/ClubTECLA/cimalert/backend/internal/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store expone las consultas que sqlc genera y añade las operaciones de
// usuarios que necesitan más de una sentencia dentro de una transacción.
type Store struct {
	*sqlc.Queries
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{Queries: sqlc.New(pool), pool: pool}
}

// CreateUserWithLocalProvider inserta el usuario y su proveedor de
// autenticación local en la misma transacción, para que nunca quede un
// usuario sin forma de autenticarse (o un auth_provider huérfano) si una de
// las dos falla.
func (s *Store) CreateUserWithLocalProvider(ctx context.Context, arg sqlc.CreateUserParams) (sqlc.User, error) {
	var user sqlc.User

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var err error
		if user, err = q.CreateUser(ctx, arg); err != nil {
			return err
		}
		if err = q.CreateLocalAuthProvider(ctx, user.ID); err != nil {
			return err
		}
		// El actor es el propio usuario: se registra a sí mismo.
		return historial.Registrar(ctx, q, user.ID, "usuario.registrar", "usuario", user.ID.String(), nil)
	})
	if err != nil {
		return sqlc.User{}, err
	}

	return user, nil
}

// CreatePinRecuperacion, en una transacción que bloquea la fila del usuario,
// revisa el límite por hora, borra los PIN expirados o usados del usuario,
// cancela los activos e inserta el nuevo. Devuelve false, sin crear nada, si
// el usuario ya llegó a arg.MaxPorHora.
func (s *Store) CreatePinRecuperacion(ctx context.Context, arg CreatePinTxParams) (bool, error) {
	creado := false
	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := q.LockUserByID(ctx, arg.UserID); err != nil {
			return err
		}
		n, err := q.CountPINsLastHourByUserID(ctx, arg.UserID)
		if err != nil {
			return err
		}
		if n >= arg.MaxPorHora {
			return nil
		}
		if err := q.DeleteUsedOrExpiredPINByUserID(ctx, arg.UserID); err != nil {
			return err
		}
		if err := q.CancelPINByUserID(ctx, arg.UserID); err != nil {
			return err
		}
		if err := q.CreatePIN(ctx, sqlc.CreatePINParams{
			UserID:    arg.UserID,
			PinHash:   arg.PinHash,
			ExpiresAt: arg.ExpiresAt,
		}); err != nil {
			return err
		}
		creado = true
		return nil
	})
	return creado, err
}

// ResetPasswordTx, en una transacción, guarda el nuevo password_hash, pone
// password_changed_at a la hora actual de la API, cierra el token de reset y
// revoca todas las sesiones del usuario.
// Devuelve ErrCodigoInvalido si el token ya se usó, se canceló o expiró.
func (s *Store) ResetPasswordTx(ctx context.Context, arg ResetPasswordTxParams) error {
	return db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		// Mismo orden de bloqueo que CreatePinRecuperacion (usuario, luego PIN) para no causar deadlock.
		if err := q.LockUserByID(ctx, arg.UserID); err != nil {
			return err
		}
		filas, err := q.ConsumeResetByID(ctx, arg.PinID)
		if err != nil {
			return err
		}
		if filas == 0 {
			return ErrCodigoInvalido
		}
		// Cierra todas las sesiones: quien cambió la contraseña puede estar echando a un intruso.
		if err := q.RevocarSesionesPorUserID(ctx, arg.UserID); err != nil {
			return err
		}
		changedAt := time.Now()
		if err := q.SetNewPasswordByUserID(ctx, sqlc.SetNewPasswordByUserIDParams{
			PasswordHash:      &arg.PasswordHash,
			PasswordChangedAt: &changedAt,
			ID:                arg.UserID,
		}); err != nil {
			return err
		}
		// El actor es el propio usuario: demostró con el PIN (vía el token) que controla su email.
		return historial.Registrar(ctx, q, arg.UserID, "usuario.recuperar_password", "usuario", arg.UserID.String(), nil)
	})
}

// Índices únicos que una petición concurrente con el mismo email o el mismo
// sub puede romper; LoginGoogleTx reintenta una vez si pasa.
const (
	uniqueEmail     = "users_email_key"
	uniqueGoogleSub = "auth_providers_provider_provider_id_key"
)

// erroresGoogle son los errores de dominio que LoginGoogleTx devuelve tal cual.
var erroresGoogle = []error{ErrUsuarioSuspendido, ErrGoogleEmailNoAdmitido, ErrGoogleCuentaDistinta, ErrGoogleVinculoNoPermitido}

// LoginGoogleTx inicia sesión con una identidad de Google ya verificada:
// encuentra la cuenta vinculada, vincula la cuenta local con el mismo email o
// crea una nueva (pasos 1 a 3 del plan técnico).
//
// Dos peticiones concurrentes pueden chocar en el UNIQUE de users.email (dos
// altas) o en el del sub (dos vínculos). La que pierde reintenta una vez y,
// como la otra ya terminó, encuentra la cuenta en el paso 1.
func (s *Store) LoginGoogleTx(ctx context.Context, p GoogleLoginParams) (GoogleLoginResult, error) {
	res, err := s.loginGoogleOnce(ctx, p)
	if err != nil && (db.IsUniqueViolationOn(err, uniqueEmail) || db.IsUniqueViolationOn(err, uniqueGoogleSub)) {
		res, err = s.loginGoogleOnce(ctx, p)
	}
	if err != nil {
		for _, e := range erroresGoogle {
			if errors.Is(err, e) {
				return GoogleLoginResult{}, err
			}
		}
		return GoogleLoginResult{}, fmt.Errorf("login google: %w", err)
	}
	return res, nil
}

func (s *Store) loginGoogleOnce(ctx context.Context, p GoogleLoginParams) (GoogleLoginResult, error) {
	var res GoogleLoginResult
	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		// Paso 1: la identidad de Google ya está vinculada.
		vinculado, err := q.GetUserWithRolByGoogleSub(ctx, &p.Sub)
		switch {
		case err == nil:
			if estaSuspendido(vinculado.User.State) {
				return ErrUsuarioSuspendido
			}
			res = GoogleLoginResult{User: vinculado.User, RolNombre: vinculado.RolName}
			return nil
		case !db.IsNotFound(err):
			return err
		}

		// Paso 2: antes de buscar por email, para no revelar si existe una
		// cuenta con un email del que Google no es la autoridad.
		if !emailAutoritativo(p.Email, p.HD) {
			return ErrGoogleEmailNoAdmitido
		}

		// Paso 3: la cuenta local con el mismo email, bloqueada.
		row, err := q.GetUserWithRolByEmailForUpdate(ctx, &p.Email)
		if db.IsNotFound(err) {
			return s.crearConGoogle(ctx, q, p, &res)
		}
		if err != nil {
			return err
		}

		googleID, err := q.GetGoogleProviderIDByUserID(ctx, row.User.ID)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		yaVinculado, quitarPassword, err := decidirVinculo(candidatoVinculo{
			Suspendido:            estaSuspendido(row.User.State),
			RolNombre:             row.RolName,
			RolDefault:            p.DefaultRoleName,
			GoogleProviderID:      googleID,
			PasswordChangedAtNulo: row.User.PasswordChangedAt == nil,
		}, p.Sub)
		if err != nil {
			return err
		}
		if yaVinculado {
			res = GoogleLoginResult{User: row.User, RolNombre: row.RolName}
			return nil
		}

		// Vincular.
		if err := q.CreateGoogleAuthProvider(ctx, sqlc.CreateGoogleAuthProviderParams{UserID: row.User.ID, ProviderID: &p.Sub}); err != nil {
			return err
		}
		if quitarPassword {
			// Viene de la API, no de now(), como en SetNewPasswordByUserID:
			// middleware.Auth la compara con el pwd_at del JWT.
			changedAt := time.Now()
			if row.User, err = q.RemovePasswordByUserID(ctx, sqlc.RemovePasswordByUserIDParams{ID: row.User.ID, PasswordChangedAt: &changedAt}); err != nil {
				return err
			}
			if err := q.DeleteLocalAuthProviderByUserID(ctx, row.User.ID); err != nil {
				return err
			}
			// Cierra los PIN, tokens de reset y sesiones que alguien más pudo abrir.
			if err := q.CancelPINByUserID(ctx, row.User.ID); err != nil {
				return err
			}
			if err := q.RevocarSesionesPorUserID(ctx, row.User.ID); err != nil {
				return err
			}
		}
		if err := historial.Registrar(ctx, q, row.User.ID, "usuario.vincular_google", "usuario", row.User.ID.String(),
			map[string]any{"password_removed": quitarPassword}); err != nil {
			return err
		}
		res = GoogleLoginResult{User: row.User, RolNombre: row.RolName, Linked: true, PasswordRemoved: quitarPassword}
		return nil
	})
	if err != nil {
		return GoogleLoginResult{}, err
	}
	return res, nil
}

// crearConGoogle crea la cuenta sin password y su vínculo con Google.
func (s *Store) crearConGoogle(ctx context.Context, q *sqlc.Queries, p GoogleLoginParams, res *GoogleLoginResult) error {
	if !p.AceptaTerminos {
		return ErrTerminosRequeridos
	}
	v := VersionTerminos
	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{Email: &p.Email, Username: p.Username, RolID: p.DefaultRoleID, PasswordHash: nil, TerminosVersion: &v})
	if err != nil {
		return err
	}
	if err := q.CreateGoogleAuthProvider(ctx, sqlc.CreateGoogleAuthProviderParams{UserID: user.ID, ProviderID: &p.Sub}); err != nil {
		return err
	}
	// El actor es el propio usuario: se registra a sí mismo.
	if err := historial.Registrar(ctx, q, user.ID, "usuario.registrar_google", "usuario", user.ID.String(), nil); err != nil {
		return err
	}
	*res = GoogleLoginResult{User: user, RolNombre: p.DefaultRoleName, Created: true}
	return nil
}

// CambiarRolTx cambia el rol de un usuario y lo registra en el historial, todo
// en una transacción. El lock global serializa los cambios de rol: sin él, dos
// admins que se degradan entre sí a la vez podrían dejar cero administradores.
func (s *Store) CambiarRolTx(ctx context.Context, arg CambiarRolTxParams) (sqlc.UpdateUserRolRow, error) {
	var u sqlc.UpdateUserRolRow

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := q.LockCambioRol(ctx); err != nil {
			return err
		}

		// El middleware validó al actor antes de esperar el lock; si lo
		// degradaron mientras tanto, ya no puede cambiar roles.
		rolActor, err := q.GetActiveUserRol(ctx, arg.ActorID)
		if db.IsNotFound(err) || (err == nil && rolActor != arg.RolAdminID) {
			return ErrCambiarRolNoPermitido
		}
		if err != nil {
			return err
		}

		objetivo, err := q.GetUserRolForNoKeyUpdate(ctx, arg.UserID)
		if err != nil {
			return err // pgx.ErrNoRows: el servicio lo traduce a 404
		}

		// Solo importa si se pierde un admin que hoy puede operar.
		if objetivo.RolID == arg.RolAdminID && !objetivo.Suspendido && arg.RolID != arg.RolAdminID {
			n, err := q.CountActiveUsersByRol(ctx, arg.RolAdminID)
			if err != nil {
				return err
			}
			if n <= 1 {
				return ErrUltimoAdmin
			}
		}

<<<<<<< HEAD
		// Leer datos completos del objetivo antes de mutar (para validar
		// gerentes y desasignar dependencia después).
		objetivoCompleto, err := q.GetUserByID(ctx, arg.UserID)
		if err != nil {
			return err
		}

		// Si el usuario deja de ser gerente y tiene una dependencia,
		// evitar que la dependencia se quede sin gerentes elegibles. Se
		// cuenta ANTES de cambiar el rol, así que el usuario objetivo aún
		// existe pero se excluye del conteo: si otrosElegibles == 0, el
		// objetivo es el último gerente.
		if strings.EqualFold(arg.RolNombre, "ciudadano") && objetivoCompleto.DependenciaID != nil {
			// Bloquear la fila de la dependencia antes de contar gerentes
			// elegibles y reportes, para serializar con
			// CreateReporte/AsignarDependenciaReporte (que también hacen
			// LockDependenciaById) y evitar dejar un reporte huérfano.
			if _, err := q.LockDependenciaById(ctx, *objetivoCompleto.DependenciaID); err != nil {
				if !db.IsNotFound(err) {
					return err
				}
				// La dependencia ya no existe: no hay gerentes ni reportes
				// que proteger.
			} else {
				otrosElegibles, err := q.CountOtrosGerentesElegiblesByDependenciaId(ctx, sqlc.CountOtrosGerentesElegiblesByDependenciaIdParams{
					DependenciaID: objetivoCompleto.DependenciaID,
					ID:            arg.UserID,
				})
				if err != nil {
					return err
				}
				if otrosElegibles == 0 {
					// Si no queda ningún otro gerente elegible, solo bloquear si
					// hay reportes en la dependencia que requieran un dueño
					// rutinario.
					nReportes, err := q.CountReportesByDependenciaId(ctx, objetivoCompleto.DependenciaID)
					if err != nil {
						return err
					}
					if nReportes > 0 {
						return ErrDependenciaSinGerentes
					}
				}
			}
		}

		u, err = q.UpdateUserRol(ctx, sqlc.UpdateUserRolParams{ID: arg.UserID, RolID: arg.RolID})
		if err != nil {
			return err
		}

=======
>>>>>>> main
		if objetivo.RolID == arg.RolID {
			// Mismo rol: nada que registrar.
			u, err = q.UpdateUserRol(ctx, sqlc.UpdateUserRolParams{ID: arg.UserID, RolID: arg.RolID})
			return err
		}

<<<<<<< HEAD
=======
		objetivoCompleto, err := q.GetUserByID(ctx, arg.UserID)
		if err != nil {
			return err
		}

		// Si el usuario deja de ser gerente y tiene una dependencia, evitar que
		// sus reportes abiertos se queden sin gerente. Se comprueba antes de
		// cambiarle el rol, así que él está incluido en el conteo. El bloqueo
		// cubre también la limpieza de abajo.
		if strings.EqualFold(arg.RolNombre, "ciudadano") && objetivoCompleto.DependenciaID != nil {
			if err := q.LockDependencias(ctx, []uuid.UUID{*objetivoCompleto.DependenciaID}); err != nil {
				return err
			}
			if err := dependencia.ValidarQuedanGerentes(ctx, q, objetivoCompleto); err != nil {
				return err
			}
		}

		u, err = q.UpdateUserRol(ctx, sqlc.UpdateUserRolParams{ID: arg.UserID, RolID: arg.RolID})
		if err != nil {
			return err
		}

>>>>>>> main
		// Si el usuario cambia a ciudadano, pierde su dependencia asignada.
		// Si era el único usuario de esa dependencia, sus reportes abiertos
		// quedan sin dependencia asignada.
		if strings.EqualFold(arg.RolNombre, "ciudadano") && objetivoCompleto.DependenciaID != nil {
			// Desasignar la dependencia del usuario: pasa a ciudadano y no
			// puede tener dependencia.
			if _, err = q.DesasignarDependenciaUsuario(ctx, arg.UserID); err != nil {
				return err
			}
<<<<<<< HEAD
			// La fila de la dependencia ya está bloqueada con FOR UPDATE desde
			// el chequeo de gerentes al inicio de la transacción (misma tx, el
			// lock se mantiene hasta el commit), así que no hay que volver a
			// bloquear. Contar usuarios y liberar reportes bajo ese mismo lock
			// para serializar con asignaciones concurrentes.
=======
			// Si era el único usuario de esa dependencia, desasignar sus reportes abiertos.
>>>>>>> main
			n, err := q.CountUsuariosByDependenciaId(ctx, objetivoCompleto.DependenciaID)
			if err != nil {
				return err
			}
			if n == 0 {
				if err = q.DesasignarReportesAbiertosPorDependencia(ctx, objetivoCompleto.DependenciaID); err != nil {
					return err
				}
			}
		}

		return historial.Registrar(ctx, q, arg.ActorID, "usuario.cambiar_rol", "usuario", arg.UserID.String(),
			map[string]any{"de": objetivo.RolID, "a": arg.RolID})
	})
	if err != nil {
		return sqlc.UpdateUserRolRow{}, err
	}
	return u, nil
}

func (s *Store) GetAuthState(ctx context.Context, userID uuid.UUID) (middleware.AuthState, error) {
	r, err := s.GetAuthStateByUserId(ctx, userID)
	if err != nil {
		return middleware.AuthState{}, err
	}
	return middleware.AuthState{PasswordChangedAt: r.PasswordChangedAt, Rol: r.RolName}, nil
}

// DeleteUserTx borra la cuenta y todo lo que el usuario aportó (comentarios,
// multimedia, etiquetas, ubicaciones, vínculos con reportes y sesiones). Los
// reportes se conservan. Devuelve las rutas de sus archivos para que el
// servicio los borre del disco una vez confirmada la transacción.
func (s *Store) DeleteUserTx(ctx context.Context, arg DeleteUserTxParams) ([]string, error) {
	var paths []string
	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		u, err := q.GetUserRolForUpdate(ctx, arg.UserID)
		if err != nil {
			return err // pgx.ErrNoRows: el servicio lo traduce a ErrUserNotFound
		}
		if u.RolID != arg.RolCiudadanoID {
			return ErrBorrarCuentaNoPermitido
		}

		// Una sola fila de historial. En el autoborrado el actor es la propia cuenta y todavía existe,
		// así que la clave foránea se cumple; AnonymizeHistorialByActorID la deja con actor NULL
		// más abajo. Si lo ordena un administrador, él queda como actor.
		actor, accion := arg.UserID, "usuario.borrar"
		if arg.ActorID != uuid.Nil {
			actor, accion = arg.ActorID, "usuario.eliminar"
		}
		if err := historial.Registrar(ctx, q, actor, accion, "usuario", arg.UserID.String(), nil); err != nil {
			return err
		}

		if paths, err = q.EnqueueArchivosPorBorrarByUserID(ctx, arg.UserID); err != nil {
			return err
		}
		if err := q.DeleteComentariosByUserID(ctx, arg.UserID); err != nil {
			return err
		}
		if err := q.DeleteMultimediaByUserID(ctx, arg.UserID); err != nil {
			return err
		}
		// Antes de quitar sus confirmaciones, como al confirmar tags: ver
		// LockTagsConfirmadosPorUsuario.
		if err := q.LockTagsConfirmadosPorUsuario(ctx, arg.UserID); err != nil {
			return err
		}
		if err := q.DeleteIncidenteTagsByUserID(ctx, arg.UserID); err != nil {
			return err
		}
		if err := q.DeleteLocationsByUserID(ctx, arg.UserID); err != nil {
			return err
		}
		if err := q.DeleteUsersReportsByUserID(ctx, arg.UserID); err != nil {
			return err
		}
		if err := q.AnonymizeHistorialByActorID(ctx, arg.UserID); err != nil {
			return err
		}
		// auth_providers, refresh_tokens, recovery_pins y notificaciones se van por cascade.
		_, err = q.DeleteUserByID(ctx, arg.UserID)
		return err
	})
	if err != nil {
		return nil, err
	}

	return paths, nil
}

func (s *Store) CreateRolTx(ctx context.Context, arg RolParams) (sqlc.Role, error) {
	detalle := sqlc.Role{}

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var err error
		if detalle, err = q.CreateRole(ctx, arg.Nombre); err != nil {
			return err
		}

		return historial.Registrar(ctx, q, arg.ActorID, "rol.crear", "rol", strconv.Itoa(detalle.ID),
			map[string]any{"nombre": detalle.Nombre})
	})
	if err != nil {
		return sqlc.Role{}, err
	}

	return detalle, nil
}

func (s *Store) UpdateRolTx(ctx context.Context, arg UpdateRolTxParams) (sqlc.Role, error) {
	var detalle sqlc.Role

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		anterior, err := q.GetRolByIDForUpdate(ctx, arg.ID)
		if err != nil {
			if db.IsNotFound(err) {
				return ErrRolInexistente
			}
			return err
		}

		detalle, err = q.UpdateRole(ctx, sqlc.UpdateRoleParams{
			ID:     arg.ID,
			Nombre: arg.Nombre,
		})
		if err != nil {
			return err
		}

		return historial.Registrar(ctx, q, arg.ActorID, "rol.actualizar", "rol", strconv.Itoa(arg.ID),
			map[string]any{"antes": anterior.Nombre, "despues": detalle.Nombre})
	})

	if err != nil {
		return sqlc.Role{}, err
	}

	return detalle, nil
}

func (s *Store) DeleteRolTx(ctx context.Context, id int, actorId uuid.UUID) error {
	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		detalle, err := q.GetRolByIDForUpdate(ctx, id)
		if err != nil {
			if db.IsNotFound(err) {
				return ErrRolInexistente
			}
			return err
		}

		rows, err := q.DeleteRole(ctx, id)
		if err != nil {
			if db.IsForeignKeyViolation(err, "users_rol_id_fkey") {
				return ErrRolEnUso
			}
			return err
		}

		if rows == 0 {
			return ErrRolInexistente
		}

		return historial.Registrar(ctx, q, actorId, "rol.eliminar", "rol", strconv.Itoa(id),
			map[string]any{"nombre": detalle.Nombre})
	})

	if err != nil {
		return err
	}

	return nil
}
