package usuario

import (
	"context"
	"fmt"
	"net/mail"
	"strings"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
)

// store es lo que Service necesita de Store.
type store interface {
	ListAllUsers(ctx context.Context) ([]sqlc.ListAllUsersRow, error)
	ListRoles(ctx context.Context) ([]sqlc.Role, error)
	GetUserByEmail(ctx context.Context, email *string) (sqlc.User, error)
}

type Service struct {
	store store
}

// NewService creates a user service backed by the given store.
func NewService(store store) *Service {
	return &Service{store: store}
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
