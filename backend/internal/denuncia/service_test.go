package denuncia

import (
	"context"
	"errors"
	"testing"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type fakeStore struct {
	motivos                   map[int]sqlc.MotivosDenuncium
	nextMotivoID              int
	comentarioReporte         map[int]uuid.UUID // comentarioID -> reporteID al que pertenece
	multimediaReporte         map[int]uuid.UUID // multimediaID -> reporteID al que pertenece
	denunciaComentario        map[string]sqlc.ComentarioDenuncia
	motivosDenunciaComentario map[int]map[int]sqlc.MotivosDenuncium
	denunciaMultimedia        map[string]sqlc.MultimediaDenuncia
	motivosDenunciaMultimedia map[int]map[int]sqlc.MotivosDenuncium
	err                       error
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		motivos:                   map[int]sqlc.MotivosDenuncium{},
		comentarioReporte:         map[int]uuid.UUID{},
		multimediaReporte:         map[int]uuid.UUID{},
		denunciaComentario:        map[string]sqlc.ComentarioDenuncia{},
		motivosDenunciaComentario: map[int]map[int]sqlc.MotivosDenuncium{},
		denunciaMultimedia:        map[string]sqlc.MultimediaDenuncia{},
		motivosDenunciaMultimedia: map[int]map[int]sqlc.MotivosDenuncium{},
	}
}

func (f *fakeStore) ListarMotivos(ctx context.Context, incluirInactivos bool) ([]sqlc.MotivosDenuncium, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := []sqlc.MotivosDenuncium{}
	for _, m := range f.motivos {
		if !incluirInactivos && !m.EstaActivo {
			continue
		}
		out = append(out, m)
	}
	return out, nil
}

func (f *fakeStore) ObtenerMotivo(ctx context.Context, id int) (sqlc.MotivosDenuncium, error) {
	if f.err != nil {
		return sqlc.MotivosDenuncium{}, f.err
	}
	m, ok := f.motivos[id]
	if !ok {
		return sqlc.MotivosDenuncium{}, pgx.ErrNoRows
	}
	return m, nil
}

func (f *fakeStore) CrearMotivoTx(ctx context.Context, actorID uuid.UUID, nombre string, descripcion *string) (sqlc.MotivosDenuncium, error) {
	if f.err != nil {
		return sqlc.MotivosDenuncium{}, f.err
	}
	f.nextMotivoID++
	m := sqlc.MotivosDenuncium{ID: f.nextMotivoID, Nombre: nombre, Descripcion: descripcion, EstaActivo: true}
	f.motivos[m.ID] = m
	return m, nil
}

func (f *fakeStore) ActualizarMotivoTx(ctx context.Context, actorID uuid.UUID, id int, nombre *string, descripcion *string, estaActivo *bool) (sqlc.MotivosDenuncium, error) {
	if f.err != nil {
		return sqlc.MotivosDenuncium{}, f.err
	}
	m, ok := f.motivos[id]
	if !ok {
		return sqlc.MotivosDenuncium{}, pgx.ErrNoRows
	}
	if nombre != nil {
		m.Nombre = *nombre
	}
	if descripcion != nil {
		m.Descripcion = descripcion
	}
	if estaActivo != nil {
		m.EstaActivo = *estaActivo
	}
	f.motivos[id] = m
	return m, nil
}

func (f *fakeStore) BorrarMotivo(ctx context.Context, actorID uuid.UUID, id int) error {
	if f.err != nil {
		return f.err
	}
	if _, ok := f.motivos[id]; !ok {
		return pgx.ErrNoRows
	}
	delete(f.motivos, id)
	return nil
}

func (f *fakeStore) ListarMotivosPorIDs(ctx context.Context, motivoIDs []int) ([]sqlc.MotivosDenuncium, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := []sqlc.MotivosDenuncium{}
	for _, id := range motivoIDs {
		if m, ok := f.motivos[id]; ok {
			out = append(out, m)
		}
	}
	return out, nil
}

func (f *fakeStore) ComentarioPerteneceAReporte(ctx context.Context, comentarioID int, reporteID uuid.UUID) error {
	rep, ok := f.comentarioReporte[comentarioID]
	if !ok || rep != reporteID {
		return pgx.ErrNoRows
	}
	return nil
}

func (f *fakeStore) DenunciaComentarioPorUsuario(ctx context.Context, comentarioID int, userID uuid.UUID) (sqlc.ComentarioDenuncia, error) {
	d, ok := f.denunciaComentario[clave(comentarioID, userID)]
	if !ok {
		return sqlc.ComentarioDenuncia{}, pgx.ErrNoRows
	}
	return d, nil
}

