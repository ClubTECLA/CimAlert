package reporte

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"io"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/exportacion"
	"github.com/ClubTECLA/cimalert/backend/internal/geo"
	"github.com/ClubTECLA/cimalert/backend/internal/realtime"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/xuri/excelize/v2"
)

// fakePublicador captura los eventos publicados por el servicio para
// verificar en los tests que se disparan solo en mutaciones exitosas.
type fakePublicador struct {
	ultimo    realtime.Evento
	publicado bool
}

func (f *fakePublicador) Publicar(evt realtime.Evento) {
	f.publicado = true
	f.ultimo = evt
}

func (f *fakePublicador) reset() {
	f.publicado = false
	f.ultimo = realtime.Evento{}
}

// fakeReporteStore implementa store en memoria.
// CreateReporte imita a la transacción real (reporte + location) y al
// trigger que mantiene puntos_origen, para que Obtener devuelva un detalle
// realista. CambiarEstadoReporte valida la transición igual que la real.
// Guarda los últimos parámetros de CreateReporte, ListReportesResumen,
// ListReportesPorUbicacion y ListReportesByUserId para revisarlos.
type fakeReporteStore struct {
	byID         map[uuid.UUID]sqlc.Reporte
	puntos       map[uuid.UUID]sqlc.GetPuntoOrigenByReporteIdRow
	comentarios  map[uuid.UUID][]sqlc.ListComentariosByReporteIdRow
	multimedia   map[uuid.UUID][]sqlc.Multimedia
	tags         map[uuid.UUID][]sqlc.ListTagsByReporteIdRow
	locations    map[uuid.UUID][]sqlc.Location
	confirmados  map[sqlc.ConfirmarReportePorUsuarioParams]bool
	resumen      []sqlc.ListReportesResumenRow
	cercanos     []sqlc.ListReportesPorUbicacionRow
	delUsuario   []sqlc.ListReportesByUserIdRow
	enArea       []sqlc.ListReportesEnAreaRow
	dependencias map[uuid.UUID]sqlc.Dependencia
	exportar     []sqlc.ListReportesExportarRow
	exportarPorID map[uuid.UUID]sqlc.GetReporteExportarByIdRow

	lastArg                   CreateTxParams
	lastListArg               sqlc.ListReportesResumenParams
	listCalled                bool
	lastAsignarDependenciaArg AsignarDependenciaTxParams
	asignarDependenciaCalled  bool

	lastCercanosArg   sqlc.ListReportesPorUbicacionParams
	lastDelUsuarioArg sqlc.ListReportesByUserIdParams
	lastEnAreaArg     string
	lastExportarArg   sqlc.ListReportesExportarParams
	exportarCalled    bool

	lastGetReporteExportarByID uuid.UUID
	exportarReporteCalled      bool

	lastCambiarEstadoArg CambiarEstadoTxParams
	cambiarEstadoCalled  bool

	lastCambiarHistoricoArg CambiarHistoricoTxParams
	cambiarHistoricoCalled  bool

	lastActualizarTagsArg ActualizarTagsTxParams
	actualizarTagsCalled  bool

	eliminarCalled bool

	createErr error
	listErr   error
}

func newFakeReporteStore() *fakeReporteStore {
	return &fakeReporteStore{
		byID:         map[uuid.UUID]sqlc.Reporte{},
		puntos:       map[uuid.UUID]sqlc.GetPuntoOrigenByReporteIdRow{},
		comentarios:  map[uuid.UUID][]sqlc.ListComentariosByReporteIdRow{},
		multimedia:   map[uuid.UUID][]sqlc.Multimedia{},
		tags:         map[uuid.UUID][]sqlc.ListTagsByReporteIdRow{},
		locations:    map[uuid.UUID][]sqlc.Location{},
		confirmados:  map[sqlc.ConfirmarReportePorUsuarioParams]bool{},
		dependencias: map[uuid.UUID]sqlc.Dependencia{},
		exportarPorID: map[uuid.UUID]sqlc.GetReporteExportarByIdRow{},
	}
}

func (f *fakeReporteStore) CreateReporte(_ context.Context, arg CreateTxParams) (Detalle, error) {
	f.lastArg = arg
	if f.createErr != nil {
		return Detalle{}, f.createErr
	}
	r := sqlc.Reporte{
		ID:            uuid.New(),
		IncidenteID:   arg.Reporte.IncidenteID,
		EsOficial:     arg.Reporte.EsOficial,
		Direccion:     arg.Reporte.Direccion,
		DependenciaID: arg.Reporte.DependenciaID,
		// El DEFAULT de la columna estado_actual.
		EstadoActual: sqlc.EstadoPendiente,
	}
	f.byID[r.ID] = r
	f.locations[r.ID] = []sqlc.Location{
		{ID: 1, ReporteID: r.ID, Latitude: arg.Latitude, Longitude: arg.Longitude, UserID: arg.UserID},
	}
	// Con una sola location, el centroide es esa misma location.
	f.puntos[r.ID] = sqlc.GetPuntoOrigenByReporteIdRow{Latitude: arg.Latitude, Longitude: arg.Longitude}
	return Detalle{
		Reporte:     r,
		Titulo:      "Socavón",
		Latitude:    arg.Latitude,
		Longitude:   arg.Longitude,
		Comentarios: []Comentario{},
		Multimedia:  []sqlc.Multimedia{},
		Tags:        []TagConteo{},
		Locations:   f.locations[r.ID],
	}, nil
}

// GetReporteById imita el JOIN con incidentes con una etiqueta fija.
func (f *fakeReporteStore) GetReporteById(_ context.Context, id uuid.UUID) (sqlc.GetReporteByIdRow, error) {
	r, ok := f.byID[id]
	if !ok {
		return sqlc.GetReporteByIdRow{}, pgx.ErrNoRows
	}
	return sqlc.GetReporteByIdRow{Reporte: r, IncidenteEtiqueta: "Socavón"}, nil
}

func (f *fakeReporteStore) GetPuntoOrigenByReporteId(_ context.Context, id uuid.UUID) (sqlc.GetPuntoOrigenByReporteIdRow, error) {
	p, ok := f.puntos[id]
	if !ok {
		return sqlc.GetPuntoOrigenByReporteIdRow{}, pgx.ErrNoRows
	}
	return p, nil
}

func (f *fakeReporteStore) ListComentariosByReporteId(_ context.Context, id uuid.UUID) ([]sqlc.ListComentariosByReporteIdRow, error) {
	return f.comentarios[id], nil
}

func (f *fakeReporteStore) ListMultimediaByReporteId(_ context.Context, id uuid.UUID) ([]sqlc.Multimedia, error) {
	return f.multimedia[id], nil
}

func (f *fakeReporteStore) ListTagsByReporteId(_ context.Context, id uuid.UUID) ([]sqlc.ListTagsByReporteIdRow, error) {
	return f.tags[id], nil
}

func (f *fakeReporteStore) ListLocationsByReporteId(_ context.Context, id uuid.UUID) ([]sqlc.Location, error) {
	return f.locations[id], nil
}

func (f *fakeReporteStore) ListReportesResumen(_ context.Context, arg sqlc.ListReportesResumenParams) ([]sqlc.ListReportesResumenRow, error) {
	f.listCalled = true
	f.lastListArg = arg
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.resumen, nil
}

func (f *fakeReporteStore) ListReportesPorUbicacion(_ context.Context, arg sqlc.ListReportesPorUbicacionParams) ([]sqlc.ListReportesPorUbicacionRow, error) {
	f.lastCercanosArg = arg
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.cercanos, nil
}

func (f *fakeReporteStore) ListReportesByUserId(_ context.Context, arg sqlc.ListReportesByUserIdParams) ([]sqlc.ListReportesByUserIdRow, error) {
	f.lastDelUsuarioArg = arg
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.delUsuario, nil
}

func (f *fakeReporteStore) CambiarEstadoReporte(_ context.Context, arg CambiarEstadoTxParams) (sqlc.Reporte, error) {
	f.cambiarEstadoCalled = true
	f.lastCambiarEstadoArg = arg
	r, ok := f.byID[arg.ID]
	if !ok {
		return sqlc.Reporte{}, pgx.ErrNoRows
	}
	if err := ValidarTransicion(r.EstadoActual, arg.Estado); err != nil {
		return sqlc.Reporte{}, err
	}
	r.EstadoActual = arg.Estado
	f.byID[arg.ID] = r
	return r, nil
}

