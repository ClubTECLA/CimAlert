package server_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/ClubTECLA/cimalert/backend/internal/middleware"
	"github.com/ClubTECLA/cimalert/backend/internal/realtime"
	"github.com/google/uuid"
)

func rutaSuspender(id uuid.UUID) string { return "/v1/users/" + id.String() + "/suspender" }

func rutaReactivar(id uuid.UUID) string { return "/v1/users/" + id.String() + "/reactivar" }

func nuevoAdmin(t *testing.T, opts ...opcionTest) *testClient {
	t.Helper()
	c := newTestClient(t, opts...)
	c.loginComo("admin")
	return c
}

// eventos cuenta las filas del historial de esa acción sobre el usuario hechas
// por actor.
func eventos(t *testing.T, actor, usuario uuid.UUID, accion string) int {
	t.Helper()
	var n int
	if err := testPool(t).QueryRow(t.Context(),
		`SELECT count(*) FROM historial WHERE actor_id = $1 AND entidad = 'usuario' AND entidad_id = $2 AND accion = $3`,
		actor, usuario.String(), accion).Scan(&n); err != nil {
		t.Fatalf("contando historial: %v", err)
	}
	return n
}

func estadoDe(t *testing.T, id uuid.UUID) string {
	t.Helper()
	var estado string
	if err := testPool(t).QueryRow(t.Context(),
		`SELECT coalesce(state::text, '') FROM users WHERE id = $1`, id).Scan(&estado); err != nil {
		t.Fatalf("leyendo estado: %v", err)
	}
	return estado
}

func apareceSuspendido(t *testing.T, admin *testClient, id uuid.UUID) bool {
	t.Helper()
	usuarios := decode[[]httpapi.UsuarioResumen](t, admin.expect(http.StatusOK, http.MethodGet, "/v1/users", nil))
	i := slices.IndexFunc(usuarios, func(u httpapi.UsuarioResumen) bool { return u.Id == id })
	if i < 0 {
		t.Fatalf("el usuario %s no está en la lista", id)
	}
	return usuarios[i].Suspendido
}

func TestSuspenderYReactivar(t *testing.T) {
	admin := nuevoAdmin(t)
	adminID := admin.usuarioActual()

	c := newTestClient(t)
	email, cookie := c.loginWeb(true)
	c.reloginar(email, "password123")
	id := c.usuarioActual()
	tokenViejo := c.token
	ejecutar(t, `UPDATE users SET state = 'Verificado' WHERE id = $1`, id)

	admin.expect(http.StatusNoContent, http.MethodPost, rutaSuspender(id), nil)

	c.expect(http.StatusUnauthorized, http.MethodGet, "/v1/auth/me", nil)
	c.refreshCookie(http.StatusUnauthorized, cookie.Value)
	if n := sesionesVivas(t, email); n != 0 {
		t.Errorf("sesiones vivas = %d, quería 0", n)
	}
	c.expect(http.StatusForbidden, http.MethodPost, "/v1/auth/login", map[string]any{"email": email, "password": "password123"})
	if !apareceSuspendido(t, admin, id) {
		t.Error("la lista no lo marca como suspendido")
	}

	// Repetir no cambia nada ni duplica el historial.
	admin.expect(http.StatusNoContent, http.MethodPost, rutaSuspender(id), nil)
	if n := eventos(t, adminID, id, "usuario.suspender"); n != 1 {
		t.Errorf("eventos de suspender = %d, quería 1", n)
	}

	admin.expect(http.StatusNoContent, http.MethodPost, rutaReactivar(id), nil)
	if got := estadoDe(t, id); got != "Verificado" {
		t.Errorf("estado = %q, quería el anterior, Verificado", got)
	}
	if apareceSuspendido(t, admin, id) {
		t.Error("la lista lo sigue marcando como suspendido")
	}

	// Lo de antes de la suspensión sigue sin servir.
	c.token = tokenViejo
	c.expect(http.StatusUnauthorized, http.MethodGet, "/v1/auth/me", nil)
	c.refreshCookie(http.StatusUnauthorized, cookie.Value)

	// Un login nuevo sí, con su refresh.
	rec := c.expect(http.StatusOK, http.MethodPost, "/v1/auth/login", map[string]any{"email": email, "password": "password123"})
	c.token = decode[httpapi.AuthResponse](t, rec).AccessToken
	c.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil)
	c.refreshCookie(http.StatusOK, cookieRefresh(rec).Value)

	admin.expect(http.StatusNoContent, http.MethodPost, rutaReactivar(id), nil)
	if n := eventos(t, adminID, id, "usuario.reactivar"); n != 1 {
		t.Errorf("eventos de reactivar = %d, quería 1", n)
	}
}

