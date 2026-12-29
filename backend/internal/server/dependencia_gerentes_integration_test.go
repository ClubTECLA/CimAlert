package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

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

// Con dos gerentes se puede bajar a uno, pero al que queda solo cuando ya no
// hay reportes abiertos. El reporte cerrado conserva su dependencia.
func TestCambiarRolConservaUnGerente(t *testing.T) {
	e := nuevoEquipo(t, 2)
	reporte := e.reporteAbierto()
	ciudadano := map[string]any{"rol": "ciudadano"}
	e.admin.expect(http.StatusOK, http.MethodPatch, cambiarRolRuta(e.gerentes[0]), ciudadano)
	e.admin.expect(http.StatusConflict, http.MethodPatch, cambiarRolRuta(e.gerentes[1]), ciudadano)
	if n := e.ligados(); n != 1 {
		t.Fatalf("quedaron %d usuarios ligados, quería 1", n)
	}

	ruta := "/v1/reportes/" + reporte.String()
	e.admin.expect(http.StatusOK, http.MethodPatch, ruta+"/estado", map[string]any{"estado": "Resuelto"})
	e.admin.expect(http.StatusOK, http.MethodPatch, cambiarRolRuta(e.gerentes[1]), ciudadano)
	r := decode[httpapi.Reporte](t, e.admin.expect(http.StatusOK, http.MethodGet, ruta, nil))
	if r.DependenciaId == nil || *r.DependenciaId != e.dep {
		t.Fatalf("el reporte cerrado quedó con dependencia %v, quería %s", r.DependenciaId, e.dep)
	}
}

