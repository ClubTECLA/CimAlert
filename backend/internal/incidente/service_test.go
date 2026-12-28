package incidente

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/realtime"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// fakeIncidenteStore implementa store en memoria. Imita a la
// transacción real: asigna ids y llena el IncidenteID de cada tag.
// Guarda los últimos parámetros para revisarlos.
//
// incidentes y tags son lo que "ya existe en la base" para las lecturas;
// los tests los llenan con agregarIncidente y agregarTag.
type fakeIncidenteStore struct {
	lastArg   CreateTxParams
	called    bool
	createErr error

	incidentes  map[int]sqlc.Incidente
	tags        []sqlc.Tag
	ultimoTagID int

	lastTagsArg    CreateTagsTxParams
	tagsCalled     bool
	createTagsErr  error
	tagsByIdsCalls int
	tagsByIdCalls  int

	iconoArg *CrearIconoTxParams

	lastUpdateArg     UpdateTxParams
	updateCalled      bool
	updateErr         error
	reportesAfectados []uuid.UUID
}

func (f *fakeIncidenteStore) CreateIncidenteConTags(_ context.Context, arg CreateTxParams) (Detalle, error) {
	f.called = true
	f.lastArg = arg
	if f.createErr != nil {
		return Detalle{}, f.createErr
	}

	p := arg.Incidente
	d := Detalle{
		Incidente: sqlc.Incidente{
			ID: 8, Nombre: p.Nombre, TiempoLimite: p.TiempoLimite, Radio: p.Radio,
			EstaActivo: p.EstaActivo, Color: p.Color,
		},
		Tags: make([]sqlc.Tag, 0, len(arg.Tags)),
	}
	for i, t := range arg.Tags {
		d.Tags = append(d.Tags, sqlc.Tag{ID: i + 1, IncidenteID: d.Incidente.ID, Nombre: t.Nombre, Peso: t.Peso})
	}
	return d, nil
}

func (f *fakeIncidenteStore) ListIconos(context.Context) ([]sqlc.ListIconosRow, error) {
	return nil, nil
}

func (f *fakeIncidenteStore) CrearIcono(_ context.Context, arg CrearIconoTxParams) error {
	f.iconoArg = &arg
	return nil
}

func (f *fakeIncidenteStore) GetImagenIcono(context.Context, string) ([]byte, error) {
	return nil, pgx.ErrNoRows
}

func (f *fakeIncidenteStore) CreateTags(_ context.Context, arg CreateTagsTxParams) ([]sqlc.Tag, error) {
	f.tagsCalled = true
	f.lastTagsArg = arg
	if f.createTagsErr != nil {
		return nil, f.createTagsErr
	}

	creados := make([]sqlc.Tag, 0, len(arg.Tags))
	for _, t := range arg.Tags {
		creados = append(creados, f.agregarTag(arg.IncidenteID, t.Nombre, t.Peso))
	}
	return creados, nil
}

func (f *fakeIncidenteStore) GetIncidenteById(_ context.Context, id int) (sqlc.Incidente, error) {
	i, ok := f.incidentes[id]
	if !ok {
		return sqlc.Incidente{}, pgx.ErrNoRows
	}
	return i, nil
}

// ListIncidentes imita a la consulta: filtra los inactivos y ordena por nombre.
func (f *fakeIncidenteStore) ListIncidentes(_ context.Context, incluirInactivos bool) ([]sqlc.Incidente, error) {
	var out []sqlc.Incidente
	for _, i := range f.incidentes {
		if i.EstaActivo || incluirInactivos {
			out = append(out, i)
		}
	}
	slices.SortFunc(out, func(a, b sqlc.Incidente) int { return strings.Compare(a.Nombre, b.Nombre) })
	return out, nil
}

