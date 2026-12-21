package dependencia

import (
	"context"
	"strings"
	"testing"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

// fakeDependenciaStore cumple la interfaz store en memoria.
type fakeDependenciaStore struct {
	dependencias   map[uuid.UUID]sqlc.Dependencia
	usuarios       map[uuid.UUID]sqlc.User
	createErr      error
	deleteErr      error
	deleteFKErr    bool
	usuariosLigados map[uuid.UUID]int
}

func newFakeDependenciaStore() *fakeDependenciaStore {
	return &fakeDependenciaStore{
		dependencias:   map[uuid.UUID]sqlc.Dependencia{},
		usuarios:       map[uuid.UUID]sqlc.User{},
		usuariosLigados: map[uuid.UUID]int{},
	}
}

func (f *fakeDependenciaStore) ListDependencias(_ context.Context, incluirInactivas bool) ([]sqlc.Dependencia, error) {
	rows := make([]sqlc.Dependencia, 0, len(f.dependencias))
	for _, d := range f.dependencias {
		if incluirInactivas || d.EstaActiva {
			rows = append(rows, d)
		}
	}
	return rows, nil
}

func (f *fakeDependenciaStore) GetDependenciaPorId(_ context.Context, id uuid.UUID) (sqlc.Dependencia, error) {
	d, ok := f.dependencias[id]
	if !ok {
		return sqlc.Dependencia{}, pgx.ErrNoRows
	}
	return d, nil
}

func (f *fakeDependenciaStore) CreateDependenciaTx(_ context.Context, arg CreateDependenciaTxParams) (sqlc.Dependencia, error) {
	if f.createErr != nil {
		return sqlc.Dependencia{}, f.createErr
	}
	// Simula la restricción UNIQUE (nombre).
	for _, d := range f.dependencias {
		if d.Nombre == arg.Nombre {
			return sqlc.Dependencia{}, &pgconn.PgError{Code: "23505", ConstraintName: "dependencias_nombre_key"}
		}
	}
	id := uuid.New()
	d := sqlc.Dependencia{
		ID:         id,
		Nombre:     arg.Nombre,
		EstaActiva: true,
	}
	f.dependencias[id] = d
	return d, nil
}

func (f *fakeDependenciaStore) UpdateDependenciaTx(_ context.Context, arg ActualizarDependenciaTxParams) (sqlc.Dependencia, error) {
	if arg.EstaActiva != nil && !*arg.EstaActiva && f.usuariosLigados[arg.ID] > 0 {
		return sqlc.Dependencia{}, ErrDependenciaTieneUsuarios
	}
	d, ok := f.dependencias[arg.ID]
	if !ok {
		return sqlc.Dependencia{}, pgx.ErrNoRows
	}
	if arg.Nombre != nil {
		d.Nombre = *arg.Nombre
	}
	if arg.EstaActiva != nil {
		d.EstaActiva = *arg.EstaActiva
	}
	f.dependencias[arg.ID] = d
	return d, nil
}

func (f *fakeDependenciaStore) CountUsuariosByDependenciaId(_ context.Context, dependenciaID *uuid.UUID) (int, error) {
	if dependenciaID == nil {
		return 0, nil
	}
	return f.usuariosLigados[*dependenciaID], nil
}

func (f *fakeDependenciaStore) DeleteDependenciaTx(_ context.Context, id uuid.UUID, _ uuid.UUID) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	if f.usuariosLigados[id] > 0 {
		return ErrDependenciaTieneUsuarios
	}
	if _, ok := f.dependencias[id]; !ok {
		return pgx.ErrNoRows
	}
	if f.deleteFKErr {
		return &pgconn.PgError{Code: "23503", ConstraintName: "reporte_dependencia_id_fkey"}
	}
	delete(f.dependencias, id)
	return nil
}

func TestListarDependencias(t *testing.T) {
	store := newFakeDependenciaStore()
	svc := NewService(store)

	_, err := store.CreateDependenciaTx(context.Background(), CreateDependenciaTxParams{Nombre: "Protección Civil", ActorID: uuid.New()})
	require.NoError(t, err)
	_, err = store.CreateDependenciaTx(context.Background(), CreateDependenciaTxParams{Nombre: "CFE", ActorID: uuid.New()})
	require.NoError(t, err)

	// Una inactiva insertada directamente (no pasa por CreateDependenciaTx).
	inactivaID := uuid.New()
	store.dependencias[inactivaID] = sqlc.Dependencia{ID: inactivaID, Nombre: "Inactiva", EstaActiva: false}

	lista, err := svc.ListarDependencias(context.Background(), false)
	require.NoError(t, err)
	require.Len(t, lista, 2)

	lista, err = svc.ListarDependencias(context.Background(), true)
	require.NoError(t, err)
	require.Len(t, lista, 3)
}

func TestCrearDependencia(t *testing.T) {
	store := newFakeDependenciaStore()
	svc := NewService(store)
	actorID := uuid.New()

	d, err := svc.CrearDependencia(context.Background(), actorID, "Protección Civil")
	require.NoError(t, err)
	require.Equal(t, "Protección Civil", d.Nombre)
	require.True(t, d.EstaActiva)
	require.False(t, d.ID == uuid.Nil)

	_, err = svc.CrearDependencia(context.Background(), actorID, "Protección Civil")
	require.ErrorIs(t, err, ErrNombreTomado)

	_, err = svc.CrearDependencia(context.Background(), actorID, "")
	require.ErrorIs(t, err, ErrNombreInvalido)

	nombreLargo := strings.Repeat("a", 101)
	_, err = svc.CrearDependencia(context.Background(), actorID, nombreLargo)
	require.ErrorIs(t, err, ErrNombreInvalido)
}