func (f *fakeStore) CrearDenunciaComentario(ctx context.Context, arg CrearDenunciaComentarioParams) (sqlc.ComentarioDenuncia, error) {
	if f.err != nil {
		return sqlc.ComentarioDenuncia{}, f.err
	}
	d := sqlc.ComentarioDenuncia{
		ID:           len(f.denunciaComentario) + 1,
		ComentarioID: arg.ComentarioID,
		ReporteID:    arg.ReporteID,
		UserID:       arg.UserID,
		Detalle:      arg.Detalle,
	}
	f.denunciaComentario[clave(arg.ComentarioID, arg.UserID)] = d
	f.motivosDenunciaComentario[d.ID] = map[int]sqlc.MotivosDenuncium{}
	for _, id := range arg.MotivoIDs {
		if m, ok := f.motivos[id]; ok {
			f.motivosDenunciaComentario[d.ID][id] = m
		}
	}
	return d, nil
}

func (f *fakeStore) AgregarMotivosDenunciaComentario(ctx context.Context, denunciaID int, motivoIDs []int) error {
	if f.err != nil {
		return f.err
	}
	if f.motivosDenunciaComentario[denunciaID] == nil {
		f.motivosDenunciaComentario[denunciaID] = map[int]sqlc.MotivosDenuncium{}
	}
	for _, id := range motivoIDs {
		if m, ok := f.motivos[id]; ok {
			f.motivosDenunciaComentario[denunciaID][id] = m
		}
	}
	return nil
}

func (f *fakeStore) ListarMotivosDenunciaComentario(ctx context.Context, denunciaID int) ([]sqlc.MotivosDenuncium, error) {
	out := []sqlc.MotivosDenuncium{}
	for _, m := range f.motivosDenunciaComentario[denunciaID] {
		out = append(out, m)
	}
	return out, nil
}

func (f *fakeStore) MultimediaPerteneceAReporte(ctx context.Context, multimediaID int, reporteID uuid.UUID) error {
	rep, ok := f.multimediaReporte[multimediaID]
	if !ok || rep != reporteID {
		return pgx.ErrNoRows
	}
	return nil
}

func (f *fakeStore) DenunciaMultimediaPorUsuario(ctx context.Context, multimediaID int, userID uuid.UUID) (sqlc.MultimediaDenuncia, error) {
	d, ok := f.denunciaMultimedia[clave(multimediaID, userID)]
	if !ok {
		return sqlc.MultimediaDenuncia{}, pgx.ErrNoRows
	}
	return d, nil
}

func (f *fakeStore) CrearDenunciaMultimedia(ctx context.Context, arg CrearDenunciaMultimediaParams) (sqlc.MultimediaDenuncia, error) {
	if f.err != nil {
		return sqlc.MultimediaDenuncia{}, f.err
	}
	d := sqlc.MultimediaDenuncia{
		ID:           len(f.denunciaMultimedia) + 1,
		MultimediaID: arg.MultimediaID,
		ReporteID:    arg.ReporteID,
		UserID:       arg.UserID,
		Detalle:      arg.Detalle,
	}
	f.denunciaMultimedia[clave(arg.MultimediaID, arg.UserID)] = d
	f.motivosDenunciaMultimedia[d.ID] = map[int]sqlc.MotivosDenuncium{}
	for _, id := range arg.MotivoIDs {
		if m, ok := f.motivos[id]; ok {
			f.motivosDenunciaMultimedia[d.ID][id] = m
		}
	}
	return d, nil
}

func (f *fakeStore) AgregarMotivosDenunciaMultimedia(ctx context.Context, denunciaID int, motivoIDs []int) error {
	if f.err != nil {
		return f.err
	}
	if f.motivosDenunciaMultimedia[denunciaID] == nil {
		f.motivosDenunciaMultimedia[denunciaID] = map[int]sqlc.MotivosDenuncium{}
	}
	for _, id := range motivoIDs {
		if m, ok := f.motivos[id]; ok {
			f.motivosDenunciaMultimedia[denunciaID][id] = m
		}
	}
	return nil
}

func (f *fakeStore) ListarMotivosDenunciaMultimedia(ctx context.Context, denunciaID int) ([]sqlc.MotivosDenuncium, error) {
	out := []sqlc.MotivosDenuncium{}
	for _, m := range f.motivosDenunciaMultimedia[denunciaID] {
		out = append(out, m)
	}
	return out, nil
}

func clave(contenidoID int, userID uuid.UUID) string {
	return string(rune('a'+contenidoID)) + ":" + userID.String()
}

func uniqueViolation() error {
	return &pgconn.PgError{Code: "23505", ConstraintName: "motivos_denuncia_nombre_key"}
}