func (f *fakeIncidenteStore) ListTagsByIncidenteId(_ context.Context, incidenteID int) ([]sqlc.Tag, error) {
	f.tagsByIdCalls++
	var out []sqlc.Tag
	for _, t := range f.tags {
		if t.IncidenteID == incidenteID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeIncidenteStore) ListTagsByIncidenteIds(_ context.Context, ids []int) ([]sqlc.Tag, error) {
	f.tagsByIdsCalls++
	var out []sqlc.Tag
	for _, t := range f.tags {
		if slices.Contains(ids, t.IncidenteID) {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeIncidenteStore) UpdateIncidente(_ context.Context, arg UpdateTxParams) (Detalle, []uuid.UUID, error) {
	f.updateCalled = true
	f.lastUpdateArg = arg
	if f.updateErr != nil {
		return Detalle{}, nil, f.updateErr
	}

	p := arg.Incidente
	i, ok := f.incidentes[p.ID]
	if !ok {
		return Detalle{}, nil, pgx.ErrNoRows
	}
	i.Etiqueta = p.Etiqueta
	i.TiempoLimite = p.TiempoLimite
	i.Radio = p.Radio
	i.EstaActivo = p.EstaActivo
	i.Color = p.Color
	f.incidentes[p.ID] = i

	// Imita a aplicarTags: mismo plan, aplicado sobre la memoria.
	if arg.Tags != nil {
		var existentes []sqlc.Tag
		for _, t := range f.tags {
			if t.IncidenteID == p.ID {
				existentes = append(existentes, t)
			}
		}
		plan, err := planearTags(existentes, *arg.Tags)
		if err != nil {
			return Detalle{}, nil, err
		}
		f.tags = slices.DeleteFunc(f.tags, func(t sqlc.Tag) bool {
			return slices.ContainsFunc(plan.Borrar, func(b sqlc.Tag) bool { return b.ID == t.ID })
		})
		for _, m := range plan.Modificar {
			for j := range f.tags {
				if f.tags[j].ID == m.Antes.ID {
					f.tags[j].Nombre, f.tags[j].Peso = m.Nombre, m.Peso
				}
			}
		}
		for _, c := range plan.Crear {
			f.agregarTag(p.ID, c.Nombre, c.Peso)
		}
	}

	tags := []sqlc.Tag{}
	for _, t := range f.tags {
		if t.IncidenteID == p.ID {
			tags = append(tags, t)
		}
	}
	return Detalle{Incidente: i, Tags: tags}, f.reportesAfectados, nil
}

func (f *fakeIncidenteStore) agregarIncidente(id int, nombre string, activo bool) {
	if f.incidentes == nil {
		f.incidentes = map[int]sqlc.Incidente{}
	}
	f.incidentes[id] = sqlc.Incidente{ID: id, Nombre: nombre, EstaActivo: activo, Color: colorPorDefecto}
}

// agregarTag le da al tag el siguiente id libre, como la secuencia de la
// base: no se reusan aunque se hayan eliminado tags.
func (f *fakeIncidenteStore) agregarTag(incidenteID int, nombre string, peso int) sqlc.Tag {
	f.ultimoTagID++
	t := sqlc.Tag{ID: f.ultimoTagID, IncidenteID: incidenteID, Nombre: nombre, Peso: peso}
	f.tags = append(f.tags, t)
	return t
}

func TestIncidenteService_Crear_ValoresPorDefecto(t *testing.T) {
	store := &fakeIncidenteStore{}
	svc := NewService(store, nil)

	actorID := uuid.New()
	d, err := svc.Crear(context.Background(), Nuevo{
		Nombre: "  bache  ",
		Tags:   []NuevoTag{{Nombre: " profundo "}},
	}, actorID)
	if err != nil {
		t.Fatalf("Crear() error = %v", err)
	}
	if store.lastArg.ActorID != actorID {
		t.Fatalf("CreateIncidenteConTags() actor = %v, want %v", store.lastArg.ActorID, actorID)
	}

	p := store.lastArg.Incidente
	if p.Nombre != "bache" || p.Etiqueta != "bache" || p.Color != colorPorDefecto || !p.EstaActivo {
		t.Fatalf("CreateIncidenteConTags() incidente = %+v, want nombre=etiqueta=\"bache\" color=%s esta_activo=true", p, colorPorDefecto)
	}
	if p.TiempoLimite != nil || p.Radio != nil {
		t.Fatalf("CreateIncidenteConTags() tiempo_limite/radio = %v/%v, want nil/nil", p.TiempoLimite, p.Radio)
	}

	tags := store.lastArg.Tags
	if len(tags) != 1 || tags[0].Nombre != "profundo" || tags[0].Peso != pesoPorDefecto {
		t.Fatalf("CreateIncidenteConTags() tags = %+v, want [{Nombre:profundo Peso:%d}]", tags, pesoPorDefecto)
	}
	if len(d.Tags) != 1 || d.Tags[0].IncidenteID != d.Incidente.ID {
		t.Fatalf("Crear() tags = %+v, want 1 tag con incidente_id=%d", d.Tags, d.Incidente.ID)
	}
}

func TestIncidenteService_Crear_ValoresExplicitos(t *testing.T) {
	store := &fakeIncidenteStore{}
	svc := NewService(store, nil)

	_, err := svc.Crear(context.Background(), Nuevo{
		Nombre:       "bache",
		Etiqueta:     ptr("  Bache  "),
		Color:        ptr("#EF6C33"),
		EstaActivo:   ptr(false),
		TiempoLimite: ptr(7),
		Radio:        ptr(25.5),
		Tags:         []NuevoTag{{Nombre: "profundo", Peso: ptr(3)}, {Nombre: "ancho"}},
	}, uuid.New())
	if err != nil {
		t.Fatalf("Crear() error = %v", err)
	}

	p := store.lastArg.Incidente
	if p.Etiqueta != "Bache" || p.Color != "#EF6C33" || p.EstaActivo || *p.TiempoLimite != 7 || *p.Radio != 25.5 {
		t.Fatalf("CreateIncidenteConTags() incidente = %+v, want etiqueta=Bache color=#EF6C33 esta_activo=false tiempo_limite=7 radio=25.5", p)
	}

	tags := store.lastArg.Tags
	if len(tags) != 2 || tags[0].Peso != 3 || tags[1].Peso != pesoPorDefecto {
		t.Fatalf("CreateIncidenteConTags() tags = %+v, want pesos [3 %d]", tags, pesoPorDefecto)
	}
}

func TestIncidenteService_Crear_SinTags(t *testing.T) {
	store := &fakeIncidenteStore{}
	svc := NewService(store, nil)

	d, err := svc.Crear(context.Background(), Nuevo{Nombre: "bache"}, uuid.New())
	if err != nil {
		t.Fatalf("Crear() error = %v", err)
	}
	if len(store.lastArg.Tags) != 0 || len(d.Tags) != 0 {
		t.Fatalf("Crear() tags = %v, want vacío", d.Tags)
	}
}

func TestIncidenteService_Crear_Invalido(t *testing.T) {
	muchosTags := make([]NuevoTag, maxTags+1)
	for i := range muchosTags {
		muchosTags[i] = NuevoTag{Nombre: strings.Repeat("t", i+1)}
	}

	tests := []struct {
		name  string
		nuevo Nuevo
	}{
		{name: "nombre vacío", nuevo: Nuevo{Nombre: ""}},
		{name: "nombre solo espacios", nuevo: Nuevo{Nombre: "   "}},
		{name: "nombre de 101 caracteres", nuevo: Nuevo{Nombre: strings.Repeat("a", 101)}},
		{name: "etiqueta solo espacios", nuevo: Nuevo{Nombre: "bache", Etiqueta: ptr("   ")}},
		{name: "etiqueta de 101 caracteres", nuevo: Nuevo{Nombre: "bache", Etiqueta: ptr(strings.Repeat("a", 101))}},
		{name: "tiempo_limite negativo", nuevo: Nuevo{Nombre: "bache", TiempoLimite: ptr(-1)}},
		{name: "tiempo_limite fuera de SMALLINT", nuevo: Nuevo{Nombre: "bache", TiempoLimite: ptr(40000)}},
		{name: "radio negativo", nuevo: Nuevo{Nombre: "bache", Radio: ptr(-0.5)}},
		{name: "color sin #", nuevo: Nuevo{Nombre: "bache", Color: ptr("EF6C33")}},
		{name: "color con nombre", nuevo: Nuevo{Nombre: "bache", Color: ptr("red")}},
		{name: "color corto", nuevo: Nuevo{Nombre: "bache", Color: ptr("#FFF")}},
		{name: "tag vacío", nuevo: Nuevo{Nombre: "bache", Tags: []NuevoTag{{Nombre: " "}}}},
		{name: "tag de 51 caracteres", nuevo: Nuevo{Nombre: "bache", Tags: []NuevoTag{{Nombre: strings.Repeat("t", 51)}}}},
		{name: "tag repetido", nuevo: Nuevo{Nombre: "bache", Tags: []NuevoTag{{Nombre: "luz"}, {Nombre: "luz"}}}},
		{name: "tag repetido con mayúsculas", nuevo: Nuevo{Nombre: "bache", Tags: []NuevoTag{{Nombre: "luz"}, {Nombre: " Luz"}}}},
		{name: "peso 0", nuevo: Nuevo{Nombre: "bache", Tags: []NuevoTag{{Nombre: "luz", Peso: ptr(0)}}}},
		{name: "peso mayor a maxPeso", nuevo: Nuevo{Nombre: "bache", Tags: []NuevoTag{{Nombre: "luz", Peso: ptr(maxPeso + 1)}}}},
		{name: "demasiados tags", nuevo: Nuevo{Nombre: "bache", Tags: muchosTags}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeIncidenteStore{}
			svc := NewService(store, nil)

			_, err := svc.Crear(context.Background(), tt.nuevo, uuid.New())
			if !errors.Is(err, ErrInvalido) {
				t.Fatalf("Crear() error = %v, want %v", err, ErrInvalido)
			}
			if store.called {
				t.Fatalf("Crear() llamó al store con datos inválidos: %+v", store.lastArg)
			}
		})
	}
}

func TestIncidenteService_Crear_NombreRepetido(t *testing.T) {
	store := &fakeIncidenteStore{createErr: &pgconn.PgError{Code: "23505", ConstraintName: "incidentes_nombre_key"}}
	svc := NewService(store, nil)

	_, err := svc.Crear(context.Background(), Nuevo{Nombre: "luz"}, uuid.New())
	if !errors.Is(err, ErrNameTaken) {
		t.Fatalf("Crear() error = %v, want %v", err, ErrNameTaken)
	}
}

func TestIncidenteService_Crear_ErrorDelStore(t *testing.T) {
	errDB := errors.New("conexión perdida")
	store := &fakeIncidenteStore{createErr: errDB}
	svc := NewService(store, nil)

	_, err := svc.Crear(context.Background(), Nuevo{Nombre: "bache"}, uuid.New())
	if !errors.Is(err, errDB) {
		t.Fatalf("Crear() error = %v, want %v", err, errDB)
	}
}

func TestIncidenteService_Listar(t *testing.T) {
	store := &fakeIncidenteStore{}
	store.agregarIncidente(1, "socavon", true)
	store.agregarIncidente(2, "arbol", true)
	store.agregarIncidente(3, "obsoleto", false)
	store.agregarTag(1, "profundo", 1)
	store.agregarTag(2, "caido", 2)
	store.agregarTag(1, "con agua", 1)
	store.agregarTag(3, "viejo", 1)
	svc := NewService(store, nil)

	ds, err := svc.Listar(context.Background(), false)
	if err != nil {
		t.Fatalf("Listar() error = %v", err)
	}
	if len(ds) != 2 || ds[0].Incidente.Nombre != "arbol" || ds[1].Incidente.Nombre != "socavon" {
		t.Fatalf("Listar() = %+v, want [arbol socavon] (sin el inactivo)", ds)
	}
	if len(ds[0].Tags) != 1 || ds[0].Tags[0].Nombre != "caido" {
		t.Fatalf("Listar() tags de arbol = %+v, want [caido]", ds[0].Tags)
	}
	if len(ds[1].Tags) != 2 || ds[1].Tags[0].Nombre != "profundo" || ds[1].Tags[1].Nombre != "con agua" {
		t.Fatalf("Listar() tags de socavon = %+v, want [profundo con agua]", ds[1].Tags)
	}
	if store.tagsByIdsCalls != 1 || store.tagsByIdCalls != 0 {
		t.Fatalf("Listar() consultas de tags = %d en bloque y %d por incidente, want 1 y 0", store.tagsByIdsCalls, store.tagsByIdCalls)
	}

	ds, err = svc.Listar(context.Background(), true)
	if err != nil {
		t.Fatalf("Listar(incluirInactivos) error = %v", err)
	}
	if len(ds) != 3 {
		t.Fatalf("Listar(incluirInactivos) = %d incidentes, want 3", len(ds))
	}
}

func TestIncidenteService_Listar_Vacio(t *testing.T) {
	store := &fakeIncidenteStore{}
	svc := NewService(store, nil)

	ds, err := svc.Listar(context.Background(), false)
	if err != nil {
		t.Fatalf("Listar() error = %v", err)
	}
	if ds == nil || len(ds) != 0 {
		t.Fatalf("Listar() = %#v, want slice vacío (no nil)", ds)
	}
	if store.tagsByIdsCalls != 0 {
		t.Fatalf("Listar() pidió tags sin tener incidentes")
	}
}

func TestIncidenteService_Obtener(t *testing.T) {
	store := &fakeIncidenteStore{}
	store.agregarIncidente(1, "socavon", false)
	store.agregarTag(1, "profundo", 1)
	store.agregarTag(2, "de otro", 1)
	svc := NewService(store, nil)

	d, err := svc.Obtener(context.Background(), 1)
	if err != nil {
		t.Fatalf("Obtener() error = %v", err)
	}
	if d.Incidente.Nombre != "socavon" || len(d.Tags) != 1 || d.Tags[0].Nombre != "profundo" {
		t.Fatalf("Obtener() = %+v, want socavon (aunque esté inactivo) con [profundo]", d)
	}

	if _, err := svc.Obtener(context.Background(), 99); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Obtener() de id inexistente error = %v, want %v", err, ErrNotFound)
	}
}

func TestIncidenteService_AgregarTags(t *testing.T) {
	store := &fakeIncidenteStore{}
	store.agregarIncidente(1, "socavon", true)
	store.agregarTag(1, "profundo", 1)
	svc := NewService(store, nil)

	actorID := uuid.New()
	tags, err := svc.AgregarTags(context.Background(), 1, actorID, []NuevoTag{{Nombre: " ancho "}, {Nombre: "con agua", Peso: ptr(4)}})
	if err != nil {
		t.Fatalf("AgregarTags() error = %v", err)
	}

	arg := store.lastTagsArg
	if arg.IncidenteID != 1 || arg.ActorID != actorID {
		t.Fatalf("CreateTags() arg = %+v, want incidente_id=1 actor=%v", arg, actorID)
	}
	if len(arg.Tags) != 2 || arg.Tags[0].Nombre != "ancho" || arg.Tags[0].Peso != pesoPorDefecto || arg.Tags[1].Peso != 4 {
		t.Fatalf("CreateTags() tags = %+v, want [{ancho %d} {con agua 4}]", arg.Tags, pesoPorDefecto)
	}
	if len(tags) != 2 || tags[0].ID == 0 {
		t.Fatalf("AgregarTags() = %+v, want 2 tags con id", tags)
	}
}

func TestIncidenteService_AgregarTags_Errores(t *testing.T) {
	tests := []struct {
		name        string
		incidenteID int
		nuevos      []NuevoTag
		createErr   error
		want        error
	}{
		{name: "sin tags", incidenteID: 1, nuevos: nil, want: ErrInvalido},
		{name: "tag inválido", incidenteID: 1, nuevos: []NuevoTag{{Nombre: "ok"}, {Nombre: " "}}, want: ErrInvalido},
		{name: "repetido en la petición", incidenteID: 1, nuevos: []NuevoTag{{Nombre: "a"}, {Nombre: "A"}}, want: ErrInvalido},
		{name: "incidente inexistente", incidenteID: 99, nuevos: []NuevoTag{{Nombre: "ancho"}}, want: ErrNotFound},
		{name: "ya existe con otras mayúsculas", incidenteID: 1, nuevos: []NuevoTag{{Nombre: "PROFUNDO"}}, want: ErrTagNameTaken},
		{
			name: "carrera: otro lo creó entre medio", incidenteID: 1, nuevos: []NuevoTag{{Nombre: "ancho"}},
			createErr: &pgconn.PgError{Code: "23505", ConstraintName: "tags_incidente_id_nombre_key"},
			want:      ErrTagNameTaken,
		},
		{
			name: "carrera: borraron el incidente", incidenteID: 1, nuevos: []NuevoTag{{Nombre: "ancho"}},
			createErr: &pgconn.PgError{Code: "23503", ConstraintName: "tags_incidente_id_fkey"},
			want:      ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeIncidenteStore{createTagsErr: tt.createErr}
			store.agregarIncidente(1, "socavon", true)
			store.agregarTag(1, "profundo", 1)
			svc := NewService(store, nil)

			_, err := svc.AgregarTags(context.Background(), tt.incidenteID, uuid.New(), tt.nuevos)
			if !errors.Is(err, tt.want) {
				t.Fatalf("AgregarTags() error = %v, want %v", err, tt.want)
			}
			if tt.createErr == nil && store.tagsCalled {
				t.Fatalf("AgregarTags() llamó a CreateTags con %+v", store.lastTagsArg)
			}
		})
	}
}