func (f *fakeReporteStore) CambiarHistorico(_ context.Context, arg CambiarHistoricoTxParams) error {
	f.cambiarHistoricoCalled = true
	f.lastCambiarHistoricoArg = arg
	r, ok := f.byID[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	r.EsHistorico = arg.EsHistorico
	f.byID[arg.ID] = r
	return nil
}

func (f *fakeReporteStore) ListReportesEnArea(_ context.Context, poligono string) ([]sqlc.ListReportesEnAreaRow, error) {
	f.lastEnAreaArg = poligono
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.enArea, nil
}

// ListReportesExportar no filtra (eso lo hace el SQL y lo prueba el test de
// integración), pero sí respeta el LIMIT.
func (f *fakeReporteStore) ListReportesExportar(_ context.Context, arg sqlc.ListReportesExportarParams) ([]sqlc.ListReportesExportarRow, error) {
	f.exportarCalled = true
	f.lastExportarArg = arg
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.exportar[:min(len(f.exportar), arg.Limite)], nil
}

func (f *fakeReporteStore) GetReporteExportarById(_ context.Context, id uuid.UUID) (sqlc.GetReporteExportarByIdRow, error) {
	f.lastGetReporteExportarByID = id
	f.exportarReporteCalled = true
	r, ok := f.exportarPorID[id]
	if !ok {
		return sqlc.GetReporteExportarByIdRow{}, pgx.ErrNoRows
	}
	return r, nil
}

// ConfirmarReportePorUsuario simula la consulta: la FK hacia reporte y el
// UNIQUE (user_id, reporte_id), que deja sumar una vez por persona.
func (f *fakeReporteStore) ConfirmarReportePorUsuario(_ context.Context, arg sqlc.ConfirmarReportePorUsuarioParams) (int64, error) {
	r, ok := f.byID[arg.ReporteID]
	if !ok {
		return 0, &pgconn.PgError{Code: "23503", ConstraintName: "users_reports_reporte_id_fkey"}
	}
	if f.confirmados[arg] {
		return 0, nil
	}
	f.confirmados[arg] = true
	r.Avistamientos++
	f.byID[arg.ReporteID] = r
	return 1, nil
}

func TestReporteService_Crear(t *testing.T) {
	store := newFakeReporteStore()
	publicador := &fakePublicador{}
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, publicador)
	userID := uuid.New()

	fakeNuevoReporte := Nuevo{
		UserID:      userID,
		Rol:         RolCiudadano,
		IncidenteID: 42,
		Latitude:    32.5027,
		Longitude:   -117.00371,
		EsOficial:   false,
	}

	r, err := svc.Crear(context.Background(), fakeNuevoReporte)
	if err != nil {
		t.Fatalf("Crear() error = %v", err)
	}
	if r.Reporte.IncidenteID != 42 {
		t.Fatalf("Crear() = %+v, want incidenteID=%d", r.Reporte, 42)
	}
	// Crear relee el reporte con Obtener: el detalle ya trae el centroide y la
	// location inicial. La multimedia se sube después, así que empieza vacía.
	if r.Latitude != 32.5027 || r.Longitude != -117.00371 {
		t.Fatalf("Crear() centroide = (%v, %v), want (%v, %v)", r.Latitude, r.Longitude, 32.5027, -117.00371)
	}
	if len(r.Locations) != 1 || len(r.Multimedia) != 0 {
		t.Fatalf("Crear() locations = %v multimedia = %v, want 1 location y ninguna multimedia", r.Locations, r.Multimedia)
	}

	arg := store.lastArg
	if arg.UserID != userID || arg.Latitude != 32.5027 || arg.Longitude != -117.00371 {
		t.Fatalf("CreateReporte() arg = %+v, want userID=%v lat=%v lng=%v", arg, userID, 32.5027, -117.00371)
	}

	// Debe haberse publicado un evento de reporte creado con el id y usuario.
	if !publicador.publicado {
		t.Fatal("Crear() no publicó ningún evento SSE")
	}
	if publicador.ultimo.Tipo != realtime.EventoReporteCreado {
		t.Fatalf("evento publicado = %v, want %v", publicador.ultimo.Tipo, realtime.EventoReporteCreado)
	}
	if publicador.ultimo.ReporteID != r.Reporte.ID.String() {
		t.Fatalf("evento reporte_id = %v, want %v", publicador.ultimo.ReporteID, r.Reporte.ID)
	}
	if publicador.ultimo.UserID != userID.String() {
		t.Fatalf("evento user_id = %v, want %v", publicador.ultimo.UserID, userID)
	}
}

func TestReporteService_Crear_FueraDeZona(t *testing.T) {
	store := newFakeReporteStore()
	publicador := &fakePublicador{}
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, publicador)

	// Centro de San Diego.
	_, err := svc.Crear(context.Background(), Nuevo{
		UserID:      uuid.New(),
		Rol:         RolCiudadano,
		IncidenteID: 42,
		Latitude:    32.7157,
		Longitude:   -117.1611,
	})
	if !errors.Is(err, ErrCoordenadaInvalida) {
		t.Fatalf("Crear() error = %v, want %v", err, ErrCoordenadaInvalida)
	}
	if store.lastArg != (CreateTxParams{}) || len(store.byID) != 0 {
		t.Fatalf("Crear() guardó un reporte fuera de la zona: %+v", store.lastArg)
	}
	// Fallo de mutación: no debe publicarse ningún evento.
	if publicador.publicado {
		t.Fatal("Crear() fallido publicó un evento SSE inesperado")
	}
}

func TestReporteService_Crear_Direccion(t *testing.T) {
	ptr := func(s string) *string { return &s }
	tests := []struct {
		name      string
		direccion *string
		want      *string
	}{
		{"sin dirección", nil, nil},
		{"vacía", ptr(""), nil},
		{"solo espacios", ptr("   "), nil},
		{"con espacios alrededor", ptr("  Av. Revolución 1234 "), ptr("Av. Revolución 1234")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newFakeReporteStore()
			svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

			r, err := svc.Crear(context.Background(), Nuevo{
				UserID:      uuid.New(),
				Rol:         RolCiudadano,
				IncidenteID: 42,
				Latitude:    32.5027,
				Longitude:   -117.00371,
				Direccion:   tt.direccion,
			})
			if err != nil {
				t.Fatalf("Crear() error = %v", err)
			}
			got := r.Reporte.Direccion
			if (got == nil) != (tt.want == nil) || (got != nil && *got != *tt.want) {
				t.Fatalf("Crear() Direccion = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReporteService_Crear_EsOficial(t *testing.T) {
	tests := []struct {
		name    string
		rol     string
		wantErr error
	}{
		{"admin puede", "admin", nil},
		{"proteccion_civil puede", "proteccion_civil", nil},
		{"ciudadano no puede", RolCiudadano, ErrOficialNoPermitido},
		{"sin rol no puede", "", ErrOficialNoPermitido},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newFakeReporteStore()
			svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

			fakeNuevoReporte := Nuevo{
				UserID:      uuid.New(),
				Rol:         tt.rol,
				IncidenteID: 42,
				Latitude:    32.5027,
				Longitude:   -117.00371,
				EsOficial:   true,
			}
			r, err := svc.Crear(context.Background(), fakeNuevoReporte)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Crear() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if len(store.byID) != 0 {
					t.Fatalf("CreateReporte() creó %d reportes, want 0", len(store.byID))
				}
				return
			}
			if !store.lastArg.Reporte.EsOficial || !r.Reporte.EsOficial {
				t.Fatalf("Crear() EsOficial = %v (arg %v), want true", r.Reporte.EsOficial, store.lastArg.Reporte.EsOficial)
			}
		})
	}
}

func TestReporteService_Crear_NoOficialCiudadano(t *testing.T) {
	store := newFakeReporteStore()
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	fakeNuevoReporte := Nuevo{
		UserID:      uuid.New(),
		Rol:         RolCiudadano,
		IncidenteID: 42,
		Latitude:    32.5027,
		Longitude:   -117.00371,
		EsOficial:   false,
	}

	r, err := svc.Crear(context.Background(), fakeNuevoReporte)
	if err != nil {
		t.Fatalf("Crear() error = %v", err)
	}
	if r.Reporte.EsOficial {
		t.Fatalf("Crear() EsOficial = true, want false")
	}
}

func TestReporteService_Crear_DependenciaNoPermitidaParaCiudadano(t *testing.T) {
	store := newFakeReporteStore()
	store.dependencias[uuid.MustParse("550e8400-e29b-41d4-a716-446655440001")] = sqlc.Dependencia{ID: uuid.MustParse("550e8400-e29b-41d4-a716-446655440001"), Nombre: "Protección Civil", EstaActiva: true}
	publicador := &fakePublicador{}
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, publicador)

	depID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440001")
	_, err := svc.Crear(context.Background(), Nuevo{
		UserID:        uuid.New(),
		Rol:           RolCiudadano,
		IncidenteID:   42,
		Latitude:      32.5027,
		Longitude:     -117.00371,
		DependenciaID: &depID,
	})
	if !errors.Is(err, ErrAsignarDependenciaNoPermitido) {
		t.Fatalf("Crear() error = %v, want %v", err, ErrAsignarDependenciaNoPermitido)
	}
	if publicador.publicado {
		t.Fatal("Crear() no debía publicar evento cuando el rol no puede asignar dependencia")
	}
}