// Un suspendido no cuenta como gerente, y a él sí se le puede bajar.
func TestCambiarRolNoCuentaSuspendidos(t *testing.T) {
	e := nuevoEquipo(t, 3)
	e.reporteAbierto()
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

// Se puede asignar un reporte a una dependencia sin nadie ligado, y mientras
// siga así lo atiende cualquier gestor. Cuando alguien se liga (y no está
// suspendido), vuelve a ser solo de esa dependencia y de los administradores.
func TestDependenciaSinGerentes(t *testing.T) {
	e := nuevoEquipo(t, 0)
	otro := nuevoEquipo(t, 0)
	gestor := newTestClient(t)
	gestor.loginComo("rescatista")
	ciudadano := newTestClient(t)
	ciudadano.login()
	e.reporteAbierto() // también se puede crear ya asignado

	id := ciudadano.crearReporte().Id
	ruta := "/v1/reportes/" + id.String()
	asignar := func(de, a any) map[string]any {
		return map[string]any{"dependencia_id": a, "dependencia_id_esperada": de}
	}
	ciudadano.expect(http.StatusForbidden, http.MethodPatch, ruta+"/dependencia", asignar(nil, e.dep))
	e.admin.expect(http.StatusOK, http.MethodPatch, ruta+"/dependencia", asignar(nil, e.dep))

	// El ciudadano lo ve asignado en su lista y en el detalle.
	if r := decode[httpapi.Reporte](t, ciudadano.expect(http.StatusOK, http.MethodGet, ruta, nil)); r.DependenciaId == nil || *r.DependenciaId != e.dep {
		t.Fatalf("detalle del ciudadano: dependencia = %v, quería %s", r.DependenciaId, e.dep)
	}
	mios := decode[[]httpapi.ReporteResumen](t, ciudadano.expect(http.StatusOK, http.MethodGet, "/v1/reportes/me", nil))
	if len(mios) != 1 || mios[0].DependenciaId == nil || *mios[0].DependenciaId != e.dep {
		t.Fatalf("mis reportes = %+v, quería uno asignado a %s", mios, e.dep)
	}

	// Un gestor sin dependencia lo puede archivar, reabrir y pasar a otra.
	gestor.expect(http.StatusOK, http.MethodPut, ruta+"/historico", nil)
	gestor.expect(http.StatusOK, http.MethodDelete, ruta+"/historico", nil)
	gestor.expect(http.StatusOK, http.MethodPatch, ruta+"/dependencia", asignar(e.dep, otro.dep))
	gestor.expect(http.StatusOK, http.MethodPatch, ruta+"/dependencia", asignar(otro.dep, e.dep))
	// Borrarlo no: no se puede deshacer.
	gestor.expect(http.StatusForbidden, http.MethodDelete, ruta, nil)

	// Con alguien ligado, ya no.
	ligado := newTestClient(t)
	ligado.loginComo("rescatista")
	ligadoID := ligado.usuarioActual()
	e.admin.expect(http.StatusOK, http.MethodPut, rutaDependenciaDe(ligadoID), map[string]any{"dependencia_id": e.dep})
	resuelto := map[string]any{"estado": "Resuelto"}
	gestor.expect(http.StatusForbidden, http.MethodPatch, ruta+"/estado", resuelto)
	gestor.expect(http.StatusForbidden, http.MethodPatch, ruta+"/dependencia", asignar(e.dep, nil))

	// Un suspendido no cuenta: otra vez lo atiende cualquiera.
	e.suspender(ligadoID)
	ciudadano.expect(http.StatusForbidden, http.MethodPatch, ruta+"/estado", resuelto)
	gestor.expect(http.StatusOK, http.MethodPatch, ruta+"/estado", resuelto)
	gestor.expect(http.StatusForbidden, http.MethodDelete, ruta, nil)
	e.admin.expect(http.StatusNoContent, http.MethodDelete, ruta, nil)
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

// Las mismas filas bloqueadas por dos caminos a la vez no acaban en un 500 (por
// un bloqueo mutuo o una clave foránea).
func TestBloqueosDependenciaSinErrores(t *testing.T) {
	revisar := func(caso string, status []int) {
		t.Helper()
		for _, s := range status {
			if s >= http.StatusInternalServerError {
				t.Fatalf("%s: status %v", caso, status)
			}
		}
	}
	for range 8 {
		// Un gerente crea reportes mientras se le quita la dependencia.
		e := nuevoEquipo(t, 1)
		gerente := newTestClient(t)
		gerente.loginComo("rescatista")
		id := gerente.usuarioActual()
		e.admin.expect(http.StatusOK, http.MethodPut, rutaDependenciaDe(id), map[string]any{"dependencia_id": e.dep})
		crear := func() *httptest.ResponseRecorder {
			return gerente.do(http.MethodPost, "/v1/reportes", map[string]any{
				"incidente_id": incidenteSocavon, "latitude": 32.5149, "longitude": -117.0382, "dependencia_id": e.dep,
			})
		}
		revisar("crear reporte y quitar gerente", e.aLaVez(crear, crear, func() *httptest.ResponseRecorder {
			return e.admin.do(http.MethodDelete, rutaDependenciaDe(id), nil)
		}, crear))

		// Se borra una dependencia mientras se le asigna un usuario.
		vacia := nuevoEquipo(t, 0)
		revisar("borrar dependencia y asignarla", e.aLaVez(
			func() *httptest.ResponseRecorder {
				return e.admin.do(http.MethodPut, rutaDependenciaDe(id), map[string]any{"dependencia_id": vacia.dep})
			},
			func() *httptest.ResponseRecorder {
				return e.admin.do(http.MethodDelete, "/v1/dependencias/"+vacia.dep.String(), nil)
			},
		))

		// Se reabre un histórico mientras se quita al último gerente.
		h := nuevoEquipo(t, 1)
		ruta := "/v1/reportes/" + h.reporteAbierto().String() + "/historico"
		h.admin.expect(http.StatusOK, http.MethodPut, ruta, nil)
		revisar("reabrir y quitar gerente", h.aLaVez(
			func() *httptest.ResponseRecorder { return h.admin.do(http.MethodDelete, ruta, nil) },
			func() *httptest.ResponseRecorder {
				return h.admin.do(http.MethodDelete, rutaDependenciaDe(h.gerentes[0]), nil)
			},
		))
	}
}

// Al asignarle una dependencia a un reporte, mientras se espera a la
// dependencia el reporte sigue libre. Cambiar el rol de un gerente bloquea
// primero la dependencia y luego sus reportes: con el orden contrario aquí, las
// dos peticiones se esperarían entre sí y una acabaría en 500.
func TestAsignarReporteBloqueaAntesLaDependencia(t *testing.T) {
	e := nuevoEquipo(t, 1)
	reporte := e.admin.crearReporte().Id

	tx, err := testPool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if _, err := tx.Exec(t.Context(), `SELECT 1 FROM dependencias WHERE id = $1 FOR UPDATE`, e.dep); err != nil {
		t.Fatal(err)
	}

	listo := make(chan int, 1)
	go func() {
		listo <- e.admin.do(http.MethodPatch, "/v1/reportes/"+reporte.String()+"/dependencia",
			map[string]any{"dependencia_id": e.dep, "dependencia_id_esperada": nil}).Code
	}()

	esperando := false
	for limite := time.Now().Add(10 * time.Second); !esperando && time.Now().Before(limite); time.Sleep(20 * time.Millisecond) {
		if err := tx.QueryRow(t.Context(),
			`SELECT EXISTS (SELECT 1 FROM pg_locks WHERE NOT granted AND pg_backend_pid() = ANY (pg_blocking_pids(pid)))`,
		).Scan(&esperando); err != nil {
			t.Fatal(err)
		}
	}
	if !esperando {
		t.Fatal("la asignación no llegó a esperar a la dependencia")
	}
	if _, err := tx.Exec(t.Context(), `SELECT 1 FROM reporte WHERE id = $1 FOR UPDATE NOWAIT`, reporte); err != nil {
		t.Fatalf("la asignación bloqueó el reporte antes que la dependencia: %v", err)
	}
	if err := tx.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	if status := <-listo; status != http.StatusOK {
		t.Fatalf("asignar la dependencia: status = %d, quería 200", status)
	}
}

// gerente liga un rescatista nuevo a la dependencia y devuelve su cliente.
func (e *equipo) gerente() (*testClient, uuid.UUID) {
	e.t.Helper()
	c := newTestClient(e.t)
	c.loginComo("rescatista")
	id := c.usuarioActual()
	e.admin.expect(http.StatusOK, http.MethodPut, rutaDependenciaDe(id), map[string]any{"dependencia_id": e.dep})
	return c, id
}

// enOrden retiene la fila que bloquea sql, lanza las peticiones una por una
// (cada una cuando la anterior ya espera un bloqueo), suelta la fila y devuelve
// los status. Así el cruce se da siempre, sin depender de la suerte.
func (e *equipo) enOrden(sql string, id uuid.UUID, peticiones ...func() *httptest.ResponseRecorder) []int {
	e.t.Helper()
	tx, err := testPool(e.t).Begin(e.t.Context())
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if _, err := tx.Exec(e.t.Context(), sql, id); err != nil {
		e.t.Fatal(err)
	}

	status := make([]int, len(peticiones))
	var wg sync.WaitGroup
	for i, p := range peticiones {
		wg.Go(func() { status[i] = p().Code })
		esperando := 0
		for limite := time.Now().Add(10 * time.Second); esperando <= i; time.Sleep(10 * time.Millisecond) {
			if time.Now().After(limite) {
				e.t.Fatalf("la petición %d no llegó a esperar un bloqueo", i)
			}
			if err := tx.QueryRow(e.t.Context(),
				`SELECT count(DISTINCT pid) FROM pg_locks WHERE NOT granted`).Scan(&esperando); err != nil {
				e.t.Fatal(err)
			}
		}
	}
	if err := tx.Rollback(e.t.Context()); err != nil {
		e.t.Fatal(err)
	}
	wg.Wait()
	return status
}

// Un gerente gestiona un reporte mientras un admin le quita la dependencia o el
// rol. Todas las operaciones bloquean usuario, dependencia y reporte en ese
// orden, así que se esperan en fila; antes acababan en un bloqueo mutuo (500).
func TestGestionarReporteMientrasSeQuitaAlGerente(t *testing.T) {
	revisar := func(t *testing.T, status, quiero []int) {
		t.Helper()
		if !slices.Equal(status, quiero) {
			t.Fatalf("status = %v, quería %v", status, quiero)
		}
	}

	t.Run("asignar", func(t *testing.T) {
		e := nuevoEquipo(t, 1)
		gerente, id := e.gerente()
		reporte := e.admin.crearReporte().Id
		status := e.enOrden(`SELECT 1 FROM reporte WHERE id = $1 FOR UPDATE`, reporte,
			func() *httptest.ResponseRecorder {
				return gerente.do(http.MethodPatch, "/v1/reportes/"+reporte.String()+"/dependencia",
					map[string]any{"dependencia_id": e.dep, "dependencia_id_esperada": nil})
			},
			func() *httptest.ResponseRecorder {
				return e.admin.do(http.MethodDelete, rutaDependenciaDe(id), nil)
			},
		)
		revisar(t, status, []int{http.StatusOK, http.StatusOK})
	})

	// Otro gerente asigna el reporte a la vez: retiene la dependencia y espera
	// el reporte. Al degradado le toca después de perder el rol: 403.
	for _, caso := range []struct {
		nombre, metodo, sufijo string
		cuerpo                 any
	}{
		{"cambiar estado", http.MethodPatch, "/estado", map[string]any{"estado": "Probable"}},
		{"eliminar", http.MethodDelete, "", nil},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			e := nuevoEquipo(t, 0)
			otro, _ := e.gerente()
			gerente, id := e.gerente()
			ruta := "/v1/reportes/" + e.reporteAbierto().String()
			status := e.enOrden(`SELECT 1 FROM dependencias WHERE id = $1 FOR UPDATE`, e.dep,
				func() *httptest.ResponseRecorder {
					return otro.do(http.MethodPatch, ruta+"/dependencia",
						map[string]any{"dependencia_id": e.dep, "dependencia_id_esperada": e.dep})
				},
				func() *httptest.ResponseRecorder {
					return e.admin.do(http.MethodPatch, cambiarRolRuta(id), map[string]any{"rol": "ciudadano"})
				},
				func() *httptest.ResponseRecorder { return gerente.do(caso.metodo, ruta+caso.sufijo, caso.cuerpo) },
			)
			revisar(t, status, []int{http.StatusOK, http.StatusOK, http.StatusForbidden})
		})
	}
}

