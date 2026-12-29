package server_test

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/google/uuid"
)

const rutaMotivos = "/v1/motivos-denuncia"

func rutaMotivo(id int) string { return rutaMotivos + "/" + strconv.Itoa(id) }

// denunciaCreada es la respuesta de denunciar, igual para los dos contenidos.
type denunciaCreada struct {
	Id      int                          `json:"id"`
	Detalle *string                      `json:"detalle"`
	Motivos []httpapi.MotivoDenunciaItem `json:"motivos"`
}

func (d denunciaCreada) motivos() []int {
	ids := []int{}
	for _, m := range d.Motivos {
		if m.Nombre != "" {
			ids = append(ids, m.Id)
		}
	}
	slices.Sort(ids)
	return ids
}

// contenidoDenunciable agrega al reporte un comentario y una foto, y devuelve
// las rutas para denunciarlos.
func (c *testClient) contenidoDenunciable(reporte string) map[string]string {
	c.t.Helper()
	com := decode[httpapi.Comentario](c.t, c.expect(http.StatusCreated, http.MethodPost, reporte+"/comentarios", map[string]any{"comentario": "algo ofensivo"}))
	rec := c.subir(strings.TrimPrefix(reporte, "/v1/reportes/"), "file", jpegRuidoso(c.t, 64, 64))
	if rec.Code != http.StatusCreated {
		c.t.Fatalf("subiendo la foto: status = %d; body: %s", rec.Code, rec.Body)
	}
	foto := decode[httpapi.Multimedia](c.t, rec)
	return map[string]string{
		"comentario": reporte + "/comentarios/" + strconv.Itoa(com.Id) + "/denuncias",
		"multimedia": reporte + "/multimedia/" + strconv.Itoa(foto.Id) + "/denuncias",
	}
}

// nuevosMotivos crea motivos con nombre único y devuelve sus ids en orden.
func (c *testClient) nuevosMotivos(n int) []int {
	c.t.Helper()
	ids := make([]int, n)
	for i := range ids {
		ids[i] = decode[httpapi.MotivoDenuncia](c.t, c.expect(http.StatusCreated, http.MethodPost, rutaMotivos,
			map[string]any{"nombre": "Motivo " + uuid.NewString()})).Id
	}
	return ids
}

// mientras ejecuta sql sin confirmarlo, lanza las peticiones, espera a que
// todas estén detenidas por un bloqueo, confirma y devuelve los status. Así el
// cruce se da siempre, sin depender de la suerte.
func mientras(t *testing.T, sql string, args []any, peticiones ...func() *httptest.ResponseRecorder) []int {
	t.Helper()
	tx, err := testPool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if _, err := tx.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}

	status := make([]int, len(peticiones))
	var wg sync.WaitGroup
	for i, p := range peticiones {
		wg.Go(func() { status[i] = p().Code })
	}
	for limite, n := time.Now().Add(10*time.Second), 0; n < len(peticiones); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(limite) {
			t.Fatalf("solo %d de %d peticiones llegaron a esperar un bloqueo", n, len(peticiones))
		}
		if err := tx.QueryRow(t.Context(), `SELECT count(DISTINCT pid) FROM pg_locks WHERE NOT granted`).Scan(&n); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	return status
}