func TestReporteService_Crear_IncidenteNoExiste(t *testing.T) {
	store := newFakeReporteStore()
	store.createErr = &pgconn.PgError{Code: "23503", ConstraintName: "reporte_incidente_id_fkey"}
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	fakeNuevoReporte := Nuevo{
		UserID:      uuid.New(),
		Rol:         RolCiudadano,
		IncidenteID: 999,
		Latitude:    32.5027,
		Longitude:   -117.00371,
		EsOficial:   false,
	}

	_, err := svc.Crear(context.Background(), fakeNuevoReporte)
	if !errors.Is(err, ErrIncidenteNotFound) {
		t.Fatalf("Crear() error = %v, want %v", err, ErrIncidenteNotFound)
	}
}

func TestReporteService_Obtener(t *testing.T) {
	store := newFakeReporteStore()
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	fakeNuevoReporte := Nuevo{
		UserID:      uuid.New(),
		Rol:         RolCiudadano,
		IncidenteID: 42,
		Latitude:    32.5027,
		Longitude:   -117.00371,
		EsOficial:   false,
	}

	creado, err := svc.Crear(context.Background(), fakeNuevoReporte)
	if err != nil {
		t.Fatalf("Crear() error = %v", err)
	}
	id := creado.Reporte.ID
	store.comentarios[id] = []sqlc.ListComentariosByReporteIdRow{{ID: 1, ReporteID: id, Comentario: "sigue ahí", Username: "ana", RolName: "rescatista"}}
	store.tags[id] = []sqlc.ListTagsByReporteIdRow{{ID: 3, Nombre: "profundo", Count: 2}}

	r, err := svc.Obtener(context.Background(), id)
	if err != nil {
		t.Fatalf("Obtener() error = %v", err)
	}
	if r.Reporte.ID != id || r.Reporte.IncidenteID != 42 {
		t.Fatalf("Obtener() = %+v, want id=%v incidenteID=%d", r.Reporte, id, 42)
	}
	if r.Latitude != 32.5027 || r.Longitude != -117.00371 {
		t.Fatalf("Obtener() centroide = (%v, %v), want (%v, %v)", r.Latitude, r.Longitude, 32.5027, -117.00371)
	}
	if len(r.Comentarios) == 1 && (r.Comentarios[0].Username != "ana" || r.Comentarios[0].RolName != "rescatista") {
		t.Fatalf("Obtener() autor del comentario = %q/%q, want ana/rescatista", r.Comentarios[0].Username, r.Comentarios[0].RolName)
	}
	if len(r.Comentarios) != 1 || len(r.Tags) != 1 || len(r.Locations) != 1 || len(r.Multimedia) != 0 {
		t.Fatalf("Obtener() comentarios=%d tags=%d locations=%d multimedia=%d, want 1, 1, 1, 0",
			len(r.Comentarios), len(r.Tags), len(r.Locations), len(r.Multimedia))
	}
}

func TestReporteService_Obtener_NoEncontrado(t *testing.T) {
	svc := NewService(newFakeReporteStore(), &fakeArchivos{}, geo.PoligonoBC, nil)

	_, err := svc.Obtener(context.Background(), uuid.New())
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Obtener() error = %v, want %v", err, ErrNotFound)
	}
}

// ptr devuelve un puntero al valor, para armar argumentos opcionales.
func ptr[T any](v T) *T { return &v }

func TestReporteService_Listar_SinArea(t *testing.T) {
	store := newFakeReporteStore()
	store.resumen = []sqlc.ListReportesResumenRow{{ID: uuid.New(), IncidenteID: 2}}
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	rows, err := svc.Listar(context.Background(), nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("Listar() error = %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("Listar() = %d filas, want 1", len(rows))
	}
	if a := store.lastListArg; a.MinLat != nil || a.MaxLat != nil || a.MinLng != nil || a.MaxLng != nil {
		t.Fatalf("ListReportesResumen() arg = %+v, want todos nil", a)
	}
}

func TestReporteService_Listar_ConArea(t *testing.T) {
	store := newFakeReporteStore()
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	if _, err := svc.Listar(context.Background(), ptr(32.4), ptr(32.6), ptr(-117.2), ptr(-116.8)); err != nil {
		t.Fatalf("Listar() error = %v", err)
	}
	a := store.lastListArg
	if a.MinLat == nil || *a.MinLat != 32.4 || a.MaxLat == nil || *a.MaxLat != 32.6 ||
		a.MinLng == nil || *a.MinLng != -117.2 || a.MaxLng == nil || *a.MaxLng != -116.8 {
		t.Fatalf("ListReportesResumen() arg = %+v, want el área recibida", a)
	}
}

func TestReporteService_Listar_AreaIncompleta(t *testing.T) {
	store := newFakeReporteStore()
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	_, err := svc.Listar(context.Background(), ptr(32.4), nil, nil, nil)
	if !errors.Is(err, ErrAreaIncompleta) {
		t.Fatalf("Listar() error = %v, want %v", err, ErrAreaIncompleta)
	}
	if store.listCalled {
		t.Fatal("Listar() consultó la store con un área incompleta")
	}
}

func TestReporteService_Listar_AreaInvalida(t *testing.T) {
	tests := []struct {
		name                           string
		minLat, maxLat, minLng, maxLng float64
	}{
		{"latitud invertida", 32.6, 32.4, -117.2, -116.8},
		{"longitud invertida", 32.4, 32.6, -116.8, -117.2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(newFakeReporteStore(), &fakeArchivos{}, geo.PoligonoBC, nil)

			_, err := svc.Listar(context.Background(), ptr(tt.minLat), ptr(tt.maxLat), ptr(tt.minLng), ptr(tt.maxLng))
			if !errors.Is(err, ErrAreaInvalida) {
				t.Fatalf("Listar() error = %v, want %v", err, ErrAreaInvalida)
			}
		})
	}
}

func TestReporteService_Listar_ErrorStore(t *testing.T) {
	store := newFakeReporteStore()
	store.listErr = errors.New("db caída")
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	if _, err := svc.Listar(context.Background(), nil, nil, nil, nil); !errors.Is(err, store.listErr) {
		t.Fatalf("Listar() error = %v, want %v", err, store.listErr)
	}
}