func TestIncidenteService_Actualizar_Exito(t *testing.T) {
	store := &fakeIncidenteStore{}
	store.agregarIncidente(1, "socavon", true)
	store.agregarTag(1, "profundo", 1)
	svc := NewService(store, nil)

	actorID := uuid.New()
	d, err := svc.Actualizar(context.Background(), 1, Actualizar{
		Nombre:       "  socavon  ",
		Etiqueta:     "  Bache  ",
		Color:        "#EF6C33",
		EstaActivo:   false,
		TiempoLimite: ptr(7),
		Radio:        ptr(25.5),
	}, actorID)
	if err != nil {
		t.Fatalf("Actualizar() error = %v", err)
	}
	if !store.updateCalled {
		t.Fatal("Actualizar() no llamó a UpdateIncidente")
	}
	if store.lastUpdateArg.ActorID != actorID {
		t.Fatalf("UpdateIncidente() actor = %v, want %v", store.lastUpdateArg.ActorID, actorID)
	}
	p := store.lastUpdateArg.Incidente
	if p.ID != 1 || store.lastUpdateArg.Nombre != "socavon" || p.Etiqueta != "Bache" {
		t.Fatalf("UpdateIncidente() incidente = %+v, want id=1 nombre=socavon etiqueta=Bache", p)
	}
	if p.Color != "#EF6C33" || p.EstaActivo {
		t.Fatalf("UpdateIncidente() incidente = %+v, want color=#EF6C33 esta_activo=false", p)
	}
	if *p.TiempoLimite != 7 || *p.Radio != 25.5 {
		t.Fatalf("UpdateIncidente() incidente = %+v, want tiempo_limite=7 radio=25.5", p)
	}
	if d.Incidente.Nombre != "socavon" || len(d.Tags) != 1 || d.Tags[0].Nombre != "profundo" {
		t.Fatalf("Actualizar() = %+v, want incidente Bache con [profundo]", d)
	}
}

