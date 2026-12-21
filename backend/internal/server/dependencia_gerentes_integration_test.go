package server_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/google/uuid"
)

// equipo es una dependencia recién creada con sus gerentes ya ligados.
type equipo struct {
	t        *testing.T
	admin    *testClient
	dep      uuid.UUID
	gerentes []uuid.UUID
}

func rutaDependenciaDe(id uuid.UUID) string {
	return "/v1/usuarios/" + id.String() + "/dependencia"
}

func nuevoEquipo(t *testing.T, gerentes int) *equipo {
	t.Helper()
	admin := newTestClient(t)
	admin.loginComo("admin")
	dep := decode[httpapi.CrearDependencia201JSONResponse](t,
		admin.expect(http.StatusCreated, http.MethodPost, "/v1/dependencias", map[string]any{"nombre": "Equipo " + uuid.NewString()[:8]}))
	e := &equipo{t: t, admin: admin, dep: dep.Id}
	for range gerentes {
		c := newTestClient(t)
		c.loginComo("rescatista")
		id := c.usuarioActual()
		admin.expect(http.StatusOK, http.MethodPut, rutaDependenciaDe(id), map[string]any{"dependencia_id": dep.Id})
		e.gerentes = append(e.gerentes, id)
	}
	return e
}

func (e *equipo) suspender(id uuid.UUID) {
	e.t.Helper()
	if _, err := testPool(e.t).Exec(e.t.Context(), `UPDATE users SET state = 'Suspendido' WHERE id = $1`, id); err != nil {
		e.t.Fatalf("suspendiendo gerente: %v", err)
	}
}

func (e *equipo) reporteAbierto() uuid.UUID {
	e.t.Helper()
	return decode[httpapi.Reporte](e.t, e.admin.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", map[string]any{
		"incidente_id": incidenteSocavon, "latitude": 32.5149, "longitude": -117.0382, "dependencia_id": e.dep,
	})).Id
}

// ligados cuenta los usuarios que siguen en la dependencia.
func (e *equipo) ligados() int {
	e.t.Helper()
	var n int
	if err := testPool(e.t).QueryRow(e.t.Context(), `SELECT count(*) FROM users WHERE dependencia_id = $1`, e.dep).Scan(&n); err != nil {
		e.t.Fatalf("contando usuarios de la dependencia: %v", err)
	}
	return n
}

// Con dos gerentes se puede bajar a uno, pero no al que queda.
func TestCambiarRolConservaUnGerente(t *testing.T) {
	e := nuevoEquipo(t, 2)
	ciudadano := map[string]any{"rol": "ciudadano"}
	e.admin.expect(http.StatusOK, http.MethodPatch, cambiarRolRuta(e.gerentes[0]), ciudadano)
	e.admin.expect(http.StatusConflict, http.MethodPatch, cambiarRolRuta(e.gerentes[1]), ciudadano)
	if n := e.ligados(); n != 1 {
		t.Fatalf("quedaron %d usuarios ligados, quería 1", n)
	}
}

// Un suspendido no cuenta como gerente, y a él sí se le puede bajar.
func TestCambiarRolNoCuentaSuspendidos(t *testing.T) {
	e := nuevoEquipo(t, 3)
	e.suspender(e.gerentes[1])
	e.suspender(e.gerentes[2])
	ciudadano := map[string]any{"rol": "ciudadano"}
	e.admin.expect(http.StatusConflict, http.MethodPatch, cambiarRolRuta(e.gerentes[0]), ciudadano)
	e.admin.expect(http.StatusOK, http.MethodPatch, cambiarRolRuta(e.gerentes[1]), ciudadano)
}