// Se reabre un histórico a la vez que su único gerente pasa a ciudadano. Gane
// quien gane, el reporte sigue asignado: si ya está abierto, el gerente no se
// puede ir; si el gerente se fue antes, el reporte se reabre como estaba.
func TestReabrirMientrasSeVaElUltimoGerente(t *testing.T) {
	for _, reabrePrimero := range []bool{true, false} {
		e := nuevoEquipo(t, 1)
		otroAdmin := newTestClient(t)
		otroAdmin.loginComo("admin")
		ruta := "/v1/reportes/" + e.reporteAbierto().String()
		e.admin.expect(http.StatusOK, http.MethodPut, ruta+"/historico", nil)

		reabrir := func() *httptest.ResponseRecorder { return otroAdmin.do(http.MethodDelete, ruta+"/historico", nil) }
		degradar := func() *httptest.ResponseRecorder {
			return e.admin.do(http.MethodPatch, cambiarRolRuta(e.gerentes[0]), map[string]any{"rol": "ciudadano"})
		}
		peticiones, quiero := []func() *httptest.ResponseRecorder{degradar, reabrir}, []int{http.StatusOK, http.StatusOK}
		if reabrePrimero {
			peticiones, quiero = []func() *httptest.ResponseRecorder{reabrir, degradar}, []int{http.StatusOK, http.StatusConflict}
		}
		status := e.enOrden(`SELECT 1 FROM dependencias WHERE id = $1 FOR UPDATE`, e.dep, peticiones...)
		if !slices.Equal(status, quiero) {
			t.Fatalf("reabre primero = %v: status = %v, quería %v", reabrePrimero, status, quiero)
		}
		r := decode[httpapi.Reporte](t, e.admin.expect(http.StatusOK, http.MethodGet, ruta, nil))
		if r.DependenciaId == nil || *r.DependenciaId != e.dep {
			t.Fatalf("reabre primero = %v: dependencia = %v, quería %s", reabrePrimero, r.DependenciaId, e.dep)
		}
	}
}