func TestIncidenteService_Actualizar_Invalido(t *testing.T) {
	tests := []struct {
		name   string
		actual Actualizar
	}{
		{name: "nombre vacío", actual: Actualizar{Nombre: "", Etiqueta: "x", Color: "#000000", EstaActivo: true}},
		{name: "nombre de 101 caracteres", actual: Actualizar{Nombre: strings.Repeat("a", 101), Etiqueta: "x", Color: "#000000", EstaActivo: true}},
		{name: "etiqueta vacía", actual: Actualizar{Nombre: "bache", Etiqueta: "   ", Color: "#000000", EstaActivo: true}},
		{name: "etiqueta de 101 caracteres", actual: Actualizar{Nombre: "bache", Etiqueta: strings.Repeat("a", 101), Color: "#000000", EstaActivo: true}},
		{name: "tiempo_limite negativo", actual: Actualizar{Nombre: "bache", Etiqueta: "x", Color: "#000000", EstaActivo: true, TiempoLimite: ptr(-1)}},
		{name: "tiempo_limite fuera de rango", actual: Actualizar{Nombre: "bache", Etiqueta: "x", Color: "#000000", EstaActivo: true, TiempoLimite: ptr(40000)}},
		{name: "radio negativo", actual: Actualizar{Nombre: "bache", Etiqueta: "x", Color: "#000000", EstaActivo: true, Radio: ptr(-0.5)}},
		{name: "color sin #", actual: Actualizar{Nombre: "bache", Etiqueta: "x", Color: "EF6C33", EstaActivo: true}},
		{name: "color corto", actual: Actualizar{Nombre: "bache", Etiqueta: "x", Color: "#FFF", EstaActivo: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeIncidenteStore{}
			store.agregarIncidente(1, "socavon", true)
			svc := NewService(store, nil)

			_, err := svc.Actualizar(context.Background(), 1, tt.actual, uuid.New())
			if !errors.Is(err, ErrInvalido) {
				t.Fatalf("Actualizar() error = %v, want %v", err, ErrInvalido)
			}
			if store.updateCalled {
				t.Fatalf("Actualizar() llamó al store con datos inválidos: %+v", store.lastUpdateArg)
			}
		})
	}
}