func TestDenunciarContenido(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	m := admin.nuevosMotivos(4)
	inactivo := admin.nuevosMotivos(1)[0]
	admin.expect(http.StatusOK, http.MethodPatch, rutaMotivo(inactivo), map[string]any{"esta_activo": false})
	otroReporte := "/v1/reportes/" + admin.crearReporte().Id.String()

	for tipo, ruta := range admin.contenidoDenunciable("/v1/reportes/" + admin.crearReporte().Id.String()) {
		t.Run(tipo, func(t *testing.T) {
			c := newTestClient(t)
			c.login()
			denunciar := func(cuerpo map[string]any) denunciaCreada {
				t.Helper()
				return decode[denunciaCreada](t, c.expect(http.StatusCreated, http.MethodPost, ruta, cuerpo))
			}
			// Un detalle "" es que la denuncia no tiene ninguno (NULL).
			comprobar := func(d denunciaCreada, motivos []int, detalle string) {
				t.Helper()
				if !slices.Equal(d.motivos(), motivos) {
					t.Errorf("motivos = %+v, quería %v con su nombre", d.Motivos, motivos)
				}
				var quiero *string
				if detalle != "" {
					quiero = &detalle
				}
				if !reflect.DeepEqual(d.Detalle, quiero) {
					t.Errorf("detalle = %v, quería %q", d.Detalle, detalle)
				}
				var guardado *string
				if err := testPool(t).QueryRow(t.Context(), `SELECT detalle FROM `+tipo+`_denuncias WHERE id = $1`, d.Id).Scan(&guardado); err != nil || !reflect.DeepEqual(guardado, quiero) {
					t.Errorf("detalle guardado = %v (%v), quería %q", guardado, err, detalle)
				}
				var ids []int
				if err := testPool(t).QueryRow(t.Context(), `SELECT array_agg(motivo_id ORDER BY motivo_id) FROM `+tipo+`_denuncia_motivos WHERE denuncia_id = $1`, d.Id).Scan(&ids); err != nil || !slices.Equal(ids, motivos) {
					t.Errorf("motivos guardados = %v (%v), quería %v", ids, err, motivos)
				}
			}

			d := denunciar(map[string]any{"motivo_ids": m[:1], "detalle": "primero"})
			comprobar(d, m[:1], "primero")

			// Un motivo nuevo se suma a la misma denuncia; sin detalle, se conserva.
			ampliada := denunciar(map[string]any{"motivo_ids": m[:2]})
			comprobar(ampliada, m[:2], "primero")
			if ampliada.Id != d.Id {
				t.Errorf("id = %d, quería la misma denuncia %d", ampliada.Id, d.Id)
			}
			segunda := denunciar(map[string]any{"motivo_ids": m[2:3], "detalle": "segundo"})
			comprobar(segunda, m[:3], "segundo")

			// Sin motivos nuevos es un 409 y no cambia nada.
			c.expect(http.StatusConflict, http.MethodPost, ruta, map[string]any{"motivo_ids": m[:1], "detalle": "tercero"})
			comprobar(segunda, m[:3], "segundo")

			// Un detalle vacío borra el anterior, y al denunciar cuenta como ninguno.
			comprobar(denunciar(map[string]any{"motivo_ids": m[3:], "detalle": " "}), m, "")
			c.login()
			comprobar(denunciar(map[string]any{"motivo_ids": m[:1], "detalle": ""}), m[:1], "")

			id := strconv.Itoa(d.Id)
			if n := contarHistorial(t, tipo+".denunciar", tipo+"_denuncia", id); n != 1 {
				t.Errorf("eventos %s.denunciar = %d, quería 1", tipo, n)
			}
			if n := contarHistorial(t, tipo+".ampliar_denuncia", tipo+"_denuncia", id); n != 3 {
				t.Errorf("eventos %s.ampliar_denuncia = %d, quería 3", tipo, n)
			}

			partes := strings.Split(ruta, "/")
			for _, e := range []struct {
				nombre, ruta string
				motivos      []int
				status       int
			}{
				{"motivo inactivo", ruta, []int{inactivo}, http.StatusBadRequest},
				{"motivo inexistente", ruta, []int{999999}, http.StatusBadRequest},
				{"motivo fuera del rango de integer", ruta, []int{math.MaxInt32 + 1}, http.StatusBadRequest},
				{"sin motivos", ruta, []int{}, http.StatusBadRequest},
				{"contenido de otro reporte", otroReporte + "/" + strings.Join(partes[4:], "/"), m, http.StatusNotFound},
				{"reporte inexistente", "/v1/reportes/" + uuid.NewString() + "/" + strings.Join(partes[4:], "/"), m, http.StatusNotFound},
			} {
				if r := c.do(http.MethodPost, e.ruta, map[string]any{"motivo_ids": e.motivos}); r.Code != e.status {
					t.Errorf("%s: status = %d, quería %d; body: %s", e.nombre, r.Code, e.status, r.Body)
				}
			}
			newTestClient(t).expect(http.StatusUnauthorized, http.MethodPost, ruta, map[string]any{"motivo_ids": m})

			// Si lo suspenden con la petición en curso no pasa; las siguientes ya
			// ni entran.
			status := mientras(t, `UPDATE users SET state = 'Suspendido' WHERE id = $1`, []any{c.usuarioActual()},
				func() *httptest.ResponseRecorder {
					return c.do(http.MethodPost, ruta, map[string]any{"motivo_ids": m})
				})
			if !slices.Equal(status, []int{http.StatusForbidden}) {
				t.Errorf("suspendido con la petición en curso: status = %v, quería 403", status)
			}
			c.expect(http.StatusUnauthorized, http.MethodPost, ruta, map[string]any{"motivo_ids": m})
		})
	}
}

