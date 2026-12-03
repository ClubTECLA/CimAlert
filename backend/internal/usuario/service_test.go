package usuario

import (
	"context"
	"errors"
	"testing"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// fakeUserStore implementa store en memoria para Service. Guarda el email
// con que se le llamó para comprobar la normalización.
type fakeUserStore struct {
	user     sqlc.User
	err      error
	called   bool
	gotEmail string
}

func (f *fakeUserStore) ListAllUsers(context.Context) ([]sqlc.ListAllUsersRow, error) {
	return nil, nil
}

func (f *fakeUserStore) ListRoles(context.Context) ([]sqlc.Role, error) {
	return nil, nil
}

func (f *fakeUserStore) GetUserByEmail(_ context.Context, email *string) (sqlc.User, error) {
	f.called = true
	f.gotEmail = *email
	return f.user, f.err
}

func TestService_BuscarUsuarioPorCorreo(t *testing.T) {
	t.Run("normaliza y encuentra", func(t *testing.T) {
		email := "foo@x.com"
		want := sqlc.User{ID: uuid.New(), Username: "foo", Email: &email}
		st := &fakeUserStore{user: want}

		got, err := NewService(st).BuscarUsuarioPorCorreo(t.Context(), "  Foo@X.com ")
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if st.gotEmail != "foo@x.com" {
			t.Errorf("store recibió %q, quería %q", st.gotEmail, "foo@x.com")
		}
		if got.ID != want.ID {
			t.Errorf("id = %v, quería %v", got.ID, want.ID)
		}
	})

	t.Run("parte local entre comillas", func(t *testing.T) {
		// Registro y login guardan el email tal cual (solo normalizado), con
		// comillas; la búsqueda debe usar la misma llave.
		st := &fakeUserStore{}

		if _, err := NewService(st).BuscarUsuarioPorCorreo(t.Context(), ` "John"@X.com `); err != nil {
			t.Fatalf("err = %v", err)
		}
		if want := `"john"@x.com`; st.gotEmail != want {
			t.Errorf("store recibió %q, quería %q", st.gotEmail, want)
		}
	})

	t.Run("sin usuario", func(t *testing.T) {
		st := &fakeUserStore{err: pgx.ErrNoRows}

		_, err := NewService(st).BuscarUsuarioPorCorreo(t.Context(), "nadie@x.com")
		if !errors.Is(err, ErrUsuarioNoEncontrado) {
			t.Errorf("err = %v, quería ErrUsuarioNoEncontrado", err)
		}
	})

	for _, in := range []string{"foo", "", "   ", "Ana <a@b.com>", "<a@b.com>"} {
		t.Run("inválido "+in, func(t *testing.T) {
			st := &fakeUserStore{}

			_, err := NewService(st).BuscarUsuarioPorCorreo(t.Context(), in)
			if !errors.Is(err, ErrEmailInvalido) {
				t.Errorf("err = %v, quería ErrEmailInvalido", err)
			}
			if st.called {
				t.Error("no debía consultar el store")
			}
		})
	}

	t.Run("error del store", func(t *testing.T) {
		storeErr := errors.New("conexión perdida")
		st := &fakeUserStore{err: storeErr}

		_, err := NewService(st).BuscarUsuarioPorCorreo(t.Context(), "foo@x.com")
		if !errors.Is(err, storeErr) {
			t.Errorf("err = %v, quería envolver %v", err, storeErr)
		}
		if errors.Is(err, ErrEmailInvalido) || errors.Is(err, ErrUsuarioNoEncontrado) {
			t.Errorf("err = %v, no debía ser un error de dominio", err)
		}
	})
}