func TestIncidenteService_Actualizar_NotFound(t *testing.T) {
	store := &fakeIncidenteStore{updateErr: pgx.ErrNoRows}
	svc := NewService(store, nil)

	_, err := svc.Actualizar(context.Background(), 99, Actualizar{
		Nombre: "bache", Etiqueta: "x", Color: "#000000", EstaActivo: true,
	}, uuid.New())
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Actualizar() error = %v, want %v", err, ErrNotFound)
	}
}

func TestIncidenteService_IconoInexistente(t *testing.T) {
	fk := &pgconn.PgError{Code: "23503", ConstraintName: fkIcono}
	svc := NewService(&fakeIncidenteStore{updateErr: fk, createErr: fk}, nil)

	_, err := svc.Actualizar(context.Background(), 1, Actualizar{
		Nombre: "luz", Etiqueta: "x", Color: "#000000", EstaActivo: true, Icono: ptr("nada"),
	}, uuid.New())
	if !errors.Is(err, ErrInvalido) {
		t.Errorf("Actualizar() error = %v, want %v", err, ErrInvalido)
	}
	_, err = svc.Crear(context.Background(), Nuevo{Nombre: "luz", Icono: ptr("nada")}, uuid.New())
	if !errors.Is(err, ErrInvalido) {
		t.Errorf("Crear() error = %v, want %v", err, ErrInvalido)
	}
}

// actualizarConTags arma un Actualizar válido que solo cambia los tags.
func actualizarConTags(tags ...TagEditado) Actualizar {
	return Actualizar{Nombre: "socavon", Etiqueta: "Socavón", Color: "#000000", EstaActivo: true, Tags: &tags, VersionTags: ptr(0)}
}

// resumenTags describe los tags como "id:nombre:peso", en orden de id, para
// comparar el catálogo de un vistazo.
func resumenTags(tags []sqlc.Tag) []string {
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		out = append(out, fmt.Sprintf("%d:%s:%d", t.ID, t.Nombre, t.Peso))
	}
	slices.Sort(out)
	return out
}

func TestIncidenteService_Actualizar_SinTagsNoLosToca(t *testing.T) {
	store := &fakeIncidenteStore{}
	store.agregarIncidente(1, "socavon", true)
	store.agregarTag(1, "profundo", 2)
	svc := NewService(store, nil)

	d, err := svc.Actualizar(context.Background(), 1, Actualizar{
		Nombre: "socavon", Etiqueta: "Socavón", Color: "#000000", EstaActivo: true,
	}, uuid.New())
	if err != nil {
		t.Fatalf("Actualizar() error = %v", err)
	}
	if store.lastUpdateArg.Tags != nil {
		t.Fatalf("UpdateIncidente() tags = %+v, want nil (no se tocan)", *store.lastUpdateArg.Tags)
	}
	if got := resumenTags(d.Tags); !slices.Equal(got, []string{"1:profundo:2"}) {
		t.Fatalf("Actualizar() tags = %v, want [1:profundo:2]", got)
	}
}