// Dos peticiones que se cruzan no pierden datos ni acaban en 500.
func TestDenunciarContenidoALaVez(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")

	for _, tipo := range []string{"comentario", "multimedia"} {
		preparar := func(t *testing.T) (c *testClient, reporte, ruta string) {
			c = newTestClient(t)
			c.login()
			a := *admin
			a.t = t
			reporte = a.crearReporte().Id.String()
			return c, reporte, a.contenidoDenunciable("/v1/reportes/" + reporte)[tipo]
		}
		denunciar := func(c *testClient, ruta string, motivos ...int) func() *httptest.ResponseRecorder {
			return func() *httptest.ResponseRecorder {
				return c.do(http.MethodPost, ruta, map[string]any{"motivo_ids": motivos})
			}
		}
		revisar := func(t *testing.T, status []int, quiero ...int) {
			t.Helper()
			if !slices.Equal(status, quiero) {
				t.Fatalf("status = %v, quería %v", status, quiero)
			}
		}

		t.Run(tipo+"/dos primeras denuncias con motivos distintos", func(t *testing.T) {
			c, reporte, ruta := preparar(t)
			m := admin.nuevosMotivos(2)
			revisar(t, mientras(t, `SELECT 1 FROM reporte WHERE id = $1 FOR UPDATE`, []any{reporte},
				denunciar(c, ruta, m[0]), denunciar(c, ruta, m[1])), http.StatusCreated, http.StatusCreated)
			var n int
			if err := testPool(t).QueryRow(t.Context(), `SELECT count(*) FROM `+tipo+`_denuncia_motivos WHERE motivo_id = ANY($1)`, m).Scan(&n); err != nil || n != 2 {
				t.Errorf("motivos guardados = %d (%v), quería 2", n, err)
			}
		})
		t.Run(tipo+"/desactivan el motivo", func(t *testing.T) {
			c, _, ruta := preparar(t)
			m := admin.nuevosMotivos(1)[0]
			revisar(t, mientras(t, `UPDATE motivos_denuncia SET esta_activo = false WHERE id = $1`, []any{m}, denunciar(c, ruta, m)), http.StatusBadRequest)
		})
		t.Run(tipo+"/borran el motivo", func(t *testing.T) {
			c, _, ruta := preparar(t)
			m := admin.nuevosMotivos(1)[0]
			revisar(t, mientras(t, `DELETE FROM motivos_denuncia WHERE id = $1`, []any{m}, denunciar(c, ruta, m)), http.StatusBadRequest)
		})
		t.Run(tipo+"/borran el reporte", func(t *testing.T) {
			c, reporte, ruta := preparar(t)
			revisar(t, mientras(t, `DELETE FROM reporte WHERE id = $1`, []any{reporte}, denunciar(c, ruta, 1)), http.StatusNotFound)
		})
		t.Run(tipo+"/borra su cuenta", func(t *testing.T) {
			c, _, ruta := preparar(t)
			c.expect(http.StatusCreated, http.MethodPost, ruta, map[string]any{"motivo_ids": []int{1}})
			// La denuncia está retenida: una petición espera la denuncia y la
			// otra al usuario. Con cualquier orden de llegada, ninguna es un 500.
			status := mientras(t, `SELECT 1 FROM `+tipo+`_denuncias WHERE user_id = $1 FOR UPDATE`, []any{c.usuarioActual()},
				denunciar(c, ruta, 2),
				func() *httptest.ResponseRecorder { return c.do(http.MethodDelete, "/v1/auth/me", nil) })
			if status[1] != http.StatusNoContent || (status[0] != http.StatusCreated && status[0] != http.StatusUnauthorized) {
				t.Fatalf("status = %v, quería [201 o 401, 204]", status)
			}
		})
		t.Run(tipo+"/dos que se denunciaron entre sí borran su cuenta", func(t *testing.T) {
			var cuentas [2]*testClient
			var rutas [2]string
			for i := range cuentas {
				c := newTestClient(t)
				c.login()
				cuentas[i], rutas[i] = c, c.contenidoDenunciable("/v1/reportes/" + c.crearReporte().Id.String())[tipo]
			}
			borrar := func(c *testClient) func() *httptest.ResponseRecorder {
				return func() *httptest.ResponseRecorder { return c.do(http.MethodDelete, "/v1/auth/me", nil) }
			}
			for i, c := range cuentas {
				c.expect(http.StatusCreated, http.MethodPost, rutas[1-i], map[string]any{"motivo_ids": []int{1}})
			}
			// location se borra después del contenido y antes del usuario: sin
			// orden entre los dos borrados, ahí cada uno ya retiene la denuncia
			// que el otro necesita.
			revisar(t, mientras(t, `SELECT 1 FROM location WHERE user_id IN ($1, $2) FOR UPDATE`,
				[]any{cuentas[0].usuarioActual(), cuentas[1].usuarioActual()},
				borrar(cuentas[0]), borrar(cuentas[1])), http.StatusNoContent, http.StatusNoContent)
		})
	}
}

