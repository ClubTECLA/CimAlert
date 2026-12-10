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

	roles       map[string]sqlc.Role // GetRolByNombre busca aquí por nombre
	cambiarRow  sqlc.UpdateUserRolRow
	cambiarErr  error
	gotCambiar  CambiarRolTxParams
	cambiarCall bool

	byID    map[uuid.UUID]sqlc.User // GetUserByID busca aquí por id
	byIDErr error
}

func (f *fakeUserStore) GetUserByID(_ context.Context, id uuid.UUID) (sqlc.User, error) {
	if f.byIDErr != nil {
		return sqlc.User{}, f.byIDErr
	}
	u, ok := f.byID[id]
	if !ok {
		return sqlc.User{}, pgx.ErrNoRows
	}
	return u, nil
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

func (f *fakeUserStore) GetRolByNombre(_ context.Context, nombre string) (sqlc.Role, error) {
	r, ok := f.roles[nombre]
	if !ok {
		return sqlc.Role{}, pgx.ErrNoRows
	}
	return r, nil
}

func (f *fakeUserStore) CambiarRolTx(_ context.Context, arg CambiarRolTxParams) (sqlc.UpdateUserRolRow, error) {
	f.cambiarCall = true
	f.gotCambiar = arg
	return f.cambiarRow, f.cambiarErr
}

func TestService_BuscarUsuarioPorCorreo(t *testing.T) {
	t.Run("normaliza y encuentra", func(t *testing.T) {
		email := "foo@x.com"
		want := sqlc.User{ID: uuid.New(), Username: "foo", Email: &email}
		st := &fakeUserStore{user: want}

		got, err := NewService(st, "").BuscarUsuarioPorCorreo(t.Context(), "  Foo@X.com ")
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

		if _, err := NewService(st, "").BuscarUsuarioPorCorreo(t.Context(), ` "John"@X.com `); err != nil {
			t.Fatalf("err = %v", err)
		}
		if want := `"john"@x.com`; st.gotEmail != want {
			t.Errorf("store recibió %q, quería %q", st.gotEmail, want)
		}
	})

	t.Run("sin usuario", func(t *testing.T) {
		st := &fakeUserStore{err: pgx.ErrNoRows}

		_, err := NewService(st, "").BuscarUsuarioPorCorreo(t.Context(), "nadie@x.com")
		if !errors.Is(err, ErrUsuarioNoEncontrado) {
			t.Errorf("err = %v, quería ErrUsuarioNoEncontrado", err)
		}
	})

	for _, in := range []string{"foo", "", "   ", "Ana <a@b.com>", "<a@b.com>"} {
		t.Run("inválido "+in, func(t *testing.T) {
			st := &fakeUserStore{}

			_, err := NewService(st, "").BuscarUsuarioPorCorreo(t.Context(), in)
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

		_, err := NewService(st, "").BuscarUsuarioPorCorreo(t.Context(), "foo@x.com")
		if !errors.Is(err, storeErr) {
			t.Errorf("err = %v, quería envolver %v", err, storeErr)
		}
		if errors.Is(err, ErrEmailInvalido) || errors.Is(err, ErrUsuarioNoEncontrado) {
			t.Errorf("err = %v, no debía ser un error de dominio", err)
		}
	})
}

func rolesDePrueba() map[string]sqlc.Role {
	return map[string]sqlc.Role{
		"admin":     {ID: 1, Nombre: "admin"},
		"ciudadano": {ID: 2, Nombre: "ciudadano"},
	}
}

func TestService_CambiarRol(t *testing.T) {
	actor, objetivo := uuid.New(), uuid.New()

	t.Run("cambia el rol y pasa los ids correctos", func(t *testing.T) {
		st := &fakeUserStore{
			roles:      rolesDePrueba(),
			cambiarRow: sqlc.UpdateUserRolRow{ID: objetivo, Username: "ana", RolID: 2},
		}

		got, err := NewService(st, "").CambiarRol(t.Context(), actor, objetivo, " ciudadano ")
		if err != nil {
			t.Fatalf("CambiarRol() error = %v, want nil", err)
		}
		if got.RolNombre != "ciudadano" || got.ID != objetivo {
			t.Errorf("CambiarRol() = %+v, want rol ciudadano e id %v", got, objetivo)
		}
		want := CambiarRolTxParams{UserID: objetivo, RolID: 2, RolAdminID: 1, ActorID: actor}
		if st.gotCambiar != want {
			t.Errorf("CambiarRolTx recibió %+v, want %+v", st.gotCambiar, want)
		}
	})

	t.Run("no puede cambiar su propio rol", func(t *testing.T) {
		st := &fakeUserStore{roles: rolesDePrueba()}

		_, err := NewService(st, "").CambiarRol(t.Context(), actor, actor, "ciudadano")
		if !errors.Is(err, ErrCambiarRolPropio) {
			t.Errorf("CambiarRol() error = %v, want ErrCambiarRolPropio", err)
		}
		if st.cambiarCall {
			t.Error("no debía llamar a CambiarRolTx")
		}
	})

	t.Run("rol inexistente", func(t *testing.T) {
		st := &fakeUserStore{roles: rolesDePrueba()}

		_, err := NewService(st, "").CambiarRol(t.Context(), actor, objetivo, "superheroe")
		if !errors.Is(err, ErrRolInexistente) {
			t.Errorf("CambiarRol() error = %v, want ErrRolInexistente", err)
		}
		if st.cambiarCall {
			t.Error("no debía llamar a CambiarRolTx")
		}
	})

	t.Run("usuario inexistente", func(t *testing.T) {
		st := &fakeUserStore{roles: rolesDePrueba(), cambiarErr: pgx.ErrNoRows}

		_, err := NewService(st, "").CambiarRol(t.Context(), actor, objetivo, "ciudadano")
		if !errors.Is(err, ErrUsuarioNoEncontrado) {
			t.Errorf("CambiarRol() error = %v, want ErrUsuarioNoEncontrado", err)
		}
	})

	t.Run("propaga el último administrador", func(t *testing.T) {
		st := &fakeUserStore{roles: rolesDePrueba(), cambiarErr: ErrUltimoAdmin}

		_, err := NewService(st, "").CambiarRol(t.Context(), actor, objetivo, "ciudadano")
		if !errors.Is(err, ErrUltimoAdmin) {
			t.Errorf("CambiarRol() error = %v, want ErrUltimoAdmin", err)
		}
	})

	t.Run("error desconocido se propaga", func(t *testing.T) {
		boom := errors.New("boom")
		st := &fakeUserStore{roles: rolesDePrueba(), cambiarErr: boom}

		_, err := NewService(st, "").CambiarRol(t.Context(), actor, objetivo, "ciudadano")
		if !errors.Is(err, boom) {
			t.Errorf("CambiarRol() error = %v, want %v", err, boom)
		}
	})

	t.Run("no puede cambiar el rol del admin de ADMIN_EMAIL", func(t *testing.T) {
		email := "admin@x.com"
		st := &fakeUserStore{
			roles: rolesDePrueba(),
			byID:  map[uuid.UUID]sqlc.User{objetivo: {ID: objetivo, Email: &email}},
		}

		_, err := NewService(st, " Admin@X.com ").CambiarRol(t.Context(), actor, objetivo, "ciudadano")
		if !errors.Is(err, ErrCambiarRolAdminPrincipal) {
			t.Errorf("CambiarRol() error = %v, want ErrCambiarRolAdminPrincipal", err)
		}
		if st.cambiarCall {
			t.Error("no debía llamar a CambiarRolTx")
		}
	})

	t.Run("con ADMIN_EMAIL definido cambia el rol de otros usuarios", func(t *testing.T) {
		email := "ana@x.com"
		st := &fakeUserStore{
			roles:      rolesDePrueba(),
			byID:       map[uuid.UUID]sqlc.User{objetivo: {ID: objetivo, Email: &email}},
			cambiarRow: sqlc.UpdateUserRolRow{ID: objetivo, Username: "ana", RolID: 2},
		}

		if _, err := NewService(st, "admin@x.com").CambiarRol(t.Context(), actor, objetivo, "ciudadano"); err != nil {
			t.Fatalf("CambiarRol() error = %v, want nil", err)
		}
		if !st.cambiarCall {
			t.Error("debía llamar a CambiarRolTx")
		}
	})

	t.Run("con ADMIN_EMAIL definido, usuario inexistente", func(t *testing.T) {
		st := &fakeUserStore{roles: rolesDePrueba()}

		_, err := NewService(st, "admin@x.com").CambiarRol(t.Context(), actor, objetivo, "ciudadano")
		if !errors.Is(err, ErrUsuarioNoEncontrado) {
			t.Errorf("CambiarRol() error = %v, want ErrUsuarioNoEncontrado", err)
		}
	})
}