func TestIncidenteService_Actualizar_Tags(t *testing.T) {
	store := &fakeIncidenteStore{}
	store.agregarIncidente(1, "inundacion", true)
	store.agregarTag(1, "Auto varado", 3)    // 1: se elimina
	store.agregarTag(1, "Nivel subiendo", 2) // 2: cambia de peso
	store.agregarTag(1, "calle", 1)          // 3: se renombra
	store.agregarTag(1, "Sin cambios", 1)    // 4: igual
	svc := NewService(store, nil)

	d, err := svc.Actualizar(context.Background(), 1, actualizarConTags(
		TagEditado{ID: ptr(2), Nombre: "Nivel subiendo", Peso: 5},
		TagEditado{ID: ptr(3), Nombre: "  Calle intransitable  ", Peso: 1},
		TagEditado{ID: ptr(4), Nombre: "Sin cambios", Peso: 1},
		TagEditado{Nombre: " Agua en casas ", Peso: 3},
	), uuid.New())
	if err != nil {
		t.Fatalf("Actualizar() error = %v", err)
	}

	// Al store le llegan los nombres ya recortados.
	pedidos := *store.lastUpdateArg.Tags
	if pedidos[1].Nombre != "Calle intransitable" || pedidos[3].Nombre != "Agua en casas" || pedidos[3].ID != nil {
		t.Fatalf("UpdateIncidente() tags = %+v, want nombres recortados y el nuevo sin id", pedidos)
	}

	want := []string{"2:Nivel subiendo:5", "3:Calle intransitable:1", "4:Sin cambios:1", "5:Agua en casas:3"}
	if got := resumenTags(d.Tags); !slices.Equal(got, want) {
		t.Fatalf("Actualizar() tags = %v, want %v", got, want)
	}
}

func TestIncidenteService_Actualizar_ListaVaciaEliminaTodos(t *testing.T) {
	store := &fakeIncidenteStore{}
	store.agregarIncidente(1, "inundacion", true)
	store.agregarTag(1, "a", 1)
	store.agregarTag(1, "b", 1)
	svc := NewService(store, nil)

	d, err := svc.Actualizar(context.Background(), 1, actualizarConTags(), uuid.New())
	if err != nil {
		t.Fatalf("Actualizar() error = %v", err)
	}
	if len(d.Tags) != 0 {
		t.Fatalf("Actualizar() tags = %v, want []", resumenTags(d.Tags))
	}
}

func TestIncidenteService_Actualizar_TagsInvalidos(t *testing.T) {
	demasiados := make([]TagEditado, maxTagsPorPut+1)
	for i := range demasiados {
		demasiados[i] = TagEditado{Nombre: fmt.Sprintf("tag %d", i), Peso: 1}
	}

	tests := []struct {
		name string
		tags []TagEditado
	}{
		{name: "nombre vacío", tags: []TagEditado{{Nombre: "  ", Peso: 1}}},
		{name: "nombre de 51 caracteres", tags: []TagEditado{{Nombre: strings.Repeat("a", 51), Peso: 1}}},
		{name: "nombre repetido sin importar mayúsculas", tags: []TagEditado{{Nombre: "Agua", Peso: 1}, {ID: ptr(1), Nombre: "agua ", Peso: 1}}},
		{name: "peso 0", tags: []TagEditado{{Nombre: "a", Peso: 0}}},
		{name: "peso negativo", tags: []TagEditado{{ID: ptr(1), Nombre: "a", Peso: -2}}},
		{name: "peso mayor a maxPeso", tags: []TagEditado{{ID: ptr(1), Nombre: "a", Peso: maxPeso + 1}}},
		{name: "id repetido", tags: []TagEditado{{ID: ptr(1), Nombre: "a", Peso: 1}, {ID: ptr(1), Nombre: "b", Peso: 1}}},
		{name: "id 0", tags: []TagEditado{{ID: ptr(0), Nombre: "a", Peso: 1}}},
		{name: "más de maxTagsPorPut", tags: demasiados},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeIncidenteStore{}
			store.agregarIncidente(1, "socavon", true)
			store.agregarTag(1, "a", 1)
			svc := NewService(store, nil)

			_, err := svc.Actualizar(context.Background(), 1, actualizarConTags(tt.tags...), uuid.New())
			if !errors.Is(err, ErrInvalido) {
				t.Fatalf("Actualizar() error = %v, want %v", err, ErrInvalido)
			}
			if store.updateCalled {
				t.Fatalf("Actualizar() llamó al store con tags inválidos: %+v", *store.lastUpdateArg.Tags)
			}
		})
	}
}

func TestIncidenteService_Actualizar_TagDeOtroIncidente(t *testing.T) {
	store := &fakeIncidenteStore{}
	store.agregarIncidente(1, "socavon", true)
	store.agregarIncidente(2, "luz", true)
	store.agregarTag(1, "profundo", 1)
	ajeno := store.agregarTag(2, "poste", 1)
	svc := NewService(store, nil)

	_, err := svc.Actualizar(context.Background(), 1, actualizarConTags(
		TagEditado{ID: ptr(ajeno.ID), Nombre: "poste", Peso: 1},
	), uuid.New())
	if !errors.Is(err, ErrInvalido) {
		t.Fatalf("Actualizar() error = %v, want %v", err, ErrInvalido)
	}
	if got := resumenTags(store.tags); !slices.Equal(got, []string{"1:profundo:1", "2:poste:1"}) {
		t.Fatalf("tags tras el error = %v, want sin cambios", got)
	}
}

// Un UNIQUE roto en tags (carrera con otra petición) es ErrTagNameTaken, no
// el ErrNameTaken del nombre del incidente.
func TestIncidenteService_Actualizar_TagRepetidoEnLaBase(t *testing.T) {
	store := &fakeIncidenteStore{updateErr: &pgconn.PgError{Code: "23505", ConstraintName: "tags_incidente_id_nombre_key"}}
	store.agregarIncidente(1, "socavon", true)
	svc := NewService(store, nil)

	_, err := svc.Actualizar(context.Background(), 1, actualizarConTags(TagEditado{Nombre: "nuevo", Peso: 1}), uuid.New())
	if !errors.Is(err, ErrTagNameTaken) {
		t.Fatalf("Actualizar() error = %v, want %v", err, ErrTagNameTaken)
	}
}