func TestReporteService_ConfirmarCuentaUnaVezPorPersona(t *testing.T) {
	store := newFakeReporteStore()
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
	creado, err := svc.Crear(context.Background(), Nuevo{
		UserID:      uuid.New(),
		Rol:         RolCiudadano,
		IncidenteID: 42,
		Latitude:    32.5027,
		Longitude:   -117.00371,
	})
	if err != nil {
		t.Fatalf("Crear() error = %v", err)
	}
	id := creado.Reporte.ID
	ana, luis := uuid.New(), uuid.New()

	for _, paso := range []struct {
		nombre string
		userID uuid.UUID
		want   int
	}{
		{"primera vez", ana, 1},
		{"la misma persona repite", ana, 1},
		{"otra persona", luis, 2},
		{"la otra persona repite", luis, 2},
	} {
		d, err := svc.AgregarAvistamiento(context.Background(), paso.userID, id)
		if err != nil {
			t.Fatalf("%s: AgregarAvistamiento() error = %v", paso.nombre, err)
		}
		if d.Reporte.ID != id || d.Reporte.Avistamientos != paso.want {
			t.Fatalf("%s: AgregarAvistamiento() = %+v, want avistamientos=%d", paso.nombre, d.Reporte, paso.want)
		}
	}

	if err := svc.ConfirmarReporteDuplicado(context.Background(), ana, id); !errors.Is(err, ErrReporteYaConfirmado) {
		t.Fatalf("ConfirmarReporteDuplicado() repetido error = %v, want %v", err, ErrReporteYaConfirmado)
	}
	if err := svc.ConfirmarReporteDuplicado(context.Background(), uuid.New(), id); err != nil {
		t.Fatalf("ConfirmarReporteDuplicado() error = %v", err)
	}
	if got := store.byID[id].Avistamientos; got != 3 {
		t.Fatalf("avistamientos = %d, want 3", got)
	}
}

func TestReporteService_Confirmar_NoEncontrado(t *testing.T) {
	svc := NewService(newFakeReporteStore(), &fakeArchivos{}, geo.PoligonoBC, nil)

	if _, err := svc.AgregarAvistamiento(context.Background(), uuid.New(), uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("AgregarAvistamiento() error = %v, want %v", err, ErrNotFound)
	}
	if err := svc.ConfirmarReporteDuplicado(context.Background(), uuid.New(), uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ConfirmarReporteDuplicado() error = %v, want %v", err, ErrNotFound)
	}
}

func TestReporteService_ListarCercanos_SinFiltros(t *testing.T) {
	store := newFakeReporteStore()
	dependenciaID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440007")
	store.cercanos = []sqlc.ListReportesPorUbicacionRow{{ID: uuid.New(), DependenciaID: &dependenciaID, DistanciaM: 12.5}}
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	rows, err := svc.ListarCercanos(context.Background(), -117.0382, 32.5149, 2000, nil, nil, nil, 200)
	if err != nil {
		t.Fatalf("ListarCercanos() error = %v", err)
	}
	if len(rows) != 1 || rows[0].DistanciaM != 12.5 || rows[0].DependenciaID == nil || *rows[0].DependenciaID != uuid.MustParse("550e8400-e29b-41d4-a716-446655440007") {
		t.Fatalf("ListarCercanos() = %+v, want la fila de la store con dependencia_id=7", rows)
	}
	a := store.lastCercanosArg
	if a.Lng != -117.0382 || a.Lat != 32.5149 || a.Radio != 2000 || a.Limite != 200 {
		t.Fatalf("ListReportesPorUbicacion() arg = %+v, want el punto, radio y límite recibidos", a)
	}
	// nil es lo que la consulta interpreta como "sin filtro".
	if a.IncidenteIds != nil || a.Estados != nil || a.Desde != nil {
		t.Fatalf("ListReportesPorUbicacion() arg = %+v, want filtros nil", a)
	}
}

func TestReporteService_ListarCercanos_ConFiltros(t *testing.T) {
	store := newFakeReporteStore()
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
	desde := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	_, err := svc.ListarCercanos(context.Background(), -117.0382, 32.5149, 2000,
		[]int{2, 4}, []sqlc.Estado{sqlc.EstadoPendiente, sqlc.EstadoProbable}, &desde, 10)
	if err != nil {
		t.Fatalf("ListarCercanos() error = %v", err)
	}
	a := store.lastCercanosArg
	if !slices.Equal(a.IncidenteIds, []int{2, 4}) ||
		!slices.Equal(a.Estados, []string{"Pendiente", "Probable"}) ||
		a.Desde == nil || !a.Desde.Equal(desde) || a.Limite != 10 {
		t.Fatalf("ListReportesPorUbicacion() arg = %+v, want los filtros recibidos", a)
	}
}

func TestReporteService_ListarCercanos_ErrorDeStore(t *testing.T) {
	store := newFakeReporteStore()
	store.listErr = errors.New("db caída")
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	if _, err := svc.ListarCercanos(context.Background(), -117.0382, 32.5149, 2000, nil, nil, nil, 200); !errors.Is(err, store.listErr) {
		t.Fatalf("ListarCercanos() error = %v, want %v", err, store.listErr)
	}
}

func TestReporteService_ListarPorUsuario(t *testing.T) {
	store := newFakeReporteStore()
	store.delUsuario = []sqlc.ListReportesByUserIdRow{{ID: uuid.New()}}
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
	userID := uuid.New()

	rows, err := svc.ListarPorUsuario(context.Background(), userID, 10)
	if err != nil {
		t.Fatalf("ListarPorUsuario() error = %v", err)
	}
	if len(rows) != 1 || rows[0].ID != store.delUsuario[0].ID {
		t.Fatalf("ListarPorUsuario() = %+v, want la fila de la store", rows)
	}
	if a := store.lastDelUsuarioArg; a.UserID != userID || a.Limite != 10 {
		t.Fatalf("ListReportesByUserId() arg = %+v, want el usuario y límite recibidos", a)
	}
}

func TestReporteService_ListarPorUsuario_ErrorDeStore(t *testing.T) {
	store := newFakeReporteStore()
	store.listErr = errors.New("db caída")
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	if _, err := svc.ListarPorUsuario(context.Background(), uuid.New(), 200); !errors.Is(err, store.listErr) {
		t.Fatalf("ListarPorUsuario() error = %v, want %v", err, store.listErr)
	}
}

func TestReporteService_CambiarEstado_Rol(t *testing.T) {
	tests := []struct {
		rol     string
		wantErr error
	}{
		{"", ErrEstadoNoPermitido},
		{RolCiudadano, ErrEstadoNoPermitido},
		{"admin", nil},
		{"rescatista", nil},
		// Un rol que no existe en el baseline también puede: solo se excluye ciudadano.
		{"rol_nuevo", nil},
	}
	for _, tt := range tests {
		t.Run("rol "+tt.rol, func(t *testing.T) {
			store := newFakeReporteStore()
			svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
			creado, err := svc.Crear(context.Background(), Nuevo{
				UserID: uuid.New(), Rol: RolCiudadano, IncidenteID: 42, Latitude: 32.5, Longitude: -117,
			})
			if err != nil {
				t.Fatalf("Crear() error = %v", err)
			}

			actorID := uuid.New()
			r, err := svc.CambiarEstado(context.Background(), tt.rol, actorID, creado.Reporte.ID, sqlc.EstadoVerificado)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CambiarEstado() error = %v, want %v", err, tt.wantErr)
			}
			// Un rol sin permiso no debe llegar a la store (ni dejar historial).
			if store.cambiarEstadoCalled != (tt.wantErr == nil) {
				t.Fatalf("CambiarEstadoReporte llamado = %v, want %v", store.cambiarEstadoCalled, tt.wantErr == nil)
			}
			if tt.wantErr == nil {
				want := CambiarEstadoTxParams{ID: creado.Reporte.ID, Estado: sqlc.EstadoVerificado, Rol: tt.rol, ActorID: actorID}
				if store.lastCambiarEstadoArg != want {
					t.Fatalf("CambiarEstadoReporte recibió %+v, want %+v", store.lastCambiarEstadoArg, want)
				}
			}
			want := sqlc.EstadoVerificado
			if tt.wantErr != nil {
				r.Reporte = store.byID[creado.Reporte.ID]
				want = creado.Reporte.EstadoActual
			}
			if r.Reporte.EstadoActual != want {
				t.Fatalf("estado = %q, want %q", r.Reporte.EstadoActual, want)
			}
		})
	}
}

func TestReporteService_CambiarEstado_NoEncontrado(t *testing.T) {
	svc := NewService(newFakeReporteStore(), &fakeArchivos{}, geo.PoligonoBC, nil)

	_, err := svc.CambiarEstado(context.Background(), "admin", uuid.New(), uuid.New(), sqlc.EstadoVerificado)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("CambiarEstado() error = %v, want %v", err, ErrNotFound)
	}
}

