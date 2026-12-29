package usuario

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

// store es lo que Service necesita de Store.
type store interface {
	ListAllUsers(ctx context.Context) ([]sqlc.ListAllUsersRow, error)
	ListRoles(ctx context.Context) ([]sqlc.Role, error)
	GetUserByEmail(ctx context.Context, email *string) (sqlc.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (sqlc.User, error)
	GetRolByNombre(ctx context.Context, nombre string) (sqlc.Role, error)
	CambiarRolTx(ctx context.Context, arg CambiarRolTxParams) (sqlc.UpdateUserRolRow, *uuid.UUID, error)
	CreateRolTx(ctx context.Context, arg RolParams) (sqlc.Role, error)
	UpdateRolTx(ctx context.Context, arg UpdateRolTxParams) (sqlc.Role, error)
	DeleteRolTx(ctx context.Context, id int, actorId uuid.UUID) error
	GetRolByID(ctx context.Context, id int) (sqlc.Role, error)
	SuspenderUsuarioTx(ctx context.Context, actorID, userID uuid.UUID) error
	ReactivarUsuarioTx(ctx context.Context, actorID, userID uuid.UUID) error
}

// conexiones son las conexiones de tiempo real abiertas; las cumple
// realtime.Hub.
type conexiones interface {
	Expulsar(userID uuid.UUID)
}

type Service struct {
	store store
	// adminEmail es el ADMIN_EMAIL ya normalizado; vacío si no se definió.
	// A ese usuario nadie le puede cambiar el rol ni suspenderlo.
	adminEmail string
	// conexiones es nil si no hay tiempo real.
	conexiones conexiones
}

// ServiceOption ajusta NewService.
type ServiceOption func(*Service)

// WithConexiones hace que suspender a un usuario cierre sus conexiones de
// tiempo real.
func WithConexiones(c conexiones) ServiceOption {
	return func(s *Service) { s.conexiones = c }
}

// NewService creates a user service backed by the given store. adminEmail es
// el ADMIN_EMAIL del bootstrap: queda protegido en CambiarRol y Suspender.
func NewService(store store, adminEmail string, opts ...ServiceOption) *Service {
	s := &Service{store: store, adminEmail: normalizeEmail(adminEmail)}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// ListarUsuarios returns the store's user summaries, including roles and report
// counts. It preserves the store's ordering, nil results, and errors.
func (s *Service) ListarUsuarios(ctx context.Context) ([]sqlc.ListAllUsersRow, error) {
	return s.store.ListAllUsers(ctx)
}

// ListarRoles returns the roles catalog in the store's stable order
func (s *Service) ListarRoles(ctx context.Context) ([]sqlc.Role, error) {
	return s.store.ListRoles(ctx)
}

// BuscarUsuarioPorCorreo busca al usuario con ese email. La llave es la misma
// que usan registro y login (normalizeEmail), así que no distingue mayúsculas
// ni espacios alrededor y encuentra también emails guardados con la parte
// local entre comillas. ErrEmailInvalido si no es una dirección simple (sin
// nombre ni <>); ErrUsuarioNoEncontrado si nadie lo tiene.
func (s *Service) BuscarUsuarioPorCorreo(ctx context.Context, email string) (sqlc.User, error) {
	email = normalizeEmail(email)
	// ParseAddress solo valida: su Address quita las comillas de la parte
	// local y ya no coincidiría con lo guardado. Una dirección simple nunca
	// termina en '>'; la forma <...> sí, tenga nombre o no.
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Name != "" || strings.HasSuffix(email, ">") {
		return sqlc.User{}, ErrEmailInvalido
	}

	u, err := s.store.GetUserByEmail(ctx, &email)
	if db.IsNotFound(err) {
		return sqlc.User{}, ErrUsuarioNoEncontrado
	}
	if err != nil {
		return sqlc.User{}, fmt.Errorf("buscar usuario por correo: %w", err)
	}
	return u, nil
}

const nombreRolAdmin = "admin"

// CambiarRol cambia el rol de userID al rol llamado rolNombre, a nombre de
// actorID. Que el actor sea admin lo exige el middleware; aquí se impide que
// cambie su propio rol o el del admin de ADMIN_EMAIL.
func (s *Service) CambiarRol(ctx context.Context, actorID, userID uuid.UUID, rolNombre string) (UsuarioConRol, error) {
	if actorID == userID {
		return UsuarioConRol{}, ErrCambiarRolPropio
	}

	if s.adminEmail != "" {
		objetivo, err := s.store.GetUserByID(ctx, userID)
		if db.IsNotFound(err) {
			return UsuarioConRol{}, ErrUsuarioNoEncontrado
		}
		if err != nil {
			return UsuarioConRol{}, err
		}
		if objetivo.Email != nil && normalizeEmail(*objetivo.Email) == s.adminEmail {
			return UsuarioConRol{}, ErrCambiarRolAdminPrincipal
		}
	}

	rol, err := s.store.GetRolByNombre(ctx, strings.TrimSpace(rolNombre))
	if db.IsNotFound(err) {
		return UsuarioConRol{}, ErrRolIncorrecto
	}
	if err != nil {
		return UsuarioConRol{}, err
	}
	admin, err := s.store.GetRolByNombre(ctx, nombreRolAdmin)
	if err != nil {
		return UsuarioConRol{}, err
	}

	u, dependenciaID, err := s.store.CambiarRolTx(ctx, CambiarRolTxParams{
		UserID:     userID,
		RolID:      rol.ID,
		RolAdminID: admin.ID,
		RolNombre:  rol.Nombre,
		ActorID:    actorID,
	})
	if db.IsNotFound(err) {
		return UsuarioConRol{}, ErrUsuarioNoEncontrado
	}
	if err != nil {
		return UsuarioConRol{}, err // incluye ErrUltimoAdmin
	}

	return UsuarioConRol{
		ID:            u.ID,
		Email:         u.Email,
		Username:      u.Username,
		RolID:         u.RolID,
		RolNombre:     rol.Nombre,
		DependenciaID: dependenciaID,
	}, nil
}

// Suspender suspende la cuenta userID a nombre de actorID: sus tokens y
// sesiones dejan de servir y se cierran sus conexiones de tiempo real. No se
// puede suspender a uno mismo, al admin de ADMIN_EMAIL, a otro administrador ni
// al último usuario activo de una dependencia.
func (s *Service) Suspender(ctx context.Context, actorID, userID uuid.UUID) error {
	if actorID == userID {
		return ErrSuspenderPropio
	}

	if s.adminEmail != "" {
		objetivo, err := s.store.GetUserByID(ctx, userID)
		if db.IsNotFound(err) {
			return ErrUsuarioNoEncontrado
		}
		if err != nil {
			return err
		}
		if esCuentaProtegida(objetivo.Email, s.adminEmail) {
			return ErrSuspenderAdminPrincipal
		}
	}

	err := s.store.SuspenderUsuarioTx(ctx, actorID, userID)
	if db.IsNotFound(err) {
		return ErrUsuarioNoEncontrado
	}
	if err != nil {
		return err
	}

	// Después de confirmar la transacción: una conexión que se abra desde aquí
	// ya ve la cuenta suspendida.
	if s.conexiones != nil {
		s.conexiones.Expulsar(userID)
	}
	return nil
}

// Reactivar levanta la suspensión de userID a nombre de actorID. Los tokens y
// sesiones de antes no vuelven a servir.
func (s *Service) Reactivar(ctx context.Context, actorID, userID uuid.UUID) error {
	err := s.store.ReactivarUsuarioTx(ctx, actorID, userID)
	if db.IsNotFound(err) {
		return ErrUsuarioNoEncontrado
	}
	return err
}

func (s *Service) CrearRol(ctx context.Context, actorID uuid.UUID, nombre string) (sqlc.Role, error) {
	nuevo_nombre := strings.TrimSpace(nombre)
	if nuevo_nombre == "" || utf8.RuneCountInString(nuevo_nombre) > 50 {
		return sqlc.Role{}, ErrNombreRolInvalido
	}

	detalle, err := s.store.CreateRolTx(ctx, RolParams{
		ActorID: actorID,
		Nombre:  nuevo_nombre,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return sqlc.Role{}, ErrNombreRolDuplicado
		}
		return sqlc.Role{}, err
	}

	return detalle, nil
}

func (s *Service) ActualizarRol(ctx context.Context, actorID uuid.UUID, id int, nombre string) (sqlc.Role, error) {
	nuevo_nombre := strings.TrimSpace(nombre)
	if nuevo_nombre == "" || utf8.RuneCountInString(nuevo_nombre) > 50 {
		return sqlc.Role{}, ErrNombreRolInvalido
	}

	rol, err := s.store.GetRolByID(ctx, id)
	if err != nil {
		if db.IsNotFound(err) {
			return sqlc.Role{}, ErrRolInexistente
		}
		return sqlc.Role{}, err
	}

	if rol.Nombre == "ciudadano" || rol.Nombre == "admin" {
		return sqlc.Role{}, ErrRolProtegido
	}

	detalle, err := s.store.UpdateRolTx(ctx, UpdateRolTxParams{
		ID:      id,
		Nombre:  nuevo_nombre,
		ActorID: actorID,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return sqlc.Role{}, ErrNombreRolDuplicado
		}
		return sqlc.Role{}, err
	}

	return detalle, nil
}

func (s *Service) EliminarRol(ctx context.Context, actorID uuid.UUID, id int) error {
	rol, err := s.store.GetRolByID(ctx, id)
	if err != nil {
		if db.IsNotFound(err) {
			return ErrRolInexistente
		}
		return err
	}
	if rol.Nombre == "ciudadano" || rol.Nombre == "admin" {
		return ErrRolProtegido
	}

	return s.store.DeleteRolTx(ctx, id, actorID)
}