func TestSuspenderRechazos(t *testing.T) {
	emailPrincipal, password := credenciales()
	admin := nuevoAdmin(t, conAdminPrincipal(emailPrincipal))
	admin2 := nuevoAdmin(t)

	principal := newTestClient(t)
	principal.expect(http.StatusCreated, http.MethodPost, "/v1/auth/register", map[string]any{
		"email": emailPrincipal, "username": "principal", "password": password, "acepta_terminos": true,
	})
	principal.reloginar(emailPrincipal, password)

	moderador := newTestClient(t)
	moderador.loginComo("moderador")
	ciudadano := newTestClient(t)
	ciudadano.login()

	casos := []struct {
		nombre string
		quien  *testClient
		ruta   string
		want   int
	}{
		{"a sí mismo", admin, rutaSuspender(admin.usuarioActual()), http.StatusForbidden},
		{"a otro admin", admin, rutaSuspender(admin2.usuarioActual()), http.StatusForbidden},
		{"al administrador principal", admin, rutaSuspender(principal.usuarioActual()), http.StatusForbidden},
		{"usuario inexistente", admin, rutaSuspender(uuid.New()), http.StatusNotFound},
		{"reactivar inexistente", admin, rutaReactivar(uuid.New()), http.StatusNotFound},
		{"id que no es UUID", admin, "/v1/users/5/suspender", http.StatusBadRequest},
		{"sin ser admin", moderador, rutaSuspender(ciudadano.usuarioActual()), http.StatusForbidden},
		{"reactivar sin ser admin", moderador, rutaReactivar(ciudadano.usuarioActual()), http.StatusForbidden},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if r := c.quien.do(http.MethodPost, c.ruta, nil); r.Code != c.want {
				t.Fatalf("status = %d, quería %d: %s", r.Code, c.want, r.Body)
			}
		})
	}
	for _, c := range []*testClient{admin2, principal, ciudadano} {
		if got := estadoDe(t, c.usuarioActual()); got == "Suspendido" {
			t.Errorf("quedó suspendido %s", c.usuarioActual())
		}
	}
}

// El último usuario activo de una dependencia no se suspende, tenga o no
// reportes abiertos.
func TestSuspenderUltimoDeDependencia(t *testing.T) {
	e := nuevoEquipo(t, 1)
	unico := e.gerentes[0]
	e.admin.expect(http.StatusConflict, http.MethodPost, rutaSuspender(unico), nil)

	_, otro := e.gerente()
	e.admin.expect(http.StatusNoContent, http.MethodPost, rutaSuspender(otro), nil)
	// El suspendido ya no cuenta.
	e.admin.expect(http.StatusConflict, http.MethodPost, rutaSuspender(unico), nil)

	// Reactivado, vuelve a contar.
	e.admin.expect(http.StatusNoContent, http.MethodPost, rutaReactivar(otro), nil)
	e.admin.expect(http.StatusNoContent, http.MethodPost, rutaSuspender(unico), nil)
}

// Un rol renombrado a "CIUDADANO" no es el de ciudadano: su último usuario
// activo en una dependencia tampoco se suspende.
func TestSuspenderUltimoConRolParecidoACiudadano(t *testing.T) {
	e := nuevoEquipo(t, 1)
	ejecutar(t, `INSERT INTO roles (nombre) VALUES ('CIUDADANO')`)
	t.Cleanup(func() {
		ctx := context.Background()
		_, err := testPool(t).Exec(ctx, `UPDATE users SET rol_id = (SELECT id FROM roles WHERE nombre = 'ciudadano')
			WHERE rol_id = (SELECT id FROM roles WHERE nombre = 'CIUDADANO')`)
		if err == nil {
			_, err = testPool(t).Exec(ctx, `DELETE FROM roles WHERE nombre = 'CIUDADANO'`)
		}
		if err != nil {
			t.Errorf("quitando el rol de prueba: %v", err)
		}
	})
	ejecutar(t, `UPDATE users SET rol_id = (SELECT id FROM roles WHERE nombre = 'CIUDADANO') WHERE id = $1`, e.gerentes[0])

	e.admin.expect(http.StatusConflict, http.MethodPost, rutaSuspender(e.gerentes[0]), nil)
}