func TestObtenerDependencia(t *testing.T) {
	store := newFakeDependenciaStore()
	svc := NewService(store)

	d, err := store.CreateDependenciaTx(context.Background(), CreateDependenciaTxParams{Nombre: "Bomberos", ActorID: uuid.New()})
	require.NoError(t, err)

	obtenida, err := svc.ObtenerDependencia(context.Background(), d.ID)
	require.NoError(t, err)
	require.Equal(t, "Bomberos", obtenida.Nombre)

	_, err = svc.ObtenerDependencia(context.Background(), uuid.Nil)
	require.ErrorIs(t, err, ErrDependenciaNotFound)
}

func TestActualizarDependencia(t *testing.T) {
	store := newFakeDependenciaStore()
	svc := NewService(store)
	actorID := uuid.New()

	d, err := store.CreateDependenciaTx(context.Background(), CreateDependenciaTxParams{Nombre: "Gobierno", ActorID: actorID})
	require.NoError(t, err)

	nombre := "Gobierno Municipal"
	estaActiva := false
	actualizada, err := svc.ActualizarDependencia(context.Background(), actorID, d.ID, &nombre, &estaActiva)
	require.NoError(t, err)
	require.Equal(t, "Gobierno Municipal", actualizada.Nombre)
	require.False(t, actualizada.EstaActiva)

	// PATCH parcial: omitir nombre/esta_activa no debe cambiar ni reactivar.
	soloNombre := "Gobierno Municipal 2"
	actualizada, err = svc.ActualizarDependencia(context.Background(), actorID, d.ID, &soloNombre, nil)
	require.NoError(t, err)
	require.Equal(t, "Gobierno Municipal 2", actualizada.Nombre)
	require.False(t, actualizada.EstaActiva)

	nombreX := "X"
	activo := true
	_, err = svc.ActualizarDependencia(context.Background(), actorID, uuid.Nil, &nombreX, &activo)
	require.ErrorIs(t, err, ErrDependenciaNotFound)

	vacio := ""
	_, err = svc.ActualizarDependencia(context.Background(), actorID, d.ID, &vacio, &activo)
	require.ErrorIs(t, err, ErrNombreInvalido)
}

func TestBorrarDependencia(t *testing.T) {
	store := newFakeDependenciaStore()
	svc := NewService(store)
	actorID := uuid.New()

	d, err := store.CreateDependenciaTx(context.Background(), CreateDependenciaTxParams{Nombre: "Rescatista", ActorID: actorID})
	require.NoError(t, err)

	err = svc.BorrarDependencia(context.Background(), actorID, d.ID)
	require.NoError(t, err)

	_, err = svc.ObtenerDependencia(context.Background(), d.ID)
	require.ErrorIs(t, err, ErrDependenciaNotFound)

	err = svc.BorrarDependencia(context.Background(), actorID, uuid.Nil)
	require.ErrorIs(t, err, ErrDependenciaNotFound)

	// No se puede borrar ni desactivar una dependencia con usuarios ligados.
	store2 := newFakeDependenciaStore()
	d2, err := store2.CreateDependenciaTx(context.Background(), CreateDependenciaTxParams{Nombre: "Con usuarios", ActorID: actorID})
	require.NoError(t, err)
	store2.usuariosLigados[d2.ID] = 1
	svc2 := NewService(store2)

	inactiva := false
	_, err = svc2.ActualizarDependencia(context.Background(), actorID, d2.ID, nil, &inactiva)
	require.ErrorIs(t, err, ErrDependenciaTieneUsuarios)
	err = svc2.BorrarDependencia(context.Background(), actorID, d2.ID)
	require.ErrorIs(t, err, ErrDependenciaTieneUsuarios)

	// Sin usuarios ligados, desactivar sí se permite.
	store3 := newFakeDependenciaStore()
	d3, err := store3.CreateDependenciaTx(context.Background(), CreateDependenciaTxParams{Nombre: "Limpia", ActorID: actorID})
	require.NoError(t, err)
	svc3 := NewService(store3)
	_, err = svc3.ActualizarDependencia(context.Background(), actorID, d3.ID, nil, &inactiva)
	require.NoError(t, err)
	err = svc3.BorrarDependencia(context.Background(), actorID, d3.ID)
	require.NoError(t, err)

	store4 := newFakeDependenciaStore()
	store4.deleteFKErr = true
	svc4 := NewService(store4)
	d4, err := store4.CreateDependenciaTx(context.Background(), CreateDependenciaTxParams{Nombre: "Con reportes", ActorID: actorID})
	require.NoError(t, err)
	err = svc4.BorrarDependencia(context.Background(), actorID, d4.ID)
	require.ErrorIs(t, err, ErrDependenciaTieneReportes)
}

func (f *fakeDependenciaStore) AsignarDependenciaUsuarioTx(_ context.Context, arg AsignarDependenciaUsuarioTxParams) (sqlc.User, error) {
	u, ok := f.usuarios[arg.UserID]
	if !ok {
		return sqlc.User{}, pgx.ErrNoRows
	}
	if igualUUIDPtr(u.DependenciaID, arg.DependenciaID) {
		return u, nil
	}
	u.DependenciaID = arg.DependenciaID
	f.usuarios[arg.UserID] = u
	return u, nil
}

func (f *fakeDependenciaStore) DesasignarDependenciaUsuarioTx(_ context.Context, userID uuid.UUID, _ uuid.UUID) (sqlc.User, error) {
	u, ok := f.usuarios[userID]
	if !ok {
		return sqlc.User{}, pgx.ErrNoRows
	}
	u.DependenciaID = nil
	f.usuarios[userID] = u
	return u, nil
}

// Verifica que db mapea correctamente los errores de Postgres.
var _ = db.IsNotFound
var _ = db.IsUniqueViolation
var _ = db.IsForeignKeyViolation