// Ni DELETE, ni PUT con null, ni pasarlo a otra dependencia dejan reportes
// abiertos sin gerente. Al cerrarse el reporte ya se puede vaciar y desactivar.
func TestQuitarUltimoGerente(t *testing.T) {
	e := nuevoEquipo(t, 2)
	otra := nuevoEquipo(t, 0)
	reporte := e.reporteAbierto()
	e.suspender(e.gerentes[1])

	ruta := rutaDependenciaDe(e.gerentes[0])
	e.admin.expect(http.StatusConflict, http.MethodDelete, ruta, nil)
	e.admin.expect(http.StatusConflict, http.MethodPut, ruta, map[string]any{"dependencia_id": nil})
	e.admin.expect(http.StatusConflict, http.MethodPut, ruta, map[string]any{"dependencia_id": otra.dep})
	if n := e.ligados(); n != 2 {
		t.Fatalf("quedaron %d usuarios ligados, quería 2", n)
	}

	e.admin.expect(http.StatusOK, http.MethodPatch, "/v1/reportes/"+reporte.String()+"/estado", map[string]any{"estado": "Resuelto"})
	e.admin.expect(http.StatusOK, http.MethodDelete, ruta, nil)
	e.admin.expect(http.StatusOK, http.MethodDelete, rutaDependenciaDe(e.gerentes[1]), nil)
	e.admin.expect(http.StatusOK, http.MethodPatch, "/v1/dependencias/"+e.dep.String(), map[string]any{"esta_activa": false})
}

// Omitir dependencia_id no es lo mismo que mandarlo nulo: es un 400.
func TestAsignarDependenciaUsuarioExigeElCampo(t *testing.T) {
	e := nuevoEquipo(t, 1)
	ruta := rutaDependenciaDe(e.gerentes[0])
	e.admin.expect(http.StatusBadRequest, http.MethodPut, ruta, map[string]any{})
	if n := e.ligados(); n != 1 {
		t.Fatalf("un PUT sin dependencia_id dejó %d usuarios ligados, quería 1", n)
	}
	e.admin.expect(http.StatusOK, http.MethodPut, ruta, map[string]any{"dependencia_id": nil})
}

// aLaVez manda las peticiones al mismo tiempo y devuelve sus status.
func (e *equipo) aLaVez(peticiones ...func() *httptest.ResponseRecorder) []int {
	status := make([]int, len(peticiones))
	inicio := make(chan struct{})
	var wg sync.WaitGroup
	for i, p := range peticiones {
		wg.Go(func() {
			<-inicio
			status[i] = p().Code
		})
	}
	close(inicio)
	wg.Wait()
	return status
}

// Dos bajas a la vez no dejan la dependencia sin gerentes, y desactivar una
// dependencia a la vez que se le asigna un usuario no la deja inactiva con él.
func TestGerentesConcurrentes(t *testing.T) {
	for range 8 {
		e := nuevoEquipo(t, 2)
		e.reporteAbierto()
		status := e.aLaVez(
			func() *httptest.ResponseRecorder {
				return e.admin.do(http.MethodDelete, rutaDependenciaDe(e.gerentes[0]), nil)
			},
			func() *httptest.ResponseRecorder {
				return e.admin.do(http.MethodPatch, cambiarRolRuta(e.gerentes[1]), map[string]any{"rol": "ciudadano"})
			},
		)
		if n := e.ligados(); n != 1 {
			t.Fatalf("dos bajas a la vez: status %v, quedaron %d gerentes, quería 1", status, n)
		}

		suelto := nuevoEquipo(t, 1)
		vacia := nuevoEquipo(t, 0)
		status = e.aLaVez(
			func() *httptest.ResponseRecorder {
				return e.admin.do(http.MethodPut, rutaDependenciaDe(suelto.gerentes[0]), map[string]any{"dependencia_id": vacia.dep})
			},
			func() *httptest.ResponseRecorder {
				return e.admin.do(http.MethodPatch, "/v1/dependencias/"+vacia.dep.String(), map[string]any{"esta_activa": false})
			},
		)
		var activa bool
		if err := testPool(t).QueryRow(t.Context(), `SELECT esta_activa FROM dependencias WHERE id = $1`, vacia.dep).Scan(&activa); err != nil {
			t.Fatal(err)
		}
		if n := vacia.ligados(); n > 0 && !activa {
			t.Fatalf("asignar y desactivar a la vez: status %v, quedó inactiva con %d usuarios", status, n)
		}
	}
}