func TestReporteService_CambiarEstado_Transicion(t *testing.T) {
	store := newFakeReporteStore()
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
	creado, err := svc.Crear(context.Background(), Nuevo{
		UserID: uuid.New(), Rol: RolCiudadano, IncidenteID: 42, Latitude: 32.5, Longitude: -117,
	})
	if err != nil {
		t.Fatalf("Crear() error = %v", err)
	}
	id := creado.Reporte.ID

	if _, err := svc.CambiarEstado(context.Background(), "admin", uuid.New(), id, sqlc.EstadoResuelto); err != nil {
		t.Fatalf("CambiarEstado(Resuelto) error = %v", err)
	}

	// Resuelto es final: no se puede reabrir.
	_, err = svc.CambiarEstado(context.Background(), "admin", uuid.New(), id, sqlc.EstadoPendiente)
	if !errors.Is(err, ErrTransicionInvalida) {
		t.Fatalf("CambiarEstado(Pendiente) error = %v, want %v", err, ErrTransicionInvalida)
	}
	if got := store.byID[id].EstadoActual; got != sqlc.EstadoResuelto {
		t.Fatalf("estado = %q, want %q", got, sqlc.EstadoResuelto)
	}
}

func TestReporteService_CambiarEstado_EstadoInvalido(t *testing.T) {
	store := newFakeReporteStore()
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	_, err := svc.CambiarEstado(context.Background(), "admin", uuid.New(), uuid.New(), sqlc.Estado("Arreglado"))
	if !errors.Is(err, ErrEstadoInvalido) {
		t.Fatalf("CambiarEstado() error = %v, want %v", err, ErrEstadoInvalido)
	}
	if store.cambiarEstadoCalled {
		t.Fatal("CambiarEstado() llegó a la store con un estado fuera del enum")
	}
}

func TestReporteService_ListarPorUsuario_Titulo(t *testing.T) {
	store := newFakeReporteStore()
	direccion := "Av. Revolución 1234"
	store.delUsuario = []sqlc.ListReportesByUserIdRow{{ID: uuid.New(), IncidenteEtiqueta: "Socavón", Direccion: &direccion}}
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	rows, err := svc.ListarPorUsuario(context.Background(), uuid.New(), 10)
	if err != nil {
		t.Fatalf("ListarPorUsuario() error = %v", err)
	}
	if want := "Socavón en Av. Revolución 1234"; len(rows) != 1 || rows[0].Titulo != want {
		t.Fatalf("ListarPorUsuario() = %+v, want titulo %q", rows, want)
	}
}

// ActualizarTags imita la transacción real solo en lo que el servicio ve:
// pgx.ErrNoRows si el reporte no existe. Qué tags son válidos y los conteos
// los decide la base (ver TestActualizarTagsReporte).
func (f *fakeReporteStore) ActualizarTags(_ context.Context, arg ActualizarTagsTxParams) error {
	f.actualizarTagsCalled = true
	f.lastActualizarTagsArg = arg
	if _, ok := f.byID[arg.ReporteID]; !ok {
		return pgx.ErrNoRows
	}
	return nil
}

func TestReporteService_ActualizarTags_QuitaRepetidos(t *testing.T) {
	store := newFakeReporteStore()
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
	creado, err := svc.Crear(context.Background(), Nuevo{
		UserID: uuid.New(), Rol: RolCiudadano, IncidenteID: 42, Latitude: 32.5, Longitude: -117,
	})
	if err != nil {
		t.Fatalf("Crear() error = %v", err)
	}
	userID := uuid.New()

	r, err := svc.ActualizarTags(context.Background(), "admin", userID, creado.Reporte.ID, []int{3, 1, 3, 1})
	if err != nil {
		t.Fatalf("ActualizarTags() error = %v", err)
	}
	if r.Reporte.ID != creado.Reporte.ID {
		t.Fatalf("ActualizarTags() id = %v, want %v", r.Reporte.ID, creado.Reporte.ID)
	}
	arg := store.lastActualizarTagsArg
	if arg.UserID != userID || arg.ReporteID != creado.Reporte.ID || !slices.Equal(arg.TagIDs, []int{3, 1}) {
		t.Fatalf("ActualizarTags() arg = %+v, want userID=%v tagIDs=[3 1]", arg, userID)
	}

	// Una lista nil (o vacía) llega como vacía, no como nil: así la store
	// quita todos los del usuario.
	if _, err := svc.ActualizarTags(context.Background(), "admin", userID, creado.Reporte.ID, nil); err != nil {
		t.Fatalf("ActualizarTags(nil) error = %v", err)
	}
	if got := store.lastActualizarTagsArg.TagIDs; got == nil || len(got) != 0 {
		t.Fatalf("ActualizarTags(nil) tagIDs = %#v, want []int{}", got)
	}
}

func TestReporteService_ActualizarTags_Demasiados(t *testing.T) {
	store := newFakeReporteStore()
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	tags := make([]int, MaxTagsPorPeticion+1)
	for i := range tags {
		tags[i] = i + 1
	}
	_, err := svc.ActualizarTags(context.Background(), "admin", uuid.New(), uuid.New(), tags)
	if !errors.Is(err, ErrDemasiadosTags) {
		t.Fatalf("ActualizarTags() error = %v, want %v", err, ErrDemasiadosTags)
	}
	if store.actualizarTagsCalled {
		t.Fatal("ActualizarTags() llegó a la store con demasiados tags")
	}
}

func TestReporteService_ActualizarTags_NoEncontrado(t *testing.T) {
	svc := NewService(newFakeReporteStore(), &fakeArchivos{}, geo.PoligonoBC, nil)

	_, err := svc.ActualizarTags(context.Background(), "admin", uuid.New(), uuid.New(), []int{1})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("ActualizarTags() error = %v, want %v", err, ErrNotFound)
	}
}

func TestReporteService_AsignarDependencia_IdempotenteNoPublica(t *testing.T) {
	store := newFakeReporteStore()
	publicador := &fakePublicador{}
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, publicador)

	creado, err := svc.Crear(context.Background(), Nuevo{
		UserID: uuid.New(), Rol: "admin", IncidenteID: 42, Latitude: 32.5, Longitude: -117,
	})
	if err != nil {
		t.Fatalf("Crear() error = %v", err)
	}
	publicador.reset()

	// Asignar el mismo valor (nil -> nil) no debe publicar evento.
	_, err = svc.AsignarDependencia(context.Background(), "admin", uuid.New(), creado.Reporte.ID, nil, nil, nil)
	if err != nil {
		t.Fatalf("AsignarDependencia() error = %v", err)
	}
	if publicador.publicado {
		t.Fatal("AsignarDependencia() no debía publicar evento cuando no hubo cambio")
	}

	// Si la precondición no coincide, debe fallar con conflicto y no cambiar.
	otro := uuid.MustParse("550e8400-e29b-41d4-a716-446655440099")
	_, err = svc.AsignarDependencia(context.Background(), "admin", uuid.New(), creado.Reporte.ID, nil, &otro, nil)
	if !errors.Is(err, ErrDependenciaConflicto) {
		t.Fatalf("AsignarDependencia() error = %v, want %v", err, ErrDependenciaConflicto)
	}

	// Cambio válido cuando la precondición coincide.
	depID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440001")
	store.dependencias[depID] = sqlc.Dependencia{ID: depID, Nombre: "CFE", EstaActiva: true}
	publicador.reset()
	res, err := svc.AsignarDependencia(context.Background(), "admin", uuid.New(), creado.Reporte.ID, &depID, nil, nil)
	if err != nil {
		t.Fatalf("AsignarDependencia() cambio válido error = %v", err)
	}
	if res.Reporte.DependenciaID == nil || *res.Reporte.DependenciaID != depID {
		t.Fatalf("dependencia_id = %v, want %d", res.Reporte.DependenciaID, depID)
	}
	if !publicador.publicado {
		t.Fatal("AsignarDependencia() debía publicar evento en cambio real")
	}
}

// EliminarReporte imita el DELETE con su cascada: el reporte y su
// multimedia dejan de existir.
func (f *fakeReporteStore) EliminarReporte(_ context.Context, _ string, id, _ uuid.UUID) error {
	f.eliminarCalled = true
	if _, ok := f.byID[id]; !ok {
		return pgx.ErrNoRows
	}
	delete(f.byID, id)
	delete(f.multimedia, id)
	return nil
}