// El ticket lleva la sesión que validó Auth: si suspenden entre esa validación y
// la emisión, no sirve ni después de reactivar.
func TestSuspenderMientrasSePideTicket(t *testing.T) {
	admin := nuevoAdmin(t)
	var trasValidar func()
	c := newTestClient(t, conTiempoReal(realtime.NewHub()), conEstado(
		func(estado middleware.AuthStateFunc) middleware.AuthStateFunc {
			return func(ctx context.Context, userID uuid.UUID) (middleware.AuthState, error) {
				s, err := estado(ctx, userID)
				if f := trasValidar; f != nil {
					trasValidar = nil
					f()
				}
				return s, err
			}
		}))
	c.login()
	id := c.usuarioActual()

	trasValidar = func() { admin.expect(http.StatusNoContent, http.MethodPost, rutaSuspender(id), nil) }
	ticket := decode[map[string]string](t, c.expect(http.StatusOK, http.MethodPost, "/v1/reportes/stream-ticket", nil))["ticket"]
	admin.expect(http.StatusNoContent, http.MethodPost, rutaReactivar(id), nil)

	// Si lo aceptara, el stream quedaría abierto hasta que venza ctx.
	ctx, cancelar := context.WithTimeout(t.Context(), time.Second)
	defer cancelar()
	rec := httptest.NewRecorder()
	c.router.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/reportes/stream?ticket="+ticket, nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, quería 401", rec.Code)
	}
}

// Dos suspensiones a la vez no dejan la dependencia sin usuarios activos.
func TestSuspenderConcurrente(t *testing.T) {
	for range 5 {
		e := nuevoEquipo(t, 2)
		suspender := func(id uuid.UUID) func() *httptest.ResponseRecorder {
			return func() *httptest.ResponseRecorder { return e.admin.do(http.MethodPost, rutaSuspender(id), nil) }
		}
		status := e.aLaVez(suspender(e.gerentes[0]), suspender(e.gerentes[1]))
		slices.Sort(status)
		if !slices.Equal(status, []int{http.StatusNoContent, http.StatusConflict}) {
			t.Fatalf("status = %v, quería [204 409]", status)
		}
	}
}

// Suspender corta el stream SSE abierto y anula los tickets ya pedidos, también
// después de reactivar.
func TestSuspenderCierraTiempoReal(t *testing.T) {
	hub := realtime.NewHub()
	admin := nuevoAdmin(t, conTiempoReal(hub))
	c := newTestClient(t, conTiempoReal(hub))
	email, password := c.loginComoConCredenciales("ciudadano")
	id := c.usuarioActual()

	srv := httptest.NewServer(c.router)
	defer srv.Close()
	ctx, cancelar := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancelar()

	pedirTicket := func() string {
		return decode[map[string]string](t, c.expect(http.StatusOK, http.MethodPost, "/v1/reportes/stream-ticket", nil))["ticket"]
	}
	abrir := func(ticket string) *http.Response {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/reportes/stream?ticket="+ticket, nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	abierto := abrir(pedirTicket())
	defer func() { _ = abierto.Body.Close() }()
	if abierto.StatusCode != http.StatusOK {
		t.Fatalf("stream: status = %d, quería 200", abierto.StatusCode)
	}
	sinUsar, paraDespues := pedirTicket(), pedirTicket()

	admin.expect(http.StatusNoContent, http.MethodPost, rutaSuspender(id), nil)

	// Si el servidor no cerrara la conexión, la lectura vencería con ctx.
	if _, err := io.ReadAll(abierto.Body); err != nil {
		t.Fatalf("el stream no se cerró: %v", err)
	}

	res := abrir(sinUsar)
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("ticket anterior: status = %d, quería 401", res.StatusCode)
	}
	c.expect(http.StatusUnauthorized, http.MethodPost, "/v1/reportes/stream-ticket", nil)

	admin.expect(http.StatusNoContent, http.MethodPost, rutaReactivar(id), nil)
	viejo := abrir(paraDespues)
	defer func() { _ = viejo.Body.Close() }()
	if viejo.StatusCode != http.StatusUnauthorized {
		t.Errorf("ticket anterior, ya reactivado: status = %d, quería 401", viejo.StatusCode)
	}
	c.reloginar(email, password)
	nuevo := abrir(pedirTicket())
	defer func() { _ = nuevo.Body.Close() }()
	if nuevo.StatusCode != http.StatusOK {
		t.Errorf("ticket nuevo: status = %d, quería 200", nuevo.StatusCode)
	}
}