// publicadorFalso guarda los eventos publicados.
type publicadorFalso struct{ eventos []realtime.Evento }

func (p *publicadorFalso) Publicar(evt realtime.Evento) { p.eventos = append(p.eventos, evt) }

func TestIncidenteService_Actualizar_PublicaReportesAfectados(t *testing.T) {
	r1, r2 := uuid.New(), uuid.New()
	store := &fakeIncidenteStore{reportesAfectados: []uuid.UUID{r1, r2}}
	store.agregarIncidente(1, "socavon", true)
	store.agregarTag(1, "a", 1)
	pub := &publicadorFalso{}
	svc := NewService(store, pub)

	if _, err := svc.Actualizar(context.Background(), 1, actualizarConTags(), uuid.New()); err != nil {
		t.Fatalf("Actualizar() error = %v", err)
	}
	var got []string
	for _, e := range pub.eventos {
		if e.Tipo != realtime.EventoReporteActualizado {
			t.Fatalf("evento = %+v, want tipo %s", e, realtime.EventoReporteActualizado)
		}
		// El stream llega a cualquier usuario: no debe decir qué admin fue.
		if e.UserID != "" {
			t.Fatalf("evento = %+v, want sin user_id", e)
		}
		got = append(got, e.ReporteID)
	}
	if want := []string{r1.String(), r2.String()}; !slices.Equal(got, want) {
		t.Fatalf("eventos publicados = %v, want %v", got, want)
	}

	// Si falla, no se publica nada.
	pub.eventos = nil
	store.updateErr = pgx.ErrNoRows
	if _, err := svc.Actualizar(context.Background(), 1, actualizarConTags(), uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Actualizar() error = %v, want %v", err, ErrNotFound)
	}
	if len(pub.eventos) != 0 {
		t.Fatalf("eventos tras el error = %v, want ninguno", pub.eventos)
	}
}

func TestIncidenteService_Actualizar_TagsSinVersion(t *testing.T) {
	store := &fakeIncidenteStore{}
	store.agregarIncidente(1, "socavon", true)
	svc := NewService(store, nil)

	actual := actualizarConTags()
	actual.VersionTags = nil
	if _, err := svc.Actualizar(context.Background(), 1, actual, uuid.New()); !errors.Is(err, ErrInvalido) {
		t.Fatalf("Actualizar() error = %v, want %v", err, ErrInvalido)
	}
	if store.updateCalled {
		t.Fatal("UpdateIncidente se llamó con tags sin version_tags")
	}

	// Sin tags no hace falta.
	sinTags := actualizarConTags()
	sinTags.Tags, sinTags.VersionTags = nil, nil
	if _, err := svc.Actualizar(context.Background(), 1, sinTags, uuid.New()); err != nil {
		t.Fatalf("Actualizar() sin tags error = %v", err)
	}
}

func TestIncidenteService_AgregarTags_LimiteDelCatalogo(t *testing.T) {
	store := &fakeIncidenteStore{}
	store.agregarIncidente(1, "socavon", true)
	for i := range maxTags - 1 {
		store.agregarTag(1, fmt.Sprintf("tag %d", i), 1)
	}
	svc := NewService(store, nil)

	_, err := svc.AgregarTags(context.Background(), 1, uuid.New(), []NuevoTag{{Nombre: "x"}, {Nombre: "y"}})
	if !errors.Is(err, ErrInvalido) {
		t.Fatalf("AgregarTags() error = %v, want %v", err, ErrInvalido)
	}
	if store.tagsCalled {
		t.Fatal("AgregarTags() llamó a CreateTags pasando el límite")
	}
	if _, err := svc.AgregarTags(context.Background(), 1, uuid.New(), []NuevoTag{{Nombre: "x"}}); err != nil {
		t.Fatalf("AgregarTags() hasta el límite: error = %v", err)
	}
}

// TestPlanearTags_CatalogoGrande prueba el límite de maxTags: un catálogo
// no puede pasar de 50, pero uno que ya pasaba (de antes de este límite) se
// puede editar sin perder tags, mientras no crezca.
func TestPlanearTags_CatalogoGrande(t *testing.T) {
	catalogo := func(n int) ([]sqlc.Tag, []TagEditado) {
		existentes := make([]sqlc.Tag, n)
		pedidos := make([]TagEditado, n)
		for i := range n {
			existentes[i] = sqlc.Tag{ID: i + 1, IncidenteID: 7, Nombre: fmt.Sprintf("t%d", i), Peso: 1}
			pedidos[i] = TagEditado{ID: ptr(i + 1), Nombre: fmt.Sprintf("t%d", i), Peso: 1}
		}
		return existentes, pedidos
	}

	// 50 -> 51: no.
	existentes, pedidos := catalogo(maxTags)
	if _, err := planearTags(existentes, append(pedidos, TagEditado{Nombre: "nuevo", Peso: 1})); !errors.Is(err, ErrInvalido) {
		t.Fatalf("crecer a %d: error = %v, want %v", maxTags+1, err, ErrInvalido)
	}

	// 60 existentes: editarlos todos (renombrar y cambiar un peso) sí.
	existentes, pedidos = catalogo(maxTags + 10)
	pedidos[0].Nombre, pedidos[1].Peso = "renombrado", 5
	plan, err := planearTags(existentes, pedidos)
	if err != nil {
		t.Fatalf("editar %d sin crecer: error = %v", len(pedidos), err)
	}
	if len(plan.Modificar) != 2 || len(plan.Borrar) != 0 || len(plan.Crear) != 0 {
		t.Fatalf("plan = %d modificar, %d borrar, %d crear; want 2, 0, 0", len(plan.Modificar), len(plan.Borrar), len(plan.Crear))
	}

	// Cambiar uno por otro nuevo sin crecer, también.
	cambio := append(slices.Clone(pedidos[1:]), TagEditado{Nombre: "otro", Peso: 1})
	if plan, err = planearTags(existentes, cambio); err != nil || len(plan.Borrar) != 1 || len(plan.Crear) != 1 {
		t.Fatalf("reemplazar uno: plan = %+v, error = %v", plan, err)
	}

	// Pero no crecer más de lo que ya tenía.
	if _, err := planearTags(existentes, append(pedidos, TagEditado{Nombre: "nuevo", Peso: 1})); !errors.Is(err, ErrInvalido) {
		t.Fatalf("crecer de %d: error = %v, want %v", len(existentes), err, ErrInvalido)
	}
}