// Al pasar a ciudadano, la respuesta trae dependencia_id nulo, no lo omite.
func TestCambiarRolDevuelveDependenciaNula(t *testing.T) {
	e := nuevoEquipo(t, 1)
	r := decode[map[string]any](t, e.admin.expect(http.StatusOK, http.MethodPatch, cambiarRolRuta(e.gerentes[0]), map[string]any{"rol": "ciudadano"}))
	if v, ok := r["dependencia_id"]; !ok || v != nil {
		t.Fatalf("dependencia_id = %v (presente: %v), quería null", v, ok)
	}
}

// El estado se vuelve a leer al escribir: si lo suspenden con la petición en
// curso, ya pasó el middleware pero no gestiona, aunque sea admin. La siguiente
// petición ya no entra.
func TestSuspendidoNoGestionaReportes(t *testing.T) {
	e := nuevoEquipo(t, 1)
	for _, rol := range []string{"admin", "rescatista"} {
		c := newTestClient(t)
		c.loginComo(rol)
		ruta := "/v1/reportes/" + e.admin.crearReporte().Id.String()
		id := c.usuarioActual()
		acciones := []struct {
			nombre, metodo, sufijo string
			cuerpo                 any
		}{
			{"cambiar estado", http.MethodPatch, "/estado", map[string]any{"estado": "Probable"}},
			{"marcar histórico", http.MethodPut, "/historico", nil},
			{"asignar dependencia", http.MethodPatch, "/dependencia", map[string]any{"dependencia_id": e.dep, "dependencia_id_esperada": nil}},
			{"eliminar", http.MethodDelete, "", nil},
		}
		peticiones := make([]func() *httptest.ResponseRecorder, len(acciones))
		for i, p := range acciones {
			peticiones[i] = func() *httptest.ResponseRecorder { return c.do(p.metodo, ruta+p.sufijo, p.cuerpo) }
		}
		status := mientras(t, `UPDATE users SET state = 'Suspendido' WHERE id = $1`, []any{id}, peticiones...)
		for i, p := range acciones {
			if status[i] != http.StatusForbidden {
				t.Errorf("%s %s: status = %d, quería 403", rol, p.nombre, status[i])
			}
		}
		c.expect(http.StatusUnauthorized, http.MethodGet, "/v1/auth/me", nil)
	}
}
