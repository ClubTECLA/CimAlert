package usuario

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// fakeUserStore implementa store en memoria para Service.
type fakeUserStore struct {
	user     sqlc.User
	err      error
	called   bool
	gotEmail string

	roles       map[string]sqlc.Role
	cambiarRow  sqlc.UpdateUserRolRow
	cambiarDep  *uuid.UUID
	cambiarErr  error
	gotCambiar  CambiarRolTxParams
	cambiarCall bool

	byID    map[uuid.UUID]sqlc.User
	byIDErr error

	byRolID    map[int]sqlc.Role
	byRolIDErr error

	createRol     sqlc.Role
	createRolErr  error
	createRolArg  RolParams
	createRolCall bool

	updateRol     sqlc.Role
	updateRolErr  error
	updateRolArg  UpdateRolTxParams
	updateRolCall bool

	deleteRolErr   error
	deleteRolCall  bool
	gotDeleteID    int
	gotDeleteActor uuid.UUID

	suspenderErr error
	suspendidos  []uuid.UUID
	reactivarErr error
	reactivados  []uuid.UUID
	gotSuspActor uuid.UUID
}

func (f *fakeUserStore) SuspenderUsuarioTx(_ context.Context, actorID, userID uuid.UUID) error {
	f.gotSuspActor = actorID
	f.suspendidos = append(f.suspendidos, userID)
	return f.suspenderErr
}

func (f *fakeUserStore) ReactivarUsuarioTx(_ context.Context, actorID, userID uuid.UUID) error {
	f.gotSuspActor = actorID
	f.reactivados = append(f.reactivados, userID)
	return f.reactivarErr
}

type conexionesFalsas struct{ expulsados []uuid.UUID }

func (c *conexionesFalsas) Expulsar(userID uuid.UUID) {
	c.expulsados = append(c.expulsados, userID)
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

func (f *fakeUserStore) GetRolByID(_ context.Context, id int) (sqlc.Role, error) {
	if f.byRolIDErr != nil {
		return sqlc.Role{}, f.byRolIDErr
	}

	rol, ok := f.byRolID[id]
	if !ok {
		return sqlc.Role{}, pgx.ErrNoRows
	}

	return rol, nil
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

func (f *fakeUserStore) CambiarRolTx(_ context.Context, arg CambiarRolTxParams) (sqlc.UpdateUserRolRow, *uuid.UUID, error) {
	f.cambiarCall = true
	f.gotCambiar = arg
	return f.cambiarRow, f.cambiarDep, f.cambiarErr
}

func (f *fakeUserStore) CreateRolTx(_ context.Context, arg RolParams) (sqlc.Role, error) {
	f.createRolCall = true
	f.createRolArg = arg
	return f.createRol, f.createRolErr
}

func (f *fakeUserStore) UpdateRolTx(_ context.Context, arg UpdateRolTxParams) (sqlc.Role, error) {
	f.updateRolCall = true
	f.updateRolArg = arg
	return f.updateRol, f.updateRolErr
}

func (f *fakeUserStore) DeleteRolTx(_ context.Context, id int, actorID uuid.UUID) error {
	f.deleteRolCall = true
	f.gotDeleteID = id
	f.gotDeleteActor = actorID
	return f.deleteRolErr
}

func rolesDePrueba() map[string]sqlc.Role {
	return map[string]sqlc.Role{
		"admin":     {ID: 1, Nombre: "admin"},
		"ciudadano": {ID: 2, Nombre: "ciudadano"},
	}
}

func rolPorIDDePrueba() map[int]sqlc.Role {
	return map[int]sqlc.Role{
		3: {ID: 3, Nombre: "proteccion_civil"},
	}
}

func errorUnicidadDePrueba() error {
	return &pgconn.PgError{
		Code: "23505",
	}
}

func TestService_Suspender(t *testing.T) {
	actor, objetivo := uuid.New(), uuid.New()
	correoAdmin, correoOtro := "admin@x.com", "otro@x.com"
	errBase := errors.New("base caída")

	casos := []struct {
		nombre     string
		objetivo   uuid.UUID
		store      *fakeUserStore
		want       error
		llamaStore bool
		expulsa    bool
	}{
		{"suspende y expulsa", objetivo, &fakeUserStore{byID: map[uuid.UUID]sqlc.User{objetivo: {ID: objetivo, Email: &correoOtro}}}, nil, true, true},
		{"a sí mismo", actor, &fakeUserStore{}, ErrSuspenderPropio, false, false},
		{"al administrador principal", objetivo, &fakeUserStore{byID: map[uuid.UUID]sqlc.User{objetivo: {ID: objetivo, Email: &correoAdmin}}}, ErrSuspenderAdminPrincipal, false, false},
		{"no existe", objetivo, &fakeUserStore{}, ErrUsuarioNoEncontrado, false, false},
		{"falla al leer", objetivo, &fakeUserStore{byIDErr: errBase}, errBase, false, false},
		{"la transacción lo rechaza", objetivo, &fakeUserStore{
			byID:         map[uuid.UUID]sqlc.User{objetivo: {ID: objetivo}},
			suspenderErr: ErrUltimoDeDependencia,
		}, ErrUltimoDeDependencia, true, false},
		{"borrado antes de la transacción", objetivo, &fakeUserStore{
			byID:         map[uuid.UUID]sqlc.User{objetivo: {ID: objetivo}},
			suspenderErr: pgx.ErrNoRows,
		}, ErrUsuarioNoEncontrado, true, false},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			con := &conexionesFalsas{}
			svc := NewService(c.store, " Admin@X.com ", WithConexiones(con))

			if err := svc.Suspender(t.Context(), actor, c.objetivo); !errors.Is(err, c.want) {
				t.Errorf("Suspender() error = %v, quería %v", err, c.want)
			}
			if got := len(c.store.suspendidos) == 1; got != c.llamaStore {
				t.Errorf("llamó a la transacción = %v, quería %v", got, c.llamaStore)
			}
			if got := len(con.expulsados) == 1; got != c.expulsa {
				t.Errorf("expulsó = %v, quería %v", got, c.expulsa)
			}
		})
	}
}