func (f *fakeReporteStore) GetDependenciaById(_ context.Context, id uuid.UUID) (sqlc.Dependencia, error) {
	d, ok := f.dependencias[id]
	if !ok {
		return sqlc.Dependencia{}, pgx.ErrNoRows
	}
	return d, nil
}

func (f *fakeReporteStore) GetDependenciaActivaById(_ context.Context, id uuid.UUID) (sqlc.Dependencia, error) {
	d, ok := f.dependencias[id]
	if !ok || !d.EstaActiva {
		return sqlc.Dependencia{}, pgx.ErrNoRows
	}
	return d, nil
}

func (f *fakeReporteStore) LockDependenciaById(_ context.Context, id uuid.UUID) (sqlc.Dependencia, error) {
	return f.GetDependenciaById(context.Background(), id)
}

func (f *fakeReporteStore) AsignarDependenciaReporte(_ context.Context, arg AsignarDependenciaTxParams) (Detalle, bool, error) {
	f.lastAsignarDependenciaArg = arg
	f.asignarDependenciaCalled = true
	r, ok := f.byID[arg.ReporteID]
	if !ok {
		return Detalle{}, false, pgx.ErrNoRows
	}
	if !igualUUIDPtr(r.DependenciaID, arg.DependenciaIDEsperada) {
		return Detalle{}, false, ErrDependenciaConflicto
	}
	cambio := !igualUUIDPtr(r.DependenciaID, arg.DependenciaID)
	r.DependenciaID = arg.DependenciaID
	f.byID[arg.ReporteID] = r
	punto, _ := f.puntos[arg.ReporteID]
	return Detalle{
		Reporte:     r,
		Titulo:      "t",
		Latitude:    punto.Latitude,
		Longitude:   punto.Longitude,
		Comentarios: []Comentario{},
		Multimedia:  []sqlc.Multimedia{},
		Tags:        []TagConteo{},
		Locations:   []sqlc.Location{},
	}, cambio, nil
}

// fakeArchivos implementa Archivos en memoria: guarda las rutas que se
// pidieron borrar y falla con err si lo tiene.
type fakeArchivos struct {
	borrados []string
	err      error
}

func (f *fakeArchivos) Borrar(_ context.Context, path string) error {
	f.borrados = append(f.borrados, path)
	return f.err
}

// crearParaEliminar crea un reporte de creador con una foto en multimedia.
func crearParaEliminar(t *testing.T, store *fakeReporteStore, svc *Service, creador uuid.UUID) uuid.UUID {
	t.Helper()
	r, err := svc.Crear(context.Background(), Nuevo{
		UserID: creador, Rol: RolCiudadano, IncidenteID: 42, Latitude: 32.5, Longitude: -117,
	})
	if err != nil {
		t.Fatalf("Crear() error = %v", err)
	}
	store.multimedia[r.Reporte.ID] = []sqlc.Multimedia{{ID: 1, ReporteID: r.Reporte.ID, UserID: creador, Path: "reportes/foto.jpg"}}
	return r.Reporte.ID
}

func TestReporteService_Eliminar_Permisos(t *testing.T) {
	creador := uuid.New()
	tests := []struct {
		name    string
		rol     string
		userID  uuid.UUID
		wantErr error
	}{
		{name: "un gestor que no lo creó", rol: "admin", userID: uuid.New()},
		{name: "otro rol de gestión", rol: "rescatista", userID: uuid.New()},
		{name: "el creador ciudadano", rol: RolCiudadano, userID: creador, wantErr: ErrEliminarNoPermitido},
		{name: "otro ciudadano", rol: RolCiudadano, userID: uuid.New(), wantErr: ErrEliminarNoPermitido},
		{name: "rol vacío", rol: "", userID: creador, wantErr: ErrEliminarNoPermitido},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newFakeReporteStore()
			archivos := &fakeArchivos{}
			svc := NewService(store, archivos, geo.PoligonoBC, nil)
			id := crearParaEliminar(t, store, svc, creador)

			err := svc.Eliminar(context.Background(), tt.rol, tt.userID, id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Eliminar() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if store.eliminarCalled || len(archivos.borrados) != 0 {
					t.Fatal("Eliminar() sin permiso llegó a borrar el reporte o sus archivos")
				}
				return
			}
			if _, ok := store.byID[id]; ok {
				t.Fatal("Eliminar() no borró el reporte")
			}
			if !slices.Equal(archivos.borrados, []string{"reportes/foto.jpg"}) {
				t.Fatalf("archivos borrados = %v, want [reportes/foto.jpg]", archivos.borrados)
			}
		})
	}
}

func TestReporteService_Eliminar_NoEncontrado(t *testing.T) {
	store := newFakeReporteStore()
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	err := svc.Eliminar(context.Background(), "admin", uuid.New(), uuid.New())
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Eliminar() error = %v, want %v", err, ErrNotFound)
	}
}

// Si multimedia no borra el archivo, el reporte ya está borrado: el error
// solo se registra y la petición sale bien.
func TestReporteService_Eliminar_FallaBorrarArchivo(t *testing.T) {
	store := newFakeReporteStore()
	archivos := &fakeArchivos{err: errors.New("multimedia caído")}
	svc := NewService(store, archivos, geo.PoligonoBC, nil)
	creador := uuid.New()
	id := crearParaEliminar(t, store, svc, creador)

	if err := svc.Eliminar(context.Background(), "admin", uuid.New(), id); err != nil {
		t.Fatalf("Eliminar() error = %v, want nil", err)
	}
	if len(archivos.borrados) != 1 {
		t.Fatalf("archivos borrados = %v, want 1 intento", archivos.borrados)
	}
}

func TestReporteService_ActualizarTags_FueraDeRango(t *testing.T) {
	for _, id := range []int{math.MaxInt32 + 1, math.MinInt32 - 1} {
		store := newFakeReporteStore()
		svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

		_, err := svc.ActualizarTags(context.Background(), "admin", uuid.New(), uuid.New(), []int{1, id})
		if !errors.Is(err, ErrTagInvalido) {
			t.Fatalf("ActualizarTags(%d) error = %v, want %v", id, err, ErrTagInvalido)
		}
		if store.actualizarTagsCalled {
			t.Fatalf("ActualizarTags(%d) llegó a la store con un id fuera de int4", id)
		}
	}
}

func TestReporteService_CambiarHistorico(t *testing.T) {
	tests := []struct {
		rol     string
		wantErr error
	}{
		{"", ErrHistoricoNoPermitido},
		{RolCiudadano, ErrHistoricoNoPermitido},
		{"admin", nil},
		{"moderador", nil},
		{"analista", nil},
		{"proteccion_civil", nil},
		{"rescatista", nil},
	}
	for _, tt := range tests {
		t.Run("rol "+tt.rol, func(t *testing.T) {
			store := newFakeReporteStore()
			svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
			creado, err := svc.Crear(context.Background(), Nuevo{
				UserID: uuid.New(), Rol: RolCiudadano, IncidenteID: 42, Latitude: 32.5, Longitude: -117,
			})
			if err != nil {
				t.Fatalf("Crear() error = %v", err)
			}

			actorID := uuid.New()
			r, err := svc.CambiarHistorico(context.Background(), tt.rol, actorID, creado.Reporte.ID, true)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CambiarHistorico() error = %v, want %v", err, tt.wantErr)
			}
			if store.cambiarHistoricoCalled != (tt.wantErr == nil) {
				t.Fatalf("CambiarHistorico llamado en la store = %v, want %v", store.cambiarHistoricoCalled, tt.wantErr == nil)
			}
			if tt.wantErr != nil {
				return
			}
			want := CambiarHistoricoTxParams{ID: creado.Reporte.ID, EsHistorico: true, Rol: tt.rol, ActorID: actorID}
			if store.lastCambiarHistoricoArg != want {
				t.Fatalf("CambiarHistorico recibió %+v, want %+v", store.lastCambiarHistoricoArg, want)
			}
			if !r.Reporte.EsHistorico {
				t.Fatalf("EsHistorico = false, want true")
			}

			r, err = svc.CambiarHistorico(context.Background(), tt.rol, actorID, creado.Reporte.ID, false)
			if err != nil || r.Reporte.EsHistorico {
				t.Fatalf("desmarcar: EsHistorico = %v, err = %v, want false, nil", r.Reporte.EsHistorico, err)
			}
		})
	}
}