func TestCrearMotivoOK(t *testing.T) {
	f := newFakeStore()
	svc := NewService(f)
	actor := uuid.New()

	m, err := svc.CrearMotivo(context.Background(), actor, NuevoMotivo{Nombre: "Spam"})
	if err != nil {
		t.Fatalf("CrearMotivo error = %v", err)
	}
	if m.Nombre != "Spam" || !m.EstaActivo {
		t.Fatalf("motivo inesperado: %+v", m)
	}
}

func TestCrearMotivoNombreInvalido(t *testing.T) {
	f := newFakeStore()
	svc := NewService(f)
	actor := uuid.New()

	if _, err := svc.CrearMotivo(context.Background(), actor, NuevoMotivo{Nombre: ""}); !errors.Is(err, ErrMotivoInvalido) {
		t.Fatalf("esperaba ErrMotivoInvalido, got %v", err)
	}
}

func TestCrearMotivoDuplicado(t *testing.T) {
	f := newFakeStore()
	f.err = uniqueViolation()
	svc := NewService(f)
	actor := uuid.New()

	if _, err := svc.CrearMotivo(context.Background(), actor, NuevoMotivo{Nombre: "Spam"}); !errors.Is(err, ErrNombreMotivoTaken) {
		t.Fatalf("esperaba ErrNombreMotivoTaken, got %v", err)
	}
}

func TestListarMotivos(t *testing.T) {
	f := newFakeStore()
	f.motivos[1] = sqlc.MotivosDenuncium{ID: 1, Nombre: "Spam", EstaActivo: true}
	f.motivos[2] = sqlc.MotivosDenuncium{ID: 2, Nombre: "Ofensivo", EstaActivo: false}
	svc := NewService(f)

	activos, err := svc.ListarMotivos(context.Background(), false)
	if err != nil {
		t.Fatalf("ListarMotivos error = %v", err)
	}
	if len(activos) != 1 || activos[0].Nombre != "Spam" {
		t.Fatalf("esperaba solo activos, got %v", activos)
	}

	todos, err := svc.ListarMotivos(context.Background(), true)
	if err != nil {
		t.Fatalf("ListarMotivos(inactivos) error = %v", err)
	}
	if len(todos) != 2 {
		t.Fatalf("esperaba 2 motivos, got %d", len(todos))
	}
}

func TestCrearDenunciaComentarioOK(t *testing.T) {
	f := newFakeStore()
	reporteID := uuid.New()
	userID := uuid.New()
	f.comentarioReporte[10] = reporteID
	f.motivos[1] = sqlc.MotivosDenuncium{ID: 1, Nombre: "Spam", EstaActivo: true}
	f.motivos[2] = sqlc.MotivosDenuncium{ID: 2, Nombre: "Ofensivo", EstaActivo: true}

	svc := NewService(f)
	detalle := "texto de prueba"
	d, err := svc.CrearDenunciaComentario(context.Background(), reporteID, 10, userID, []int{1, 2}, &detalle)
	if err != nil {
		t.Fatalf("CrearDenunciaComentario error = %v", err)
	}
	if d.ContenidoID != 10 || d.UserID != userID || len(d.Motivos) != 2 {
		t.Fatalf("denuncia inesperada: %+v", d)
	}
}

func TestCrearDenunciaComentarioMotivoNuevoNoEsDuplicado(t *testing.T) {
	f := newFakeStore()
	reporteID := uuid.New()
	userID := uuid.New()
	f.comentarioReporte[10] = reporteID
	f.motivos[1] = sqlc.MotivosDenuncium{ID: 1, Nombre: "Spam", EstaActivo: true}
	f.motivos[2] = sqlc.MotivosDenuncium{ID: 2, Nombre: "Ofensivo", EstaActivo: true}

	svc := NewService(f)

	d1, err := svc.CrearDenunciaComentario(context.Background(), reporteID, 10, userID, []int{1}, nil)
	if err != nil {
		t.Fatalf("primera denuncia error = %v", err)
	}
	if len(d1.Motivos) != 1 {
		t.Fatalf("esperaba 1 motivo, got %d", len(d1.Motivos))
	}

	d2, err := svc.CrearDenunciaComentario(context.Background(), reporteID, 10, userID, []int{2}, nil)
	if err != nil {
		t.Fatalf("segunda denuncia con motivo nuevo error = %v", err)
	}
	if len(d2.Motivos) != 2 {
		t.Fatalf("esperaba 2 motivos (el nuevo agregado), got %d", len(d2.Motivos))
	}
	// Verifica que los motivos devueltos sean exactamente {ID:1, Nombre:"Spam"} y
	// {ID:2, Nombre:"Ofensivo"}, sin depender del orden del slice.
	got := make(map[int]string, len(d2.Motivos))
	for _, m := range d2.Motivos {
		got[int(m.ID)] = m.Nombre
	}
	esp := [2]struct{ id int; nom string }{{1, "Spam"}, {2, "Ofensivo"}}
	for _, e := range esp {
		if got[e.id] != e.nom {
			t.Fatalf("motivo id=%d: nombre=%q, want %q; motivos=%+v", e.id, got[e.id], e.nom, d2.Motivos)
		}
	}
	if d2.ID != d1.ID {
		t.Fatalf("esperaba la misma denuncia ID=%d, got %d", d1.ID, d2.ID)
	}
}