func TestPlanearTags(t *testing.T) {
	existentes := []sqlc.Tag{
		{ID: 1, IncidenteID: 7, Nombre: "a", Peso: 1},
		{ID: 2, IncidenteID: 7, Nombre: "b", Peso: 2},
	}

	tests := []struct {
		name          string
		pedidos       []TagEditado
		wantCrear     []string
		wantModificar []string // "id:nombre:peso" nuevos
		wantBorrar    []int
	}{
		{
			name:    "mismos tags: nada que hacer",
			pedidos: []TagEditado{{ID: ptr(1), Nombre: "a", Peso: 1}, {ID: ptr(2), Nombre: "b", Peso: 2}},
		},
		{
			name:       "lista vacía: borra todos",
			pedidos:    []TagEditado{},
			wantBorrar: []int{1, 2},
		},
		{
			name:      "solo crear",
			pedidos:   []TagEditado{{ID: ptr(1), Nombre: "a", Peso: 1}, {ID: ptr(2), Nombre: "b", Peso: 2}, {Nombre: "c", Peso: 4}},
			wantCrear: []string{"c:4"},
		},
		{
			name:          "renombrar y cambiar peso",
			pedidos:       []TagEditado{{ID: ptr(1), Nombre: "A", Peso: 1}, {ID: ptr(2), Nombre: "b", Peso: 9}},
			wantModificar: []string{"1:A:1", "2:b:9"},
		},
		{
			name:          "intercambiar nombres",
			pedidos:       []TagEditado{{ID: ptr(1), Nombre: "b", Peso: 1}, {ID: ptr(2), Nombre: "a", Peso: 2}},
			wantModificar: []string{"1:b:1", "2:a:2"},
		},
		{
			// Reintentar un PUT ya aplicado: el tag que creó no se borra.
			name:          "sin id con el nombre de uno existente: es ese tag",
			pedidos:       []TagEditado{{ID: ptr(2), Nombre: "b", Peso: 2}, {Nombre: "A", Peso: 5}},
			wantModificar: []string{"1:A:5"},
		},
		{
			name:          "sin id con el nombre de uno que se renombra: es nuevo",
			pedidos:       []TagEditado{{ID: ptr(1), Nombre: "b", Peso: 1}, {Nombre: "a", Peso: 1}},
			wantCrear:     []string{"a:1"},
			wantModificar: []string{"1:b:1"},
			wantBorrar:    []int{2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, err := planearTags(existentes, tt.pedidos)
			if err != nil {
				t.Fatalf("planearTags() error = %v", err)
			}

			var crear, modificar []string
			var borrar []int
			for _, c := range plan.Crear {
				crear = append(crear, fmt.Sprintf("%s:%d", c.Nombre, c.Peso))
			}
			for _, m := range plan.Modificar {
				modificar = append(modificar, fmt.Sprintf("%d:%s:%d", m.Antes.ID, m.Nombre, m.Peso))
			}
			for _, b := range plan.Borrar {
				borrar = append(borrar, b.ID)
			}
			if !slices.Equal(crear, tt.wantCrear) || !slices.Equal(modificar, tt.wantModificar) || !slices.Equal(borrar, tt.wantBorrar) {
				t.Fatalf("planearTags() = crear %v, modificar %v, borrar %v; want crear %v, modificar %v, borrar %v",
					crear, modificar, borrar, tt.wantCrear, tt.wantModificar, tt.wantBorrar)
			}
		})
	}

	t.Run("id de otro incidente", func(t *testing.T) {
		_, err := planearTags(existentes, []TagEditado{{ID: ptr(99), Nombre: "x", Peso: 1}})
		if !errors.Is(err, ErrInvalido) {
			t.Fatalf("planearTags() error = %v, want %v", err, ErrInvalido)
		}
	})
}

// ptr devuelve un puntero al valor, para armar argumentos opcionales.
func ptr[T any](v T) *T { return &v }

func TestPtrIntEqual(t *testing.T) {
	cases := []struct {
		name string
		a, b *int
		want bool
	}{
		{name: "ambos nil", a: nil, b: nil, want: true},
		{name: "a nil, b con valor", a: nil, b: ptr(7), want: false},
		{name: "a con valor, b nil", a: ptr(7), b: nil, want: false},
		{name: "iguales", a: ptr(7), b: ptr(7), want: true},
		{name: "distintos", a: ptr(7), b: ptr(8), want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ptrIntEqual(tc.a, tc.b); got != tc.want {
				t.Fatalf("ptrIntEqual(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestPtrFloat64Equal(t *testing.T) {
	cases := []struct {
		name string
		a, b *float64
		want bool
	}{
		{name: "ambos nil", a: nil, b: nil, want: true},
		{name: "a nil, b con valor", a: nil, b: ptr(25.5), want: false},
		{name: "a con valor, b nil", a: ptr(25.5), b: nil, want: false},
		{name: "iguales", a: ptr(25.5), b: ptr(25.5), want: true},
		{name: "distintos", a: ptr(25.5), b: ptr(10.0), want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ptrFloat64Equal(tc.a, tc.b); got != tc.want {
				t.Fatalf("ptrFloat64Equal(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}