func TestMotivosDenuncia(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	ciudadano := newTestClient(t)
	ciudadano.login()

	t.Run("nombre único sin distinguir mayúsculas", func(t *testing.T) {
		admin.expect(http.StatusConflict, http.MethodPost, rutaMotivos, map[string]any{"nombre": "  sPAM "})
		id := admin.nuevosMotivos(1)[0]
		admin.expect(http.StatusConflict, http.MethodPatch, rutaMotivo(id), map[string]any{"nombre": "SPAM"})
	})

	t.Run("borrar", func(t *testing.T) {
		id := admin.nuevosMotivos(1)[0]
		ciudadano.expect(http.StatusForbidden, http.MethodDelete, rutaMotivo(id), nil)
		admin.expect(http.StatusNoContent, http.MethodDelete, rutaMotivo(id), nil)
		if n := contarHistorial(t, "motivo_denuncia.borrar", "motivo_denuncia", strconv.Itoa(id)); n != 1 {
			t.Errorf("eventos motivo_denuncia.borrar = %d, quería 1", n)
		}
		admin.expect(http.StatusNotFound, http.MethodDelete, rutaMotivo(id), nil)
		admin.expect(http.StatusNotFound, http.MethodPatch, rutaMotivo(id), map[string]any{"nombre": "Otro nombre"})
		admin.expect(http.StatusNotFound, http.MethodGet, rutaMotivo(id), nil)
	})

	t.Run("borrar uno en uso", func(t *testing.T) {
		for _, ruta := range admin.contenidoDenunciable("/v1/reportes/" + admin.crearReporte().Id.String()) {
			id := admin.nuevosMotivos(1)[0]
			ciudadano.expect(http.StatusCreated, http.MethodPost, ruta, map[string]any{"motivo_ids": []int{id}})
			admin.expect(http.StatusBadRequest, http.MethodDelete, rutaMotivo(id), nil)
		}
	})

	t.Run("solo un admin los gestiona", func(t *testing.T) {
		id := admin.nuevosMotivos(1)[0]
		for _, rol := range []string{"ciudadano", "moderador", "analista", "proteccion_civil", "rescatista"} {
			c := newTestClient(t)
			c.loginComo(rol)
			c.expect(http.StatusForbidden, http.MethodPost, rutaMotivos, map[string]any{"nombre": "Motivo " + uuid.NewString()})
			c.expect(http.StatusForbidden, http.MethodPatch, rutaMotivo(id), map[string]any{"esta_activo": false})
			c.expect(http.StatusForbidden, http.MethodDelete, rutaMotivo(id), nil)
			c.expect(http.StatusOK, http.MethodGet, rutaMotivos, nil)
			c.expect(http.StatusOK, http.MethodGet, rutaMotivo(id), nil)
		}
	})

	// El rol se vuelve a leer al escribir: si lo degradan o lo suspenden con la
	// petición en curso, no pasa.
	t.Run("pierde el permiso con la petición en curso", func(t *testing.T) {
		for _, cambio := range []string{
			`UPDATE users SET rol_id = (SELECT id FROM roles WHERE nombre = 'ciudadano') WHERE id = $1`,
			`UPDATE users SET state = 'Suspendido' WHERE id = $1`,
		} {
			c := newTestClient(t)
			c.loginComo("admin")
			id := admin.nuevosMotivos(1)[0]
			status := mientras(t, cambio, []any{c.usuarioActual()},
				func() *httptest.ResponseRecorder {
					return c.do(http.MethodPost, rutaMotivos, map[string]any{"nombre": "Motivo " + uuid.NewString()})
				},
				func() *httptest.ResponseRecorder {
					return c.do(http.MethodPatch, rutaMotivo(id), map[string]any{"esta_activo": false})
				},
				func() *httptest.ResponseRecorder { return c.do(http.MethodDelete, rutaMotivo(id), nil) })
			if !slices.Equal(status, []int{403, 403, 403}) {
				t.Errorf("status = %v, quería 403 en todas", status)
			}
		}
	})
}