func TestCrearDenunciaComentarioMismoMotivoEsDuplicado(t *testing.T) {
	f := newFakeStore()
	reporteID := uuid.New()
	userID := uuid.New()
	f.comentarioReporte[10] = reporteID
	f.motivos[1] = sqlc.MotivosDenuncium{ID: 1, Nombre: "Spam", EstaActivo: true}

	svc := NewService(f)

	if _, err := svc.CrearDenunciaComentario(context.Background(), reporteID, 10, userID, []int{1}, nil); err != nil {
		t.Fatalf("primera denuncia error = %v", err)
	}
	if _, err := svc.CrearDenunciaComentario(context.Background(), reporteID, 10, userID, []int{1}, nil); !errors.Is(err, ErrDenunciaDuplicada) {
		t.Fatalf("esperaba ErrDenunciaDuplicada, got %v", err)
	}
}

func TestCrearDenunciaComentarioComentarioNoPertenece(t *testing.T) {
	f := newFakeStore()
	reporteID := uuid.New()
	userID := uuid.New()
	f.comentarioReporte[10] = reporteID
	f.motivos[1] = sqlc.MotivosDenuncium{ID: 1, Nombre: "Spam", EstaActivo: true}
	svc := NewService(f)

	if _, err := svc.CrearDenunciaComentario(context.Background(), reporteID, 999, userID, []int{1}, nil); !errors.Is(err, ErrComentarioNotFound) {
		t.Fatalf("esperaba ErrComentarioNotFound, got %v", err)
	}
}

func TestCrearDenunciaComentarioMotivoInvalido(t *testing.T) {
	f := newFakeStore()
	reporteID := uuid.New()
	userID := uuid.New()
	f.comentarioReporte[10] = reporteID
	svc := NewService(f)

	if _, err := svc.CrearDenunciaComentario(context.Background(), reporteID, 10, userID, []int{1}, nil); !errors.Is(err, ErrMotivoInvalido) {
		t.Fatalf("esperaba ErrMotivoInvalido, got %v", err)
	}
}

func TestCrearDenunciaComentarioSinMotivos(t *testing.T) {
	f := newFakeStore()
	reporteID := uuid.New()
	userID := uuid.New()
	f.comentarioReporte[10] = reporteID
	svc := NewService(f)

	if _, err := svc.CrearDenunciaComentario(context.Background(), reporteID, 10, userID, []int{}, nil); !errors.Is(err, ErrMotivosVacios) {
		t.Fatalf("esperaba ErrMotivosVacios, got %v", err)
	}
}

func TestCrearDenunciaComentarioDetalleMuyLargo(t *testing.T) {
	f := newFakeStore()
	reporteID := uuid.New()
	userID := uuid.New()
	f.comentarioReporte[10] = reporteID
	f.motivos[1] = sqlc.MotivosDenuncium{ID: 1, Nombre: "Spam", EstaActivo: true}
	svc := NewService(f)

	detalle := string(make([]byte, 501))
	if _, err := svc.CrearDenunciaComentario(context.Background(), reporteID, 10, userID, []int{1}, &detalle); !errors.Is(err, ErrDetalleMuyLargo) {
		t.Fatalf("esperaba ErrDetalleMuyLargo, got %v", err)
	}
}

func TestCrearDenunciaMultimediaOK(t *testing.T) {
	f := newFakeStore()
	reporteID := uuid.New()
	userID := uuid.New()
	f.multimediaReporte[20] = reporteID
	f.motivos[1] = sqlc.MotivosDenuncium{ID: 1, Nombre: "Spam", EstaActivo: true}

	svc := NewService(f)
	d, err := svc.CrearDenunciaMultimedia(context.Background(), reporteID, 20, userID, []int{1}, nil)
	if err != nil {
		t.Fatalf("CrearDenunciaMultimedia error = %v", err)
	}
	if d.ContenidoID != 20 || d.UserID != userID || len(d.Motivos) != 1 {
		t.Fatalf("denuncia multimedia inesperada: %+v", d)
	}
}

func TestObtenerMotivoNoEncontrado(t *testing.T) {
	f := newFakeStore()
	svc := NewService(f)
	if _, err := svc.ObtenerMotivo(context.Background(), 1); !errors.Is(err, ErrMotivoNotFound) {
		t.Fatalf("esperaba ErrMotivoNotFound, got %v", err)
	}
}