func TestReporteService_CambiarHistorico_NoEncontrado(t *testing.T) {
	svc := NewService(newFakeReporteStore(), &fakeArchivos{}, geo.PoligonoBC, nil)
	_, err := svc.CambiarHistorico(context.Background(), "admin", uuid.New(), uuid.New(), true)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("CambiarHistorico() error = %v, want ErrNotFound", err)
	}
}

func TestReporteService_ListarEnArea(t *testing.T) {
	store := newFakeReporteStore()
	direccion := "Av. Revolución 1234"
	store.enArea = []sqlc.ListReportesEnAreaRow{
		{ID: uuid.New(), IncidenteEtiqueta: "Socavón", Direccion: &direccion},
	}
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
	poligono := geo.Poligono{
		{Lat: 32.5, Lon: -117.1},
		{Lat: 32.5, Lon: -116.9},
		{Lat: 32.7, Lon: -117.0},
	}

	rows, err := svc.ListarEnArea(t.Context(), poligono)
	if err != nil {
		t.Fatalf("ListarEnArea() error = %v, want nil", err)
	}
	if want := "Socavón en Av. Revolución 1234"; len(rows) != 1 || rows[0].Titulo != want {
		t.Fatalf("ListarEnArea() = %+v, want titulo %q", rows, want)
	}
	if want := poligono.GeoJSON(); store.lastEnAreaArg != want {
		t.Fatalf("ListReportesEnArea() arg = %q, want %q", store.lastEnAreaArg, want)
	}
}

func TestReporteService_ListarEnArea_ErrorDeStore(t *testing.T) {
	store := newFakeReporteStore()
	store.listErr = errors.New("db caída")
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	poligono := geo.Poligono{
		{Lat: 32.5, Lon: -117.1},
		{Lat: 32.5, Lon: -116.9},
		{Lat: 32.7, Lon: -117.0},
	}
	if _, err := svc.ListarEnArea(t.Context(), poligono); !errors.Is(err, store.listErr) {
		t.Fatalf("ListarEnArea() error = %v, want %v", err, store.listErr)
	}
}

func TestReporteService_Exportar_SoloRolesQueGestionan(t *testing.T) {
	for rol, want := range map[string]error{
		"":                 ErrExportarNoPermitido, // token anterior al claim "rol"
		"ciudadano":        ErrExportarNoPermitido,
		"admin":            nil,
		"moderador":        nil,
		"analista":         nil,
		"proteccion_civil": nil,
		"rescatista":       nil,
		"rol_nuevo":        nil,
	} {
		store := newFakeReporteStore()
		svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
		if _, err := svc.Exportar(t.Context(), rol, FiltroExportar{}, exportacion.FormatoCSV); !errors.Is(err, want) {
			t.Errorf("Exportar(rol %q) error = %v, want %v", rol, err, want)
		}
		if store.exportarCalled != (want == nil) {
			t.Errorf("Exportar(rol %q): consultó la base = %v, want %v", rol, store.exportarCalled, want == nil)
		}
	}
}

func TestReporteService_Exportar_PasaElFiltro(t *testing.T) {
	desde := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	hasta := desde.AddDate(0, 1, 0)

	tests := []struct {
		name   string
		filtro FiltroExportar
		want   sqlc.ListReportesExportarParams
	}{
		// Las listas vacías llegan como nil: un arreglo vacío no dejaría pasar nada.
		{"sin filtro", FiltroExportar{IncidenteIDs: []int{}, ExcluirIncidenteIDs: []int{}, Estados: []sqlc.Estado{}},
			sqlc.ListReportesExportarParams{Limite: LimiteExportar + 1}},
		{"completo", FiltroExportar{
			IncidenteIDs: []int{2, 6}, Estados: []sqlc.Estado{sqlc.EstadoPendiente, sqlc.EstadoResuelto},
			Desde: &desde, Hasta: &hasta, SoloOficiales: true, IncluirHistoricos: true,
		}, sqlc.ListReportesExportarParams{
			IncidenteIds: []int{2, 6}, Estados: []string{"Pendiente", "Resuelto"},
			Desde: &desde, Hasta: &hasta, SoloOficiales: true, IncluirHistoricos: true, Limite: LimiteExportar + 1,
		}},
		{"excluir tipos", FiltroExportar{ExcluirIncidenteIDs: []int{3}},
			sqlc.ListReportesExportarParams{ExcluirIncidenteIds: []int{3}, Limite: LimiteExportar + 1}},
		{"mismo instante", FiltroExportar{Desde: &desde, Hasta: &desde},
			sqlc.ListReportesExportarParams{Desde: &desde, Hasta: &desde, Limite: LimiteExportar + 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newFakeReporteStore()
			svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
			if _, err := svc.Exportar(t.Context(), "admin", tt.filtro, exportacion.FormatoCSV); err != nil {
				t.Fatalf("Exportar() error = %v, want nil", err)
			}
			if !reflect.DeepEqual(store.lastExportarArg, tt.want) {
				t.Errorf("ListReportesExportar() arg = %+v, want %+v", store.lastExportarArg, tt.want)
			}
		})
	}
}

func TestReporteService_Exportar_FiltroInvalido(t *testing.T) {
	desde := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	hasta := desde.AddDate(0, -1, 0)

	tests := []struct {
		name   string
		filtro FiltroExportar
		want   error
	}{
		{"periodo invertido", FiltroExportar{Desde: &desde, Hasta: &hasta}, ErrPeriodoInvalido},
		{"incidente mayor que int4", FiltroExportar{IncidenteIDs: []int{1, math.MaxInt32 + 1}}, ErrIncidenteInvalido},
		{"excluido mayor que int4", FiltroExportar{ExcluirIncidenteIDs: []int{math.MaxInt32 + 1}}, ErrIncidenteInvalido},
		{"incidente menor que int4", FiltroExportar{IncidenteIDs: []int{math.MinInt32 - 1}}, ErrIncidenteInvalido},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newFakeReporteStore()
			svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
			if _, err := svc.Exportar(t.Context(), "admin", tt.filtro, exportacion.FormatoCSV); !errors.Is(err, tt.want) {
				t.Errorf("Exportar() error = %v, want %v", err, tt.want)
			}
			if store.exportarCalled {
				t.Error("Exportar() consultó la base con un filtro inválido")
			}
		})
	}
}