// Sin ADMIN_EMAIL ni tiempo real también funciona.
func TestService_SuspenderSinOpciones(t *testing.T) {
	st := &fakeUserStore{}
	if err := NewService(st, "").Suspender(t.Context(), uuid.New(), uuid.New()); err != nil {
		t.Errorf("Suspender() error = %v", err)
	}
}

func TestService_Reactivar(t *testing.T) {
	for _, c := range []struct {
		nombre string
		err    error
		want   error
	}{
		{"reactiva", nil, nil},
		{"no existe", pgx.ErrNoRows, ErrUsuarioNoEncontrado},
		{"actor degradado", ErrSuspenderNoPermitido, ErrSuspenderNoPermitido},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			st := &fakeUserStore{reactivarErr: c.err}
			if err := NewService(st, "").Reactivar(t.Context(), uuid.New(), uuid.New()); !errors.Is(err, c.want) {
				t.Errorf("Reactivar() error = %v, quería %v", err, c.want)
			}
		})
	}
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
		want := CambiarRolTxParams{UserID: objetivo, RolID: 2, RolAdminID: 1, RolNombre: "ciudadano", ActorID: actor}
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
		if !errors.Is(err, ErrRolIncorrecto) {
			t.Errorf("CambiarRol() error = %v, want ErrRolIncorrecto", err)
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

func TestService_CrearRol(t *testing.T) {
	actor := uuid.New()

	t.Run("crea el rol y normaliza el nombre", func(t *testing.T) {
		st := &fakeUserStore{
			createRol: sqlc.Role{ID: 3, Nombre: "proteccion_civil"},
		}

		got, err := NewService(st, "").CrearRol(t.Context(), actor, " proteccion_civil ")
		if err != nil {
			t.Fatalf("CrearRol() error = %v", err)
		}

		if got.ID != 3 || got.Nombre != "proteccion_civil" {
			t.Errorf("CrearRol() = %+v", got)
		}

		want := RolParams{ActorID: actor, Nombre: "proteccion_civil"}
		if st.createRolArg != want {
			t.Errorf("CreateRolTx recibió %+v, want %+v", st.createRolArg, want)
		}
		if !st.createRolCall {
			t.Error("debía llamar a CreateRolTx")
		}
	})

	t.Run("nombre vacío", func(t *testing.T) {
		st := &fakeUserStore{}

		_, err := NewService(st, "").CrearRol(t.Context(), actor, "   ")
		if !errors.Is(err, ErrNombreRolInvalido) {
			t.Errorf("error = %v, want ErrNombreRolInvalido", err)
		}
		if st.createRolCall {
			t.Error("no debía llamar a CreateRolTx")
		}
	})

	t.Run("nombre demasiado largo", func(t *testing.T) {
		st := &fakeUserStore{}

		_, err := NewService(st, "").CrearRol(t.Context(), actor, strings.Repeat("a", 256))
		if !errors.Is(err, ErrNombreRolInvalido) {
			t.Errorf("error = %v, want ErrNombreRolInvalido", err)
		}
		if st.createRolCall {
			t.Error("no debía llamar a CreateRolTx")
		}
	})

	t.Run("nombre duplicado", func(t *testing.T) {
		st := &fakeUserStore{createRolErr: errorUnicidadDePrueba()}

		_, err := NewService(st, "").CrearRol(t.Context(), actor, "admin")
		if !errors.Is(err, ErrNombreRolDuplicado) {
			t.Errorf("error = %v, want ErrNombreRolDuplicado", err)
		}
	})

	t.Run("error desconocido", func(t *testing.T) {
		boom := errors.New("conexión perdida")
		st := &fakeUserStore{createRolErr: boom}

		_, err := NewService(st, "").CrearRol(t.Context(), actor, "nuevo")
		if !errors.Is(err, boom) {
			t.Errorf("error = %v, want %v", err, boom)
		}
	})
}

func TestService_ActualizarRol(t *testing.T) {
	actor := uuid.New()

	t.Run("actualiza y normaliza el nombre", func(t *testing.T) {
		st := &fakeUserStore{
			byRolID: rolPorIDDePrueba(),
			updateRol: sqlc.Role{
				ID:     3,
				Nombre: "proteccion_civil",
			},
		}

		got, err := NewService(st, "").ActualizarRol(t.Context(), actor, 3, " proteccion_civil ")
		if err != nil {
			t.Fatalf("ActualizarRol() error = %v", err)
		}

		if got.Nombre != "proteccion_civil" || got.ID != 3 {
			t.Errorf("ActualizarRol() = %+v", got)
		}

		want := UpdateRolTxParams{
			ID:      3,
			Nombre:  "proteccion_civil",
			ActorID: actor,
		}
		if st.updateRolArg != want {
			t.Errorf("UpdateRolTx recibió %+v, want %+v", st.updateRolArg, want)
		}
		if !st.updateRolCall {
			t.Error("debía llamar a UpdateRolTx")
		}
	})

	t.Run("nombre vacío", func(t *testing.T) {
		st := &fakeUserStore{}

		_, err := NewService(st, "").ActualizarRol(t.Context(), actor, 3, " ")
		if !errors.Is(err, ErrNombreRolInvalido) {
			t.Errorf("error = %v, want ErrNombreRolInvalido", err)
		}
		if st.updateRolCall {
			t.Error("no debía llamar a UpdateRolTx")
		}
	})

	t.Run("nombre demasiado largo", func(t *testing.T) {
		st := &fakeUserStore{}

		_, err := NewService(st, "").ActualizarRol(
			t.Context(), actor, 3, strings.Repeat("a", 256),
		)
		if !errors.Is(err, ErrNombreRolInvalido) {
			t.Errorf("error = %v, want ErrNombreRolInvalido", err)
		}
		if st.updateRolCall {
			t.Error("no debía llamar a UpdateRolTx")
		}
	})

	t.Run("nombre duplicado", func(t *testing.T) {
		st := &fakeUserStore{
			byRolID:      rolPorIDDePrueba(),
			updateRolErr: errorUnicidadDePrueba(),
		}

		_, err := NewService(st, "").ActualizarRol(t.Context(), actor, 3, "admin")
		if !errors.Is(err, ErrNombreRolDuplicado) {
			t.Errorf("error = %v, want ErrNombreRolDuplicado", err)
		}
	})

	t.Run("rol inexistente", func(t *testing.T) {
		st := &fakeUserStore{}

		_, err := NewService(st, "").ActualizarRol(t.Context(), actor, 3, "nuevo")
		if !errors.Is(err, ErrRolInexistente) {
			t.Errorf("error = %v, want ErrRolInexistente", err)
		}
		if st.updateRolCall {
			t.Error("no debía llamar a UpdateRolTx")
		}
	})

	t.Run("error desconocido", func(t *testing.T) {
		boom := errors.New("conexión perdida")
		st := &fakeUserStore{
			byRolID:      rolPorIDDePrueba(),
			updateRolErr: boom,
		}

		_, err := NewService(st, "").ActualizarRol(t.Context(), actor, 3, "nuevo")
		if !errors.Is(err, boom) {
			t.Errorf("error = %v, want %v", err, boom)
		}
	})
}

func TestService_EliminarRol(t *testing.T) {
	actor := uuid.New()
	rolID := 3

	t.Run("elimina el rol correctamente", func(t *testing.T) {
		st := &fakeUserStore{
			byRolID: rolPorIDDePrueba(),
		}

		err := NewService(st, "").EliminarRol(t.Context(), actor, rolID)
		if err != nil {
			t.Fatalf("EliminarRol() error = %v, want nil", err)
		}

		if !st.deleteRolCall {
			t.Fatal("debía llamar a DeleteRolTx")
		}

		if st.gotDeleteID != rolID {
			t.Errorf("ID recibido = %d, want %d", st.gotDeleteID, rolID)
		}

		if st.gotDeleteActor != actor {
			t.Errorf("actor recibido = %v, want %v", st.gotDeleteActor, actor)
		}
	})

	t.Run("no permite eliminar admin", func(t *testing.T) {
		st := &fakeUserStore{
			byRolID: map[int]sqlc.Role{
				1: {ID: 1, Nombre: "admin"},
			},
		}

		err := NewService(st, "").EliminarRol(t.Context(), actor, 1)
		if !errors.Is(err, ErrRolProtegido) {
			t.Errorf("EliminarRol() error = %v, want ErrRolProtegido", err)
		}
		if st.deleteRolCall {
			t.Error("no debía llamar a DeleteRolTx")
		}
	})

	t.Run("no permite eliminar ciudadano", func(t *testing.T) {
		st := &fakeUserStore{
			byRolID: map[int]sqlc.Role{
				2: {ID: 2, Nombre: "ciudadano"},
			},
		}

		err := NewService(st, "").EliminarRol(t.Context(), actor, 2)
		if !errors.Is(err, ErrRolProtegido) {
			t.Errorf("EliminarRol() error = %v, want ErrRolProtegido", err)
		}
		if st.deleteRolCall {
			t.Error("no debía llamar a DeleteRolTx")
		}
	})

	t.Run("rol en uso", func(t *testing.T) {
		st := &fakeUserStore{
			byRolID:      rolPorIDDePrueba(),
			deleteRolErr: ErrRolEnUso,
		}

		err := NewService(st, "").EliminarRol(t.Context(), actor, rolID)
		if !errors.Is(err, ErrRolEnUso) {
			t.Errorf("EliminarRol() error = %v, want ErrRolEnUso", err)
		}
	})

	t.Run("rol inexistente", func(t *testing.T) {
		st := &fakeUserStore{}

		err := NewService(st, "").EliminarRol(t.Context(), actor, rolID)
		if !errors.Is(err, ErrRolInexistente) {
			t.Errorf("EliminarRol() error = %v, want ErrRolInexistente", err)
		}
		if st.deleteRolCall {
			t.Error("no debía llamar a DeleteRolTx")
		}
	})

	t.Run("error desconocido se propaga", func(t *testing.T) {
		boom := errors.New("conexión perdida")
		st := &fakeUserStore{
			byRolID:      rolPorIDDePrueba(),
			deleteRolErr: boom,
		}

		err := NewService(st, "").EliminarRol(t.Context(), actor, rolID)
		if !errors.Is(err, boom) {
			t.Errorf("EliminarRol() error = %v, want %v", err, boom)
		}
	})
}
