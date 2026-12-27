package denuncia

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// fakeStore guarda los motivos en memoria. De las denuncias solo recuerda lo
// que recibió: las reglas que dependen de la base (motivos activos, denuncia ya
// existente, historial) las prueban los tests de integración.
type fakeStore struct {
	motivos      map[int]sqlc.MotivosDenuncium
	nextMotivoID int
	recibida     *CrearDenunciaParams
	err          error
}

func newFakeStore() *fakeStore {
	return &fakeStore{motivos: map[int]sqlc.MotivosDenuncium{}}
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

func (f *fakeStore) crearDenuncia(arg CrearDenunciaParams) (DenunciaConMotivos, error) {
	f.recibida = &arg
	if f.err != nil {
		return DenunciaConMotivos{}, f.err
	}
	return DenunciaConMotivos{ID: 1, ContenidoID: arg.ContenidoID, UserID: arg.UserID, Detalle: arg.Detalle}, nil
}

func (f *fakeStore) CrearDenunciaComentario(_ context.Context, arg CrearDenunciaParams) (DenunciaConMotivos, error) {
	return f.crearDenuncia(arg)
}

func (f *fakeStore) CrearDenunciaMultimedia(_ context.Context, arg CrearDenunciaParams) (DenunciaConMotivos, error) {
	return f.crearDenuncia(arg)
}

func uniqueViolation() error {
	return &pgconn.PgError{Code: "23505", ConstraintName: "motivos_denuncia_nombre_lower_key"}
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

// TestCrearDenuncia comprueba lo que el servicio valida y normaliza antes de
// llegar al store, igual para comentarios y multimedia.
func TestCrearDenuncia(t *testing.T) {
	texto := func(s string) *string { return &s }
	casos := []struct {
		nombre      string
		motivos     []int
		detalle     *string
		wantMotivos []int
		wantDetalle *string
		wantErr     error
	}{
		{"motivos repetidos", []int{2, 1, 2}, nil, []int{1, 2}, nil, nil},
		{"detalle con espacios", []int{1}, texto("  insulta  "), []int{1}, texto("insulta"), nil},
		{"detalle en blanco", []int{1}, texto("   "), []int{1}, texto(""), nil},
		{"detalle en el límite, con acentos", []int{1}, texto(strings.Repeat("á", 500)), []int{1}, texto(strings.Repeat("á", 500)), nil},
		{"detalle muy largo", []int{1}, texto(strings.Repeat("a", 501)), nil, nil, ErrDetalleMuyLargo},
		{"sin motivos", nil, nil, nil, nil, ErrMotivosVacios},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			f := newFakeStore()
			svc := NewService(f)
			for tipo, crear := range map[string]func(context.Context, CrearDenunciaParams) (DenunciaConMotivos, error){
				"comentario": svc.CrearDenunciaComentario,
				"multimedia": svc.CrearDenunciaMultimedia,
			} {
				f.recibida = nil
				arg := CrearDenunciaParams{ContenidoID: 10, ReporteID: uuid.New(), UserID: uuid.New(), Detalle: c.detalle, MotivoIDs: c.motivos}
				_, err := crear(context.Background(), arg)
				if !errors.Is(err, c.wantErr) {
					t.Fatalf("%s: err = %v, quería %v", tipo, err, c.wantErr)
				}
				if c.wantErr != nil {
					if f.recibida != nil {
						t.Errorf("%s: una denuncia inválida llegó al store", tipo)
					}
					continue
				}
				arg.MotivoIDs, arg.Detalle = c.wantMotivos, c.wantDetalle
				if !reflect.DeepEqual(*f.recibida, arg) {
					t.Errorf("%s: el store recibió %+v, quería %+v", tipo, *f.recibida, arg)
				}
			}
		})
	}
}

func TestBorrarMotivoNoEncontrado(t *testing.T) {
	if err := NewService(newFakeStore()).BorrarMotivo(context.Background(), uuid.New(), 1); !errors.Is(err, ErrMotivoNotFound) {
		t.Fatalf("esperaba ErrMotivoNotFound, got %v", err)
	}
}

func TestObtenerMotivoNoEncontrado(t *testing.T) {
	f := newFakeStore()
	svc := NewService(f)
	if _, err := svc.ObtenerMotivo(context.Background(), 1); !errors.Is(err, ErrMotivoNotFound) {
		t.Fatalf("esperaba ErrMotivoNotFound, got %v", err)
	}
}