func TestReporteService_Exportar_Formato(t *testing.T) {
	store := newFakeReporteStore()
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
	// Las 05:00 UTC del día 20 todavía son el 19 en Tijuana.
	svc.ahora = func() time.Time { return time.Date(2026, 12, 20, 5, 0, 0, 0, time.UTC) }

	for _, tt := range []struct {
		formato                     exportacion.Formato
		nombre, contentType, inicio string
	}{
		{exportacion.FormatoCSV, "reportes-2026-12-19.csv", "text/csv", "\xEF\xBB\xBFID,"},
		{"", "reportes-2026-12-19.csv", "text/csv", "\xEF\xBB\xBFID,"},
		{exportacion.FormatoXLSX, "reportes-2026-12-19.xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "PK"},
	} {
		a, err := svc.Exportar(t.Context(), "admin", FiltroExportar{}, tt.formato)
		if err != nil {
			t.Fatalf("Exportar(%q) error = %v, want nil", tt.formato, err)
		}
		if a.Nombre != tt.nombre || a.ContentType != tt.contentType || !bytes.HasPrefix(a.Contenido, []byte(tt.inicio)) {
			t.Errorf("Exportar(%q) = %s (%s), want %s (%s) que empiece con %q", tt.formato, a.Nombre, a.ContentType, tt.nombre, tt.contentType, tt.inicio)
		}
	}
}

// Justo el límite se exporta completo; con uno más no sale un archivo cortado.
func TestReporteService_Exportar_Limite(t *testing.T) {
	store := newFakeReporteStore()
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	store.exportar = make([]sqlc.ListReportesExportarRow, LimiteExportar)
	a, err := svc.Exportar(t.Context(), "admin", FiltroExportar{}, exportacion.FormatoCSV)
	if err != nil {
		t.Fatalf("Exportar() con %d reportes: error = %v, want nil", LimiteExportar, err)
	}
	if got := bytes.Count(a.Contenido, []byte("\n")); got != LimiteExportar+1 {
		t.Errorf("Exportar() = %d renglones, want %d", got, LimiteExportar+1)
	}

	store.exportar = make([]sqlc.ListReportesExportarRow, LimiteExportar+1)
	if _, err := svc.Exportar(t.Context(), "admin", FiltroExportar{}, exportacion.FormatoCSV); !errors.Is(err, ErrDemasiadosReportes) {
		t.Errorf("Exportar() con %d reportes: error = %v, want %v", LimiteExportar+1, err, ErrDemasiadosReportes)
	}
}

func TestReporteService_Exportar_ErrorDeStore(t *testing.T) {
	store := newFakeReporteStore()
	store.listErr = errors.New("db caída")
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
	if _, err := svc.Exportar(t.Context(), "admin", FiltroExportar{}, exportacion.FormatoCSV); !errors.Is(err, store.listErr) {
		t.Fatalf("Exportar() error = %v, want %v", err, store.listErr)
	}
}

func TestReporteService_ExportarReporte_SoloRolesQueGestionan(t *testing.T) {
	id := uuid.New()
	direccion := "Av. Revolución 1234"
	fila := sqlc.GetReporteExportarByIdRow{
		ID:            id,
		CreatedAt:     time.Date(2026, 12, 20, 5, 0, 0, 0, time.UTC),
		Categoria:     "Socavón",
		EstadoActual:  sqlc.EstadoVerificado,
		Direccion:     &direccion,
		Latitude:      32.5027,
		Longitude:     -117.00371,
		Avistamientos: 3,
		EsOficial:     true,
		EsHistorico:   false,
	}
	for rol, want := range map[string]error{
		"":                 ErrExportarNoPermitido, // token anterior al claim "rol"
		"ciudadano":        ErrExportarNoPermitido,
		"admin":            nil,
		"moderador":        nil,
		"analista":         nil,
		"proteccion_civil": nil,
		"rescatista":       nil,
		"rol_nuevo":        nil,
	} {
		store := newFakeReporteStore()
		store.exportarPorID[id] = fila
		svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
		if _, err := svc.ExportarReporte(t.Context(), id, rol, exportacion.FormatoCSV); !errors.Is(err, want) {
			t.Errorf("ExportarReporte(rol %q) error = %v, want %v", rol, err, want)
		}
		if want == nil && (!store.exportarReporteCalled || store.lastGetReporteExportarByID != id) {
			t.Errorf("ExportarReporte(rol %q): consultó la base con id=%v, want %v", rol, store.lastGetReporteExportarByID, id)
		}
	}
}

func TestReporteService_ExportarReporte_NoEncontrado(t *testing.T) {
	store := newFakeReporteStore()
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)

	_, err := svc.ExportarReporte(t.Context(), uuid.New(), "admin", exportacion.FormatoCSV)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("ExportarReporte() error = %v, want %v", err, ErrNotFound)
	}
}

func TestReporteService_ExportarReporte_Formato(t *testing.T) {
	store := newFakeReporteStore()
	id := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	direccion := "Av. Revolución 1234"
	store.exportarPorID[id] = sqlc.GetReporteExportarByIdRow{
		ID:            id,
		CreatedAt:     time.Date(2026, 12, 20, 5, 0, 0, 0, time.UTC),
		Categoria:     "Socavón",
		EstadoActual:  sqlc.EstadoVerificado,
		Direccion:     &direccion,
		Latitude:      32.5027,
		Longitude:     -117.00371,
		Avistamientos: 3,
		EsOficial:     true,
		EsHistorico:   false,
	}
	svc := NewService(store, &fakeArchivos{}, geo.PoligonoBC, nil)
	// Las 05:00 UTC del día 20 todavía son el 19 en Tijuana.
	svc.ahora = func() time.Time { return time.Date(2026, 12, 20, 5, 0, 0, 0, time.UTC) }

	wantEncabezado := []string{
		"ID", "Fecha (hora de Tijuana)", "Categoría", "Estado", "Dirección",
		"Latitud", "Longitud", "Avistamientos", "Oficial", "Histórico",
	}
	wantFila := []string{
		id.String(), "2026-12-19 21:00", "Socavón", "Verificado", "Av. Revolución 1234",
		"32.5027", "-117.00371", "3", "Sí", "No",
	}

	for _, tt := range []struct {
		formato                     exportacion.Formato
		nombre, contentType, inicio string
	}{
		{exportacion.FormatoCSV, "reporte-550e8400-e29b-41d4-a716-446655440000-2026-12-19.csv", "text/csv", "\xEF\xBB\xBFID,"},
		{exportacion.FormatoXLSX, "reporte-550e8400-e29b-41d4-a716-446655440000-2026-12-19.xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "PK"},
	} {
		t.Run(string(tt.formato), func(t *testing.T) {
			a, err := svc.ExportarReporte(t.Context(), id, "admin", tt.formato)
			if err != nil {
				t.Fatalf("ExportarReporte(%q) error = %v, want nil", tt.formato, err)
			}
			if a.Nombre != tt.nombre || a.ContentType != tt.contentType || !bytes.HasPrefix(a.Contenido, []byte(tt.inicio)) {
				t.Errorf("ExportarReporte(%q) = %s (%s), want %s (%s) que empiece con %q", tt.formato, a.Nombre, a.ContentType, tt.nombre, tt.contentType, tt.inicio)
			}

			// Decodifica el cuerpo y verifica encabezado, una fila de datos y
			// los valores en las 10 columnas.
			switch tt.formato {
			case exportacion.FormatoCSV:
				contenido := bytes.TrimPrefix(a.Contenido, []byte(exportacion.BOM))
				r := csv.NewReader(bytes.NewReader(contenido))
				registros, err := r.ReadAll()
				if err != nil {
					t.Fatalf("leer CSV: %v", err)
				}
				if len(registros) != 2 {
					t.Fatalf("CSV = %d filas, want 2 (encabezado + 1 dato)", len(registros))
				}
				if len(registros[0]) != len(wantEncabezado) || len(registros[1]) != len(wantFila) {
					t.Fatalf("CSV columnas = %d/%d, want %d/%d", len(registros[0]), len(registros[1]), len(wantEncabezado), len(wantFila))
				}
				for i, c := range wantEncabezado {
					if registros[0][i] != c {
						t.Errorf("CSV encabezado[%d] = %q, want %q", i, registros[0][i], c)
					}
				}
				for i, v := range wantFila {
					if registros[1][i] != v {
						t.Errorf("CSV fila[1][%d] = %q, want %q", i, registros[1][i], v)
					}
				}
			case exportacion.FormatoXLSX:
				f, err := excelize.OpenReader(io.NopCloser(bytes.NewReader(a.Contenido)))
				if err != nil {
					t.Fatalf("abrir XLSX: %v", err)
				}
				defer f.Close()
				filas, err := f.GetRows("Reportes")
				if err != nil {
					t.Fatalf("leer filas XLSX: %v", err)
				}
				if len(filas) != 2 {
					t.Fatalf("XLSX = %d filas, want 2 (encabezado + 1 dato)", len(filas))
				}
				if len(filas[0]) != len(wantEncabezado) || len(filas[1]) != len(wantFila) {
					t.Fatalf("XLSX columnas = %d/%d, want %d/%d", len(filas[0]), len(filas[1]), len(wantEncabezado), len(wantFila))
				}
				for i, c := range wantEncabezado {
					if filas[0][i] != c {
						t.Errorf("XLSX encabezado[%d] = %q, want %q", i, filas[0][i], c)
					}
				}
				// En XLSX la fecha puede tener un formato distinto al de CSV;
				// se verifica todo excepto la columna de fecha (índice 1).
				for i := range wantFila {
					if i == 1 {
						continue
					}
					if filas[1][i] != wantFila[i] {
						t.Errorf("XLSX fila[1][%d] = %q, want %q", i, filas[1][i], wantFila[i])
					}
				}
			}
		})
	}
}

