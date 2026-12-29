package server_test

// Tests de integración: corren el router real (server.NewRouter) contra una base
// Postgres real, sin levantar el servidor HTTP. Reemplazan las pruebas manuales
// de cmd/http-tests/requests.http.
//
// Solo requieren Docker corriendo: la base la levanta testdb_test.go en un
// contenedor desechable. Se corren con `go test ./...` como cualquier otro test.
//
// Todos los tests comparten esa base, así que cada uno registra su propio
// usuario (email único) y crea sus propios reportes, para no depender del
// orden ni de lo que hayan creado los demás.

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/area"
	"github.com/ClubTECLA/cimalert/backend/internal/centro"
	"github.com/ClubTECLA/cimalert/backend/internal/comentario"
	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/denuncia"
	"github.com/ClubTECLA/cimalert/backend/internal/dependencia"
	"github.com/ClubTECLA/cimalert/backend/internal/geo"
	"github.com/ClubTECLA/cimalert/backend/internal/googleid"
	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/ClubTECLA/cimalert/backend/internal/incidente"
	"github.com/ClubTECLA/cimalert/backend/internal/middleware"
	"github.com/ClubTECLA/cimalert/backend/internal/multimedia"
	"github.com/ClubTECLA/cimalert/backend/internal/realtime"
	"github.com/ClubTECLA/cimalert/backend/internal/reporte"
	"github.com/ClubTECLA/cimalert/backend/internal/riesgo"
	"github.com/ClubTECLA/cimalert/backend/internal/server"
	"github.com/ClubTECLA/cimalert/backend/internal/usuario"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const testJWTSecret = "test-secret-de-al-menos-32-bytes!!"

// incidenteSocavon es uno de los incidentes que siembra
// 005_seed_incidentes (1 luz, 2 socavon, 3 arbol, 4 drenaje, 5 deslave).
const incidenteSocavon = 2

// testClient manda peticiones al router en memoria, con el token del usuario
// autenticado si lo hay.
type testClient struct {
	t           *testing.T
	router      http.Handler
	token       string
	multimedia  *multimediaFalso
	mailer      *mailerFalso
	verificador *verificadorFalso
}

// verificadorFalso reemplaza al verificador de Google: devuelve los claims o
// el error que el test le pone con poner.
type verificadorFalso struct {
	mu     sync.Mutex
	claims googleid.Claims
	err    error
}

func (v *verificadorFalso) poner(c googleid.Claims, err error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.claims, v.err = c, err
}

func (v *verificadorFalso) Verificar(context.Context, string) (googleid.Claims, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.claims, v.err
}

// testRateLimitRafaga es la ráfaga por IP de los tests: el caso más largo
// ("PIN bloqueado") hace 7 peticiones de recuperación con el mismo cliente, más
// que la ráfaga de producción.
const testRateLimitRafaga = 10

// configTest son las variantes de newTestClient.
type configTest struct {
	sinGoogle        bool
	limiteSesionReal bool
	router           []server.RouterOption
	adminEmail       string
	hub              *realtime.Hub
	estado           func(middleware.AuthStateFunc) middleware.AuthStateFunc
}

// opcionTest ajusta newTestClient.
type opcionTest func(*configTest)

// sinGoogle arma el cliente sin verificador de Google, como un despliegue sin
// GOOGLE_CLIENT_IDS.
func sinGoogle() opcionTest {
	return func(c *configTest) { c.sinGoogle = true }
}

// limiteSesionReal deja el límite por IP de inicio de sesión con los valores
// de producción en vez del de los tests.
func limiteSesionReal() opcionTest {
	return func(c *configTest) { c.limiteSesionReal = true }
}

// conRouter agrega opciones al router, después de las de por defecto, así que
// las reemplazan.
func conRouter(opts ...server.RouterOption) opcionTest {
	return func(c *configTest) { c.router = append(c.router, opts...) }
}

// conAdminPrincipal define el ADMIN_EMAIL del servicio de usuarios.
func conAdminPrincipal(email string) opcionTest {
	return func(c *configTest) { c.adminEmail = email }
}

// conTiempoReal monta las rutas SSE sobre hub y deja que suspender cierre sus
// conexiones, como server.New.
func conTiempoReal(hub *realtime.Hub) opcionTest {
	return func(c *configTest) { c.hub = hub }
}

// conEstado envuelve la consulta de estado del router, para provocar cambios en
// mitad de una petición.
func conEstado(envolver func(middleware.AuthStateFunc) middleware.AuthStateFunc) opcionTest {
	return func(c *configTest) { c.estado = envolver }
}

// newTestClient arma el router con los servicios reales sobre la base de los
// tests, igual que cmd/api.
func newTestClient(t *testing.T, opts ...opcionTest) *testClient {
	t.Helper()

	var cfg configTest
	for _, opt := range opts {
		opt(&cfg)
	}

	// Se arman antes que NewAuth, que recibe los dos con WithGoogle.
	almacen := &multimediaFalso{}
	mailer := &mailerFalso{}
	verificador := &verificadorFalso{}

	authOpts := []usuario.AuthOption{usuario.WithArchivos(almacen)}
	if !cfg.sinGoogle {
		authOpts = append(authOpts, usuario.WithGoogle(verificador, mailer))
	}

	usuarios := usuario.NewStore(testPool(t))
	auth, err := usuario.NewAuth(t.Context(), usuarios, []byte(testJWTSecret), time.Hour, authOpts...)
	if err != nil {
		t.Fatalf("creando AuthService: %v", err)
	}

	routerOpts := []server.RouterOption{server.WithRateLimitRafaga(testRateLimitRafaga), server.WithDocs(true)}
	if !cfg.limiteSesionReal {
		// Muchos tests inician sesión desde la misma IP; con el límite de
		// producción recibirían 429.
		routerOpts = append(routerOpts, server.WithRateLimitSesion(1000, time.Millisecond))
	}
	routerOpts = append(routerOpts, cfg.router...)
	var svcOpts []usuario.ServiceOption
	if cfg.hub != nil {
		routerOpts = append(routerOpts, server.WithRealtime(cfg.hub))
		svcOpts = append(svcOpts, usuario.WithConexiones(cfg.hub))
	}

	reportes := reporte.NewService(reporte.NewStore(testPool(t)), almacen, geo.PoligonoBC, nil)
	centros := centro.NewService(centro.NewStore(testPool(t)))

	gin.SetMode(gin.TestMode)
	estado := middleware.AuthStateFunc(usuarios.GetAuthState)
	if cfg.estado != nil {
		estado = cfg.estado(estado)
	}
	router := server.NewRouter(server.Handlers{
		Reportes:    reporte.NewHandler(reportes),
		Incidentes:  incidente.NewHandler(incidente.NewService(incidente.NewStore(testPool(t)), nil)),
		Comentarios: comentario.NewHandler(comentario.NewService(comentario.NewStore(testPool(t)))),
		Usuarios:    usuario.NewHandler(auth, usuario.NewService(usuarios, cfg.adminEmail, svcOpts...), usuario.NewRecuperacion(usuarios, mailer, []byte(testJWTSecret)), usuario.CookieConfig{Path: testCookiePath, Secure: true}),
		Multimedia: multimedia.NewHandler(multimedia.NewService(multimedia.NewStore(testPool(t)), almacen, multimedia.OpcionesFoto{
			MaxBytes:   3 << 20,
			MaxPixeles: 16_000_000,
		}, multimedia.OpcionesVideo{
			MaxBytes:    8 << 20,
			MaxDuracion: 6 * time.Second,
		})),
		Centros:      centro.NewHandler(centros),
		Denuncias:    denuncia.NewHandler(denuncia.NewService(denuncia.NewStore(testPool(t)))),
		Areas:        area.NewHandler(area.NewService(reportes, centros)),
		Riesgo:       riesgo.NewHandler(riesgo.NewService(riesgo.NewStore(testPool(t)), geo.PoligonoBC)),
		Dependencias: dependencia.NewHandler(dependencia.NewService(dependencia.NewStore(testPool(t)))),
	}, testJWTSecret, estado, routerOpts...)

	return &testClient{t: t, router: router, multimedia: almacen, mailer: mailer, verificador: verificador}
}

// do manda la petición y devuelve la respuesta grabada. body se serializa a
// JSON si no es nil.
func (c *testClient) do(method, path string, body any) *httptest.ResponseRecorder {
	c.t.Helper()

	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			c.t.Fatalf("serializando body: %v", err)
		}
		reader = bytes.NewReader(b)
	}

	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	rec := httptest.NewRecorder()
	c.router.ServeHTTP(rec, req)
	return rec
}

// expect manda la petición y falla el test si el status no es el esperado.
func (c *testClient) expect(want int, method, path string, body any) *httptest.ResponseRecorder {
	c.t.Helper()

	rec := c.do(method, path, body)
	if rec.Code != want {
		c.t.Fatalf("%s %s: status = %d, quería %d; body: %s", method, path, rec.Code, want, rec.Body)
	}
	return rec
}

// decode deserializa la respuesta en el tipo generado del contrato, así que
// si el contrato cambia y el test no, el test deja de compilar.
func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("deserializando respuesta: %v; body: %s", err, rec.Body)
	}
	return v
}

// credenciales devuelve un email único por llamada, para que los tests no
// choquen entre sí ni con corridas anteriores.
func credenciales() (email, password string) {
	return fmt.Sprintf("test-%s@example.com", uuid.NewString()), "password123"
}

// credencialesGmail es como credenciales pero con un email @gmail.com, del
// que Google es la autoridad, para los tests de vínculo con Google.
func credencialesGmail() (email, password string) {
	return fmt.Sprintf("test-%s@gmail.com", uuid.NewString()), "password123"
}

// registrarGmail crea un usuario local con un email @gmail.com y devuelve sus
// credenciales, sin dejar el token en el cliente.
func (c *testClient) registrarGmail() (email, password string) {
	c.t.Helper()

	email, password = credencialesGmail()
	c.expect(http.StatusCreated, http.MethodPost, "/v1/auth/register", map[string]any{
		"email": email, "username": "tester", "password": password, "acepta_terminos": true,
	})
	return email, password
}

// login registra un usuario nuevo e inicia sesión con él, dejando el token
// en el cliente.
func (c *testClient) login() httpapi.AuthResponse {
	c.t.Helper()

	email, password := credenciales()
	c.expect(http.StatusCreated, http.MethodPost, "/v1/auth/register", map[string]any{
		"email": email, "username": "tester", "password": password, "acepta_terminos": true,
	})

	rec := c.expect(http.StatusOK, http.MethodPost, "/v1/auth/login", map[string]any{
		"email": email, "password": password,
	})
	auth := decode[httpapi.AuthResponse](c.t, rec)
	c.token = auth.AccessToken
	return auth
}

// crearReporte crea un reporte de socavón en el centro de Tijuana.
func (c *testClient) crearReporte() httpapi.Reporte {
	c.t.Helper()

	rec := c.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", map[string]any{
		"incidente_id": incidenteSocavon, "latitude": 32.5149, "longitude": -117.0382,
	})
	return decode[httpapi.Reporte](c.t, rec)
}

// loginComo registra un usuario, le asigna el rol dado directo en la base y
// luego inicia sesión, para que el token ya lleve ese rol.
func (c *testClient) loginComo(rol string) {
	c.t.Helper()

	email, password := credenciales()
	c.expect(http.StatusCreated, http.MethodPost, "/v1/auth/register", map[string]any{
		"email": email, "username": "tester", "password": password, "acepta_terminos": true,
	})

	_, err := testPool(c.t).Exec(c.t.Context(),
		`UPDATE users SET rol_id = (SELECT id FROM roles WHERE nombre = $1) WHERE email = $2`,
		rol, email)
	if err != nil {
		c.t.Fatalf("asignando rol %q: %v", rol, err)
	}

	rec := c.expect(http.StatusOK, http.MethodPost, "/v1/auth/login", map[string]any{
		"email": email, "password": password,
	})
	c.token = decode[httpapi.AuthResponse](c.t, rec).AccessToken
}

// loginComoConCredenciales es como loginComo pero devuelve email y password,
// para poder volver a iniciar sesión después de que cambie el rol.
func (c *testClient) loginComoConCredenciales(rol string) (email, password string) {
	c.t.Helper()

	email, password = credenciales()
	c.expect(http.StatusCreated, http.MethodPost, "/v1/auth/register", map[string]any{
		"email": email, "username": "tester", "password": password, "acepta_terminos": true,
	})
	_, err := testPool(c.t).Exec(c.t.Context(),
		`UPDATE users SET rol_id = (SELECT id FROM roles WHERE nombre = $1) WHERE email = $2`,
		rol, email)
	if err != nil {
		c.t.Fatalf("asignando rol %q: %v", rol, err)
	}
	c.reloginar(email, password)
	return email, password
}

// reloginar inicia sesión con credenciales existentes y deja el token nuevo.
func (c *testClient) reloginar(email, password string) {
	c.t.Helper()
	rec := c.expect(http.StatusOK, http.MethodPost, "/v1/auth/login", map[string]any{
		"email": email, "password": password,
	})
	c.token = decode[httpapi.AuthResponse](c.t, rec).AccessToken
}

// TestStatus cubre las peticiones donde solo importa el código de respuesta.
func TestStatus(t *testing.T) {
	c := newTestClient(t)
	c.login()

	tests := []struct {
		name   string
		method string
		path   string
		body   any
		noAuth bool
		want   int
	}{
		{name: "health", method: http.MethodGet, path: "/health", want: http.StatusOK},
		{name: "contrato OpenAPI", method: http.MethodGet, path: "/v1/openapi.json", want: http.StatusOK},
		{name: "documentación", method: http.MethodGet, path: "/v1/docs", noAuth: true, want: http.StatusOK},
		{
			name: "login con contraseña incorrecta", method: http.MethodPost, path: "/v1/auth/login",
			body: map[string]any{"email": "nadie@example.com", "password": "incorrecta123"},
			want: http.StatusUnauthorized,
		},
		{name: "usuario actual sin token", method: http.MethodGet, path: "/v1/auth/me", noAuth: true, want: http.StatusUnauthorized},
		{
			name: "crear reporte con incidente inexistente", method: http.MethodPost, path: "/v1/reportes",
			body: map[string]any{"incidente_id": 999, "latitude": 32.5149, "longitude": -117.0382},
			want: http.StatusBadRequest,
		},
		{
			name: "crear reporte fuera de la zona permitida", method: http.MethodPost, path: "/v1/reportes",
			body: map[string]any{"incidente_id": 1, "latitude": 32.7157, "longitude": -117.1611},
			want: http.StatusBadRequest,
		},
		{name: "obtener reporte inexistente", method: http.MethodGet, path: "/v1/reportes/" + uuid.Nil.String(), want: http.StatusNotFound},
		{name: "obtener reporte con id que no es UUID", method: http.MethodGet, path: "/v1/reportes/5", want: http.StatusBadRequest},
		{name: "listar con área incompleta", method: http.MethodGet, path: "/v1/reportes?min_lat=32.4", want: http.StatusBadRequest},
		{name: "avistamiento en reporte inexistente", method: http.MethodPatch, path: "/v1/reportes/" + uuid.Nil.String() + "/avistamientos", want: http.StatusNotFound},
		{
			name: "comentar reporte inexistente", method: http.MethodPost, path: "/v1/reportes/" + uuid.New().String() + "/comentarios",
			body: map[string]any{"comentario": "¿Sigue ahí?"},
			want: http.StatusNotFound,
		},
		{name: "cercanos sin radio", method: http.MethodGet, path: "/v1/reportes/cercanos?lat=32.5149&lng=-117.0382", want: http.StatusBadRequest},
		{name: "cercanos con radio mayor al máximo", method: http.MethodGet, path: "/v1/reportes/cercanos?lat=32.5149&lng=-117.0382&radio=50001", want: http.StatusBadRequest},
		{name: "cercanos con latitud fuera de rango", method: http.MethodGet, path: "/v1/reportes/cercanos?lat=91&lng=-117.0382&radio=2000", want: http.StatusBadRequest},
		{name: "cercanos con estado fuera del enum", method: http.MethodGet, path: "/v1/reportes/cercanos?lat=32.5149&lng=-117.0382&radio=2000&estado=Arreglado", want: http.StatusBadRequest},
		{name: "cercanos con límite 0", method: http.MethodGet, path: "/v1/reportes/cercanos?lat=32.5149&lng=-117.0382&radio=2000&limite=0", want: http.StatusBadRequest},
		{name: "cercanos sin token", method: http.MethodGet, path: "/v1/reportes/cercanos?lat=32.5149&lng=-117.0382&radio=2000", noAuth: true, want: http.StatusOK},
		{name: "mis reportes con límite 0", method: http.MethodGet, path: "/v1/reportes/me?limite=0", want: http.StatusBadRequest},
		{name: "mis reportes con límite mayor al máximo", method: http.MethodGet, path: "/v1/reportes/me?limite=501", want: http.StatusBadRequest},
		{name: "mis reportes sin token", method: http.MethodGet, path: "/v1/reportes/me", noAuth: true, want: http.StatusUnauthorized},
		{name: "logout", method: http.MethodPost, path: "/v1/auth/logout", want: http.StatusNoContent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tc := *c
			tc.t = t
			if tt.noAuth {
				tc.token = ""
			}
			tc.expect(tt.want, tt.method, tt.path, tt.body)
		})
	}
}

func TestRegistroEmailDuplicado(t *testing.T) {
	c := newTestClient(t)

	email, password := credenciales()
	body := map[string]any{"email": email, "username": "tester", "password": password, "acepta_terminos": true}
	c.expect(http.StatusCreated, http.MethodPost, "/v1/auth/register", body)
	c.expect(http.StatusConflict, http.MethodPost, "/v1/auth/register", body)
}

func TestUsuarioActual(t *testing.T) {
	c := newTestClient(t)
	auth := c.login()

	rec := c.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil)
	me := decode[httpapi.UsuarioMeResponse](t, rec)

	if me.Id != auth.User.Id {
		t.Errorf("id = %v, quería %v", me.Id, auth.User.Id)
	}
	if me.Email != auth.User.Email {
		t.Errorf("email = %q, quería %q", me.Email, auth.User.Email)
	}
}

func TestCrearYObtenerReporte(t *testing.T) {
	c := newTestClient(t)
	c.login()

	creado := c.crearReporte()
	if creado.IncidenteId != incidenteSocavon {
		t.Errorf("incidente_id = %d, quería %d", creado.IncidenteId, incidenteSocavon)
	}

	rec := c.expect(http.StatusOK, http.MethodGet, "/v1/reportes/"+creado.Id.String(), nil)
	obtenido := decode[httpapi.Reporte](t, rec)

	if obtenido.Id != creado.Id {
		t.Errorf("id = %v, quería %v", obtenido.Id, creado.Id)
	}
	if obtenido.Latitude != 32.5149 || obtenido.Longitude != -117.0382 {
		t.Errorf("ubicación = (%v, %v), quería (32.5149, -117.0382)", obtenido.Latitude, obtenido.Longitude)
	}
}

// Los clientes que aún mandan "multimedia" al crear (el campo ya no existe)
// siguen recibiendo 201, y el campo se ignora: la foto solo entra por
// POST /reportes/{id}/multimedia.
func TestCrearReporte_IgnoraElCampoMultimediaAnterior(t *testing.T) {
	c := newTestClient(t)
	c.login()

	rec := c.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", map[string]any{
		"incidente_id": incidenteSocavon, "latitude": 32.5149, "longitude": -117.0382,
		"multimedia": map[string]any{"path": "/multimedia/socavon.jpg"},
	})

	if creado := decode[httpapi.Reporte](t, rec); len(creado.Multimedia) != 0 {
		t.Errorf("multimedia = %+v, quería ninguna", creado.Multimedia)
	}
}

func TestCrearReporteOficial(t *testing.T) {
	body := map[string]any{
		"incidente_id": incidenteSocavon, "latitude": 32.5149, "longitude": -117.0382,
		"es_oficial": true,
	}

	rescatista := newTestClient(t)
	rescatista.loginComo("rescatista")
	rec := rescatista.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", body)
	creado := decode[httpapi.Reporte](t, rec)
	if !creado.EsOficial {
		t.Errorf("es_oficial = false, quería true")
	}
	rec = rescatista.expect(http.StatusOK, http.MethodGet, "/v1/reportes/"+creado.Id.String(), nil)
	if obtenido := decode[httpapi.Reporte](t, rec); !obtenido.EsOficial {
		t.Errorf("es_oficial al obtener = false, quería true")
	}

	ciudadano := newTestClient(t)
	ciudadano.login()
	ciudadano.expect(http.StatusForbidden, http.MethodPost, "/v1/reportes", body)

	body["es_oficial"] = false
	rec = ciudadano.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", body)
	if decode[httpapi.Reporte](t, rec).EsOficial {
		t.Errorf("es_oficial = true, quería false")
	}
}

func TestCrearReporteDireccion(t *testing.T) {
	c := newTestClient(t)
	c.login()

	rec := c.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", map[string]any{
		"incidente_id": incidenteSocavon, "latitude": 32.5149, "longitude": -117.0382,
		"direccion": "Av. Revolución 1234 · Zona Centro",
	})
	creado := decode[httpapi.Reporte](t, rec)
	if creado.Direccion == nil || *creado.Direccion != "Av. Revolución 1234 · Zona Centro" {
		t.Errorf("direccion = %v, quería %q", creado.Direccion, "Av. Revolución 1234 · Zona Centro")
	}
	rec = c.expect(http.StatusOK, http.MethodGet, "/v1/reportes/"+creado.Id.String(), nil)
	if obtenido := decode[httpapi.Reporte](t, rec); obtenido.Direccion == nil || *obtenido.Direccion != *creado.Direccion {
		t.Errorf("direccion al obtener = %v, quería %q", obtenido.Direccion, *creado.Direccion)
	}

	// Sin dirección el campo se omite de la respuesta.
	rec = c.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", map[string]any{
		"incidente_id": incidenteSocavon, "latitude": 32.5149, "longitude": -117.0382,
	})
	if d := decode[httpapi.Reporte](t, rec).Direccion; d != nil {
		t.Errorf("direccion = %q, quería ausente", *d)
	}

	c.expect(http.StatusBadRequest, http.MethodPost, "/v1/reportes", map[string]any{
		"incidente_id": incidenteSocavon, "latitude": 32.5149, "longitude": -117.0382,
		"direccion": strings.Repeat("a", 256),
	})
}

// El título no se guarda: se deriva de la etiqueta del incidente y la dirección,
// igual en el detalle, el listado del mapa y los cercanos.
func TestReporteTitulo(t *testing.T) {
	c := newTestClient(t)
	c.login()

	const lat, lng = 32.4321, -116.9123
	crear := func(body map[string]any) httpapi.Reporte {
		body["incidente_id"], body["latitude"], body["longitude"] = incidenteSocavon, lat, lng
		return decode[httpapi.Reporte](t, c.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", body))
	}
	conDireccion := crear(map[string]any{"direccion": "Calle Flores Magón 8267 · Zona Centro"})
	sinDireccion := crear(map[string]any{})

	want := map[uuid.UUID]string{
		conDireccion.Id: "Socavón en Calle Flores Magón 8267 · Zona Centro",
		sinDireccion.Id: "Socavón",
	}

	for id, titulo := range want {
		rec := c.expect(http.StatusOK, http.MethodGet, "/v1/reportes/"+id.String(), nil)
		if got := decode[httpapi.Reporte](t, rec).Titulo; got != titulo {
			t.Errorf("detalle %s: titulo = %q, quería %q", id, got, titulo)
		}
	}

	rec := c.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/v1/reportes?min_lat=%v&max_lat=%v&min_lng=%v&max_lng=%v", lat-0.001, lat+0.001, lng-0.001, lng+0.001), nil)
	encontrados := 0
	for _, r := range decode[[]httpapi.ReporteResumen](t, rec) {
		if titulo, ok := want[r.Id]; ok {
			encontrados++
			if r.Titulo != titulo {
				t.Errorf("listado %s: titulo = %q, quería %q", r.Id, r.Titulo, titulo)
			}
		}
	}
	if encontrados != len(want) {
		t.Errorf("listado: encontró %d de %d reportes", encontrados, len(want))
	}

	rec = c.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/v1/reportes/cercanos?lat=%v&lng=%v&radio=50", lat, lng), nil)
	encontrados = 0
	for _, r := range decode[[]httpapi.ReporteCercano](t, rec) {
		if titulo, ok := want[r.Id]; ok {
			encontrados++
			if r.Titulo != titulo {
				t.Errorf("cercanos %s: titulo = %q, quería %q", r.Id, r.Titulo, titulo)
			}
			if (r.Direccion != nil) != (r.Id == conDireccion.Id) {
				t.Errorf("cercanos %s: direccion = %v", r.Id, r.Direccion)
			}
		}
	}
	if encontrados != len(want) {
		t.Errorf("cercanos: encontró %d de %d reportes", encontrados, len(want))
	}
}

func TestCambiarEstadoReporte(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	creado := admin.crearReporte()

	rec := admin.expect(http.StatusOK, http.MethodPatch, "/v1/reportes/"+creado.Id.String()+"/estado", map[string]any{"estado": "Verificado"})
	if cambiado := decode[httpapi.Reporte](t, rec); cambiado.EstadoActual != httpapi.Verificado {
		t.Errorf("estado_actual = %q, quería %q", cambiado.EstadoActual, httpapi.Verificado)
	}

	admin.expect(http.StatusNotFound, http.MethodPatch, "/v1/reportes/"+uuid.NewString()+"/estado", map[string]any{"estado": "Verificado"})

	ciudadano := newTestClient(t)
	ciudadano.login()
	ciudadano.expect(http.StatusForbidden, http.MethodPatch, "/v1/reportes/"+creado.Id.String()+"/estado", map[string]any{"estado": "Resuelto"})

	// Cualquier rol que no sea ciudadano puede cambiarlo, no solo admin.
	rescatista := newTestClient(t)
	rescatista.loginComo("rescatista")
	rec = rescatista.expect(http.StatusOK, http.MethodPatch, "/v1/reportes/"+creado.Id.String()+"/estado", map[string]any{"estado": "Resuelto"})
	if cambiado := decode[httpapi.Reporte](t, rec); cambiado.EstadoActual != httpapi.Resuelto {
		t.Errorf("estado_actual = %q, quería %q", cambiado.EstadoActual, httpapi.Resuelto)
	}

	// Resuelto es final: ni un admin lo reabre.
	admin.expect(http.StatusConflict, http.MethodPatch, "/v1/reportes/"+creado.Id.String()+"/estado", map[string]any{"estado": "Pendiente"})
	admin.expect(http.StatusBadRequest, http.MethodPatch, "/v1/reportes/"+creado.Id.String()+"/estado", map[string]any{"estado": "Arreglado"})
}

func TestListarReportes(t *testing.T) {
	c := newTestClient(t)
	c.login()
	creado := c.crearReporte()

	contiene := func(rs []httpapi.ReporteResumen) bool {
		return slices.ContainsFunc(rs, func(r httpapi.ReporteResumen) bool { return r.Id == creado.Id })
	}

	t.Run("sin filtro", func(t *testing.T) {
		tc := *c
		tc.t = t
		rec := tc.expect(http.StatusOK, http.MethodGet, "/v1/reportes", nil)
		if !contiene(decode[[]httpapi.ReporteResumen](t, rec)) {
			t.Errorf("el listado no incluye el reporte %v", creado.Id)
		}
	})

	t.Run("área de Tijuana", func(t *testing.T) {
		tc := *c
		tc.t = t
		rec := tc.expect(http.StatusOK, http.MethodGet, "/v1/reportes?min_lat=32.4&max_lat=32.6&min_lng=-117.2&max_lng=-116.8", nil)
		if !contiene(decode[[]httpapi.ReporteResumen](t, rec)) {
			t.Errorf("el listado del área no incluye el reporte %v", creado.Id)
		}
	})

	t.Run("área fuera de Tijuana", func(t *testing.T) {
		tc := *c
		tc.t = t
		rec := tc.expect(http.StatusOK, http.MethodGet, "/v1/reportes?min_lat=10&max_lat=11&min_lng=10&max_lng=11", nil)
		if contiene(decode[[]httpapi.ReporteResumen](t, rec)) {
			t.Errorf("el listado de otra área incluye el reporte %v", creado.Id)
		}
	})
}

func TestListarReportesCercanos(t *testing.T) {
	c := newTestClient(t)
	c.login()
	// crearReporte lo pone en (32.5149, -117.0382), el centro de cada búsqueda.
	creado := c.crearReporte()
	const base = "/v1/reportes/cercanos?lat=32.5149&lng=-117.0382"

	// Otros tests crean reportes en el mismo punto, así que se busca el propio
	// en vez de asumir que es el único o el primero.
	buscar := func(rs []httpapi.ReporteCercano) (httpapi.ReporteCercano, bool) {
		i := slices.IndexFunc(rs, func(r httpapi.ReporteCercano) bool { return r.Id == creado.Id })
		if i < 0 {
			return httpapi.ReporteCercano{}, false
		}
		return rs[i], true
	}
	listar := func(t *testing.T, query string) []httpapi.ReporteCercano {
		tc := *c
		tc.t = t
		return decode[[]httpapi.ReporteCercano](t, tc.expect(http.StatusOK, http.MethodGet, base+query, nil))
	}

	t.Run("dentro del radio", func(t *testing.T) {
		rs := listar(t, "&radio=2000")
		r, ok := buscar(rs)
		if !ok {
			t.Fatalf("el listado no incluye el reporte %v", creado.Id)
		}
		if r.DistanciaM > 1 {
			t.Errorf("distancia_m = %v, quería ~0 (el reporte está en el centro)", r.DistanciaM)
		}
		if !slices.IsSortedFunc(rs, func(a, b httpapi.ReporteCercano) int { return cmp.Compare(a.DistanciaM, b.DistanciaM) }) {
			t.Errorf("el listado no está ordenado por distancia")
		}
	})

	t.Run("fuera del radio", func(t *testing.T) {
		// Ensenada, a ~90 km.
		tc := *c
		tc.t = t
		rec := tc.expect(http.StatusOK, http.MethodGet, "/v1/reportes/cercanos?lat=31.8667&lng=-116.5964&radio=100", nil)
		if _, ok := buscar(decode[[]httpapi.ReporteCercano](t, rec)); ok {
			t.Errorf("el listado de Ensenada incluye el reporte %v", creado.Id)
		}
	})

	t.Run("filtro por incidente", func(t *testing.T) {
		if _, ok := buscar(listar(t, fmt.Sprintf("&radio=2000&incidente_id=%d&incidente_id=4", incidenteSocavon))); !ok {
			t.Errorf("filtrando por su incidente, el listado no incluye el reporte %v", creado.Id)
		}
		if _, ok := buscar(listar(t, "&radio=2000&incidente_id=4")); ok {
			t.Errorf("filtrando por otro incidente, el listado incluye el reporte %v", creado.Id)
		}
	})

	t.Run("filtro por estado", func(t *testing.T) {
		// Un reporte nuevo queda en Pendiente.
		if _, ok := buscar(listar(t, "&radio=2000&estado=Pendiente&estado=Probable")); !ok {
			t.Errorf("filtrando por Pendiente, el listado no incluye el reporte %v", creado.Id)
		}
		if _, ok := buscar(listar(t, "&radio=2000&estado=Verificado")); ok {
			t.Errorf("filtrando por Verificado, el listado incluye el reporte %v", creado.Id)
		}
	})

	t.Run("filtro por fecha", func(t *testing.T) {
		if _, ok := buscar(listar(t, "&radio=2000&desde=2000-01-01T00:00:00Z")); !ok {
			t.Errorf("con desde en el pasado, el listado no incluye el reporte %v", creado.Id)
		}
		if _, ok := buscar(listar(t, "&radio=2000&desde=2999-01-01T00:00:00Z")); ok {
			t.Errorf("con desde en el futuro, el listado incluye el reporte %v", creado.Id)
		}
	})

	t.Run("límite", func(t *testing.T) {
		if rs := listar(t, "&radio=50000&limite=1"); len(rs) > 1 {
			t.Errorf("con limite=1 regresó %d reportes", len(rs))
		}
	})
}

func TestListarMisReportes(t *testing.T) {
	c := newTestClient(t)
	c.login()
	primero := c.crearReporte()
	segundo := c.crearReporte()

	// Un reporte de otro usuario no debe aparecer.
	otro := *c
	otro.login()
	ajeno := otro.crearReporte()

	listar := func(t *testing.T, query string) []httpapi.ReporteResumen {
		tc := *c
		tc.t = t
		return decode[[]httpapi.ReporteResumen](t, tc.expect(http.StatusOK, http.MethodGet, "/v1/reportes/me"+query, nil))
	}

	t.Run("solo los propios, del más reciente al más antiguo", func(t *testing.T) {
		rs := listar(t, "")
		ids := make([]uuid.UUID, 0, len(rs))
		for _, r := range rs {
			ids = append(ids, r.Id)
		}
		if !slices.Equal(ids, []uuid.UUID{segundo.Id, primero.Id}) {
			t.Errorf("ids = %v, quería [%v %v] (sin el ajeno %v)", ids, segundo.Id, primero.Id, ajeno.Id)
		}
	})

	t.Run("con límite", func(t *testing.T) {
		if rs := listar(t, "?limite=1"); len(rs) != 1 || rs[0].Id != segundo.Id {
			t.Errorf("con limite=1 regresó %+v, quería solo %v", rs, segundo.Id)
		}
	})

	t.Run("usuario sin reportes", func(t *testing.T) {
		nuevo := *c
		nuevo.t = t
		nuevo.login()
		rec := nuevo.expect(http.StatusOK, http.MethodGet, "/v1/reportes/me", nil)
		if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
			t.Errorf("body = %s, quería []", body)
		}
	})
}

func TestComentarReporte(t *testing.T) {
	t.Run("ciudadano", func(t *testing.T) {
		c := newTestClient(t)
		auth := c.login()
		reporte := c.crearReporte()

		rec := c.expect(http.StatusCreated, http.MethodPost, "/v1/reportes/"+reporte.Id.String()+"/comentarios", map[string]any{
			"comentario": "Sigue ahí el socavón",
		})
		comentario := decode[httpapi.Comentario](t, rec)

		if comentario.Comentario != "Sigue ahí el socavón" {
			t.Errorf("comentario = %q", comentario.Comentario)
		}
		if comentario.ReporteId != reporte.Id {
			t.Errorf("reporte_id = %v, quería %v", comentario.ReporteId, reporte.Id)
		}
		if comentario.UserId != auth.User.Id {
			t.Errorf("user_id = %v, quería %v", comentario.UserId, auth.User.Id)
		}
		if *comentario.Username != auth.User.Username {
			t.Errorf("username = %q, quería %q", *comentario.Username, auth.User.Username)
		}
		if *comentario.RolName != "ciudadano" {
			t.Errorf("rol_name = %q, quería %q", *comentario.RolName, "ciudadano")
		}
	})

	// Con un rol distinto al default se comprueba que rol_name sale del JOIN
	// con roles y no de un valor fijo.
	t.Run("rescatista", func(t *testing.T) {
		c := newTestClient(t)
		c.loginComo("rescatista")
		reporte := c.crearReporte()

		rec := c.expect(http.StatusCreated, http.MethodPost, "/v1/reportes/"+reporte.Id.String()+"/comentarios", map[string]any{
			"comentario": "Ya vamos en camino",
		})
		comentario := decode[httpapi.Comentario](t, rec)

		if *comentario.RolName != "rescatista" {
			t.Errorf("rol_name = %q, quería %q", *comentario.RolName, "rescatista")
		}

		// El detalle del reporte lista los comentarios con ListComentariosByReporteId,
		// que también debe traer el autor.
		rec = c.expect(http.StatusOK, http.MethodGet, "/v1/reportes/"+reporte.Id.String(), nil)
		obtenido := decode[httpapi.Reporte](t, rec)
		if len(obtenido.Comentarios) != 1 {
			t.Fatalf("comentarios = %d, quería 1", len(obtenido.Comentarios))
		}
		listado := obtenido.Comentarios[0]
		if listado.Username == nil || *listado.Username != *comentario.Username {
			t.Errorf("username listado = %v, quería %q", listado.Username, *comentario.Username)
		}
		if listado.RolName == nil || *listado.RolName != "rescatista" {
			t.Errorf("rol_name listado = %v, quería %q", listado.RolName, "rescatista")
		}
	})
}

// Cada persona suma una sola confirmación por reporte, sin importar cuántas
// veces la mande ni por cuál de las dos rutas; quien lo creó no se suma.
func TestConfirmarReporteCuentaUnaVezPorPersona(t *testing.T) {
	c := newTestClient(t)
	c.login()
	reporte := c.crearReporte()
	ruta := "/v1/reportes/" + reporte.Id.String()

	avistar := func(quien string, want int) {
		t.Helper()
		rec := c.expect(http.StatusOK, http.MethodPatch, ruta+"/avistamientos", nil)
		if got := decode[httpapi.Reporte](t, rec).Avistamientos; got != want {
			t.Fatalf("%s: avistamientos = %d, quería %d", quien, got, want)
		}
	}

	avistar("quien lo creó", 0)
	c.expect(http.StatusConflict, http.MethodPost, ruta+"/confirmar-duplicado", nil)
	avistar("quien lo creó, tras el 409", 0)

	// La app manda las dos peticiones seguidas: suman una entre ambas.
	c.login()
	c.expect(http.StatusCreated, http.MethodPost, ruta+"/confirmar-duplicado", nil)
	avistar("segunda persona", 1)
	c.expect(http.StatusConflict, http.MethodPost, ruta+"/confirmar-duplicado", nil)
	avistar("segunda persona repite", 1)

	c.login()
	avistar("tercera persona", 2)
	avistar("tercera persona repite", 2)
}

// Quien confirma un reporte ajeno puede adjuntarle una foto, como hace la app
// al responder "Sí, es el mismo"; sin confirmarlo, no.
func TestConfirmarReportePermiteSubirFoto(t *testing.T) {
	c := newTestClient(t)
	c.login()
	id := c.crearReporte().Id.String()

	for _, confirmar := range []struct {
		metodo, ruta string
		status       int
	}{
		{http.MethodPost, "/confirmar-duplicado", http.StatusCreated},
		{http.MethodPatch, "/avistamientos", http.StatusOK},
	} {
		c.login()
		for _, paso := range []struct {
			cuando string
			want   int
		}{
			{"antes de confirmar", http.StatusForbidden},
			{"después de confirmar", http.StatusCreated},
			{"segunda foto", http.StatusConflict},
		} {
			if paso.want == http.StatusCreated {
				c.expect(confirmar.status, confirmar.metodo, "/v1/reportes/"+id+confirmar.ruta, nil)
			}
			if rec := c.subir(id, "file", jpegRuidoso(t, 64, 64)); rec.Code != paso.want {
				t.Fatalf("%s, %s: status = %d, quería %d; body: %s", confirmar.ruta, paso.cuando, rec.Code, paso.want, rec.Body)
			}
		}
	}
}

// Dos toques a la vez de la misma persona no suman dos: lo decide el UNIQUE de
// la base y no una lectura previa.
func TestConfirmarReporteALaVez(t *testing.T) {
	c := newTestClient(t)
	c.login()
	id := c.crearReporte().Id
	pool := testPool(t)

	var personas []uuid.UUID
	for range 3 {
		c.login()
		me := decode[httpapi.Usuario](t, c.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil))
		personas = append(personas, me.Id)
	}

	// Todas esperan a salida para que se crucen de verdad.
	salida := make(chan struct{})
	var wg sync.WaitGroup
	for i := range 30 {
		wg.Go(func() {
			<-salida
			if _, err := sqlc.New(pool).ConfirmarReportePorUsuario(t.Context(), sqlc.ConfirmarReportePorUsuarioParams{
				UserID: personas[i%len(personas)], ReporteID: id,
			}); err != nil {
				t.Errorf("confirmando: %v", err)
			}
		})
	}
	close(salida)
	wg.Wait()

	rec := c.expect(http.StatusOK, http.MethodGet, "/v1/reportes/"+id.String(), nil)
	if got := decode[httpapi.Reporte](t, rec).Avistamientos; got != len(personas) {
		t.Errorf("avistamientos = %d, quería %d", got, len(personas))
	}
}

// nombreIncidente devuelve un nombre único por llamada: incidentes.nombre es
// UNIQUE y la base se comparte entre tests y corridas.
func nombreIncidente() string {
	return "test-" + uuid.NewString()
}

func TestBuscarUsuarioPorCorreo(t *testing.T) {
	// Con email: sin él, el wrapper generado responde 400 antes de la auth.
	const ruta = "/v1/users/buscar?email=nadie@example.com"

	t.Run("sin token", func(t *testing.T) {
		c := newTestClient(t)
		c.expect(http.StatusUnauthorized, http.MethodGet, ruta, nil)
	})

	t.Run("ciudadano", func(t *testing.T) {
		c := newTestClient(t)
		c.login()
		c.expect(http.StatusForbidden, http.MethodGet, ruta, nil)
	})

	admin := newTestClient(t)
	admin.loginComo("admin")

	t.Run("sin email", func(t *testing.T) {
		admin.expect(http.StatusBadRequest, http.MethodGet, "/v1/users/buscar", nil)
	})

	t.Run("email inválido", func(t *testing.T) {
		admin.expect(http.StatusBadRequest, http.MethodGet, "/v1/users/buscar?email=foo", nil)
	})

	t.Run("sin usuario", func(t *testing.T) {
		admin.expect(http.StatusNotFound, http.MethodGet, ruta, nil)
	})

	t.Run("encontrado sin importar mayúsculas", func(t *testing.T) {
		auth := newTestClient(t).login()

		email := strings.ToUpper(string(auth.User.Email))
		rec := admin.expect(http.StatusOK, http.MethodGet, "/v1/users/buscar?email="+url.QueryEscape(email), nil)
		got := decode[httpapi.UsuarioCorreo](t, rec)

		if got.Id != auth.User.Id {
			t.Errorf("id = %v, quería %v", got.Id, auth.User.Id)
		}
		if got.Username != auth.User.Username {
			t.Errorf("username = %q, quería %q", got.Username, auth.User.Username)
		}
		if got.Email != auth.User.Email {
			t.Errorf("email = %q, quería %q", got.Email, auth.User.Email)
		}
	})
}

func TestCrearIncidentePermisos(t *testing.T) {
	t.Run("sin token", func(t *testing.T) {
		c := newTestClient(t)
		c.expect(http.StatusUnauthorized, http.MethodPost, "/v1/incidentes", map[string]any{"nombre": nombreIncidente()})
	})

	t.Run("ciudadano", func(t *testing.T) {
		c := newTestClient(t)
		c.login()
		c.expect(http.StatusForbidden, http.MethodPost, "/v1/incidentes", map[string]any{"nombre": nombreIncidente()})
	})

	t.Run("admin", func(t *testing.T) {
		c := newTestClient(t)
		c.loginComo("admin")
		c.expect(http.StatusCreated, http.MethodPost, "/v1/incidentes", map[string]any{"nombre": nombreIncidente()})
	})
}

func TestCrearIncidente(t *testing.T) {
	c := newTestClient(t)
	c.loginComo("admin")

	t.Run("con tags", func(t *testing.T) {
		tc := *c
		tc.t = t
		nombre := nombreIncidente()

		rec := tc.expect(http.StatusCreated, http.MethodPost, "/v1/incidentes", map[string]any{
			"nombre":        nombre,
			"color":         "#EF6C33",
			"esta_activo":   false,
			"tiempo_limite": 7,
			"radio":         25.5,
			"tags": []map[string]any{
				{"nombre": "profundo", "peso": 3},
				{"nombre": "ancho"},
				{"nombre": "con agua"},
			},
		})
		inc := decode[httpapi.Incidente](t, rec)

		if inc.Id == 0 || inc.Nombre != nombre || inc.Color != "#EF6C33" || inc.EstaActivo {
			t.Errorf("incidente = %+v, quería nombre=%q color=#EF6C33 esta_activo=false", inc, nombre)
		}
		if inc.TiempoLimite == nil || *inc.TiempoLimite != 7 || inc.Radio == nil || *inc.Radio != 25.5 {
			t.Errorf("tiempo_limite/radio = %v/%v, quería 7/25.5", inc.TiempoLimite, inc.Radio)
		}

		want := []struct {
			nombre string
			peso   int
		}{{"profundo", 3}, {"ancho", 1}, {"con agua", 1}}
		if len(inc.Tags) != len(want) {
			t.Fatalf("tags = %+v, quería %d", inc.Tags, len(want))
		}
		for i, w := range want {
			got := inc.Tags[i]
			if got.Id == 0 || got.Nombre != w.nombre || got.Peso != w.peso {
				t.Errorf("tags[%d] = %+v, quería nombre=%q peso=%d y un id", i, got, w.nombre, w.peso)
			}
		}
	})

	t.Run("valores por defecto", func(t *testing.T) {
		tc := *c
		tc.t = t

		rec := tc.expect(http.StatusCreated, http.MethodPost, "/v1/incidentes", map[string]any{"nombre": nombreIncidente()})
		inc := decode[httpapi.Incidente](t, rec)

		if inc.Color != "#757575" || !inc.EstaActivo || inc.TiempoLimite != nil || inc.Radio != nil {
			t.Errorf("incidente = %+v, quería color=#757575 esta_activo=true y tiempo_limite/radio nulos", inc)
		}
		// El contrato pide un arreglo: null rompería a los clientes generados.
		if inc.Tags == nil || len(inc.Tags) != 0 {
			t.Errorf("tags = %#v, quería [] (no null)", inc.Tags)
		}
	})

	t.Run("nombre repetido", func(t *testing.T) {
		tc := *c
		tc.t = t
		body := map[string]any{"nombre": nombreIncidente()}

		tc.expect(http.StatusCreated, http.MethodPost, "/v1/incidentes", body)
		tc.expect(http.StatusConflict, http.MethodPost, "/v1/incidentes", body)
	})

	t.Run("nombre de un incidente sembrado", func(t *testing.T) {
		tc := *c
		tc.t = t
		tc.expect(http.StatusConflict, http.MethodPost, "/v1/incidentes", map[string]any{"nombre": "socavon"})
	})

	invalidos := []struct {
		name string
		body map[string]any
	}{
		{name: "nombre vacío", body: map[string]any{"nombre": "  "}},
		{name: "color inválido", body: map[string]any{"color": "red"}},
		{name: "tiempo_limite negativo", body: map[string]any{"tiempo_limite": -1}},
		{name: "radio negativo", body: map[string]any{"radio": -2.5}},
		{name: "peso 0", body: map[string]any{"tags": []map[string]any{{"nombre": "luz", "peso": 0}}}},
		{name: "tags repetidos", body: map[string]any{"tags": []map[string]any{{"nombre": "luz"}, {"nombre": "Luz"}}}},
	}
	for _, tt := range invalidos {
		t.Run(tt.name, func(t *testing.T) {
			tc := *c
			tc.t = t
			nombre := nombreIncidente()

			body := map[string]any{"nombre": nombre}
			for k, v := range tt.body {
				body[k] = v
			}
			tc.expect(http.StatusBadRequest, http.MethodPost, "/v1/incidentes", body)

			// Nada quedó creado: el mismo nombre, ya válido, se puede usar.
			if _, ok := tt.body["nombre"]; !ok {
				tc.expect(http.StatusCreated, http.MethodPost, "/v1/incidentes", map[string]any{"nombre": nombre})
			}
		})
	}
}

// TestCreateIncidenteConTagsRollback prueba la transacción del store
// directamente: el servicio ya rechaza los tags repetidos, así que por la API
// no hay forma de que falle un tag después de insertar el incidente.
func TestCreateIncidenteConTagsRollback(t *testing.T) {
	pool := testPool(t)
	store := usuario.NewStore(pool)
	incidentes := incidente.NewStore(pool)
	nombre := nombreIncidente()

	_, err := incidentes.CreateIncidenteConTags(t.Context(), incidente.CreateTxParams{
		Incidente: sqlc.CreateIncidenteParams{Icono: "generico", Nombre: nombre, Color: "#757575", EstaActivo: true},
		Tags:      []sqlc.CreateTagParams{{Nombre: "luz", Peso: 1}, {Nombre: "luz", Peso: 1}},
		ActorID:   crearActor(t, store),
	})
	if !db.IsUniqueViolation(err) {
		t.Fatalf("CreateIncidenteConTags() error = %v, quería un UNIQUE roto por el tag repetido", err)
	}

	var n int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM incidentes WHERE nombre = $1", nombre).Scan(&n); err != nil {
		t.Fatalf("contando incidentes: %v", err)
	}
	if n != 0 {
		t.Errorf("quedaron %d incidentes %q tras el rollback, quería 0", n, nombre)
	}
}

// crearIncidente crea un incidente con el cliente (que debe ser admin) y lo
// devuelve.
func (c *testClient) crearIncidente(body map[string]any) httpapi.Incidente {
	c.t.Helper()

	rec := c.expect(http.StatusCreated, http.MethodPost, "/v1/incidentes", body)
	return decode[httpapi.Incidente](c.t, rec)
}

// nombresDeTags devuelve los nombres de los tags, en orden.
func nombresDeTags(tags []httpapi.TagCatalogo) []string {
	nombres := make([]string, 0, len(tags))
	for _, t := range tags {
		nombres = append(nombres, t.Nombre)
	}
	return nombres
}

func TestListarIncidentes(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	activo := admin.crearIncidente(map[string]any{
		"nombre": nombreIncidente(),
		"tags":   []map[string]any{{"nombre": "profundo"}, {"nombre": "ancho"}},
	})
	inactivo := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "esta_activo": false})

	// Listar no es solo para admins: cualquier usuario autenticado puede.
	c := newTestClient(t)
	c.login()

	buscar := func(is []httpapi.Incidente, id int) (httpapi.Incidente, bool) {
		i := slices.IndexFunc(is, func(i httpapi.Incidente) bool { return i.Id == id })
		if i < 0 {
			return httpapi.Incidente{}, false
		}
		return is[i], true
	}

	t.Run("solo activos", func(t *testing.T) {
		tc := *c
		tc.t = t
		is := decode[[]httpapi.Incidente](t, tc.expect(http.StatusOK, http.MethodGet, "/v1/incidentes", nil))

		got, ok := buscar(is, activo.Id)
		if !ok {
			t.Fatalf("el listado no incluye el incidente activo %d", activo.Id)
		}
		if !slices.Equal(nombresDeTags(got.Tags), []string{"profundo", "ancho"}) {
			t.Errorf("tags = %v, quería [profundo ancho]", nombresDeTags(got.Tags))
		}
		if _, ok := buscar(is, inactivo.Id); ok {
			t.Errorf("el listado incluye el incidente inactivo %d", inactivo.Id)
		}
		if _, ok := buscar(is, incidenteSocavon); !ok {
			t.Errorf("el listado no incluye los incidentes sembrados")
		}
		for _, i := range is {
			if i.Tags == nil {
				t.Errorf("incidente %d: tags = null, quería []", i.Id)
			}
		}
	})

	t.Run("incluir inactivos", func(t *testing.T) {
		tc := *c
		tc.t = t
		is := decode[[]httpapi.Incidente](t, tc.expect(http.StatusOK, http.MethodGet, "/v1/incidentes?incluir_inactivos=true", nil))

		if _, ok := buscar(is, inactivo.Id); !ok {
			t.Errorf("el listado no incluye el incidente inactivo %d", inactivo.Id)
		}
	})

	t.Run("sin token", func(t *testing.T) {
		tc := *c
		tc.t = t
		tc.token = ""
		tc.expect(http.StatusUnauthorized, http.MethodGet, "/v1/incidentes", nil)
	})
}

func TestObtenerIncidente(t *testing.T) {
	c := newTestClient(t)
	c.loginComo("admin")
	creado := c.crearIncidente(map[string]any{
		"nombre":      nombreIncidente(),
		"esta_activo": false,
		"tags":        []map[string]any{{"nombre": "profundo", "peso": 2}},
	})

	t.Run("existente, aunque esté inactivo", func(t *testing.T) {
		tc := *c
		tc.t = t
		got := decode[httpapi.Incidente](t, tc.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/v1/incidentes/%d", creado.Id), nil))

		if got.Id != creado.Id || got.Nombre != creado.Nombre || got.EstaActivo {
			t.Errorf("incidente = %+v, quería id=%d nombre=%q inactivo", got, creado.Id, creado.Nombre)
		}
		if len(got.Tags) != 1 || got.Tags[0].Nombre != "profundo" || got.Tags[0].Peso != 2 {
			t.Errorf("tags = %+v, quería [profundo (peso 2)]", got.Tags)
		}
		// Sin etiqueta en la petición, se usa el nombre.
		if got.Etiqueta != creado.Nombre {
			t.Errorf("etiqueta = %q, quería %q", got.Etiqueta, creado.Nombre)
		}
	})

	t.Run("del baseline, con su etiqueta", func(t *testing.T) {
		tc := *c
		tc.t = t
		got := decode[httpapi.Incidente](t, tc.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/v1/incidentes/%d", incidenteSocavon), nil))
		if got.Nombre != "socavon" || got.Etiqueta != "Socavón" {
			t.Errorf("incidente = nombre %q etiqueta %q, quería socavon/Socavón", got.Nombre, got.Etiqueta)
		}
	})

	t.Run("inexistente", func(t *testing.T) {
		tc := *c
		tc.t = t
		tc.expect(http.StatusNotFound, http.MethodGet, "/v1/incidentes/999999", nil)
	})

	t.Run("id que no es número", func(t *testing.T) {
		tc := *c
		tc.t = t
		tc.expect(http.StatusBadRequest, http.MethodGet, "/v1/incidentes/abc", nil)
	})
}

func TestAgregarTags(t *testing.T) {
	c := newTestClient(t)
	c.loginComo("admin")

	t.Run("agrega y los devuelve en orden", func(t *testing.T) {
		tc := *c
		tc.t = t
		inc := tc.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{{"nombre": "profundo"}}})
		path := fmt.Sprintf("/v1/incidentes/%d/tags", inc.Id)

		rec := tc.expect(http.StatusCreated, http.MethodPost, path, []map[string]any{
			{"nombre": "ancho"}, {"nombre": "con agua", "peso": 3},
		})
		tags := decode[[]httpapi.TagCatalogo](t, rec)
		if len(tags) != 2 || tags[0].Id == 0 || tags[0].Nombre != "ancho" || tags[0].Peso != 1 || tags[1].Peso != 3 {
			t.Errorf("tags = %+v, quería [ancho (peso 1), con agua (peso 3)] con ids", tags)
		}

		got := decode[httpapi.Incidente](t, tc.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/v1/incidentes/%d", inc.Id), nil))
		if !slices.Equal(nombresDeTags(got.Tags), []string{"profundo", "ancho", "con agua"}) {
			t.Errorf("tags del incidente = %v, quería [profundo ancho con agua]", nombresDeTags(got.Tags))
		}
	})

	t.Run("todo o nada", func(t *testing.T) {
		tc := *c
		tc.t = t
		inc := tc.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{{"nombre": "profundo"}}})
		path := fmt.Sprintf("/v1/incidentes/%d/tags", inc.Id)

		// "nuevo" es válido, pero "PROFUNDO" ya existe: no se crea ninguno.
		tc.expect(http.StatusConflict, http.MethodPost, path, []map[string]any{{"nombre": "nuevo"}, {"nombre": "PROFUNDO"}})

		got := decode[httpapi.Incidente](t, tc.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/v1/incidentes/%d", inc.Id), nil))
		if !slices.Equal(nombresDeTags(got.Tags), []string{"profundo"}) {
			t.Errorf("tags del incidente = %v, quería [profundo]", nombresDeTags(got.Tags))
		}
	})

	inc := c.crearIncidente(map[string]any{"nombre": nombreIncidente()})
	path := fmt.Sprintf("/v1/incidentes/%d/tags", inc.Id)

	errores := []struct {
		name string
		path string
		body any
		want int
	}{
		{name: "sin tags", path: path, body: []map[string]any{}, want: http.StatusBadRequest},
		{name: "repetidos en la petición", path: path, body: []map[string]any{{"nombre": "a"}, {"nombre": "A"}}, want: http.StatusBadRequest},
		{name: "peso 0", path: path, body: []map[string]any{{"nombre": "a", "peso": 0}}, want: http.StatusBadRequest},
		{name: "incidente inexistente", path: "/v1/incidentes/999999/tags", body: []map[string]any{{"nombre": "a"}}, want: http.StatusNotFound},
	}
	for _, tt := range errores {
		t.Run(tt.name, func(t *testing.T) {
			tc := *c
			tc.t = t
			tc.expect(tt.want, http.MethodPost, tt.path, tt.body)
		})
	}

	t.Run("ciudadano", func(t *testing.T) {
		ciudadano := newTestClient(t)
		ciudadano.login()
		ciudadano.expect(http.StatusForbidden, http.MethodPost, path, []map[string]any{{"nombre": "a"}})
	})
}

// TestCreateTags prueba la transacción y los errores del store directamente:
// por la API, el servicio rechaza antes los repetidos y los incidentes que no
// existen, así que solo llegan a la base en una carrera.
func TestCreateTags(t *testing.T) {
	pool := testPool(t)
	store := usuario.NewStore(pool)
	incidentes := incidente.NewStore(pool)
	actorID := crearActor(t, store)

	t.Run("rollback si uno falla", func(t *testing.T) {
		d, err := incidentes.CreateIncidenteConTags(t.Context(), incidente.CreateTxParams{
			Incidente: sqlc.CreateIncidenteParams{Icono: "generico", Nombre: nombreIncidente(), Color: "#757575", EstaActivo: true},
			ActorID:   actorID,
		})
		if err != nil {
			t.Fatalf("CreateIncidenteConTags() error = %v", err)
		}
		id := d.Incidente.ID

		_, err = incidentes.CreateTags(t.Context(), incidente.CreateTagsTxParams{
			IncidenteID: id,
			Tags:        []sqlc.CreateTagParams{{Nombre: "nuevo", Peso: 1}, {Nombre: "nuevo", Peso: 1}},
			ActorID:     actorID,
		})
		if !db.IsUniqueViolation(err) {
			t.Fatalf("CreateTags() error = %v, quería un UNIQUE roto por el tag repetido", err)
		}

		var n int
		if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM tags WHERE incidente_id = $1", id).Scan(&n); err != nil {
			t.Fatalf("contando tags: %v", err)
		}
		if n != 0 {
			t.Errorf("quedaron %d tags tras el rollback, quería 0", n)
		}
		if n := contarHistorial(t, "incidente.agregar_tags", "incidente", strconv.Itoa(id)); n != 0 {
			t.Errorf("quedaron %d eventos de historial tras el rollback, quería 0", n)
		}
	})

	// CreateTags bloquea primero el incidente, así que uno que no existe es
	// pgx.ErrNoRows (antes del INSERT); el servicio lo traduce a ErrNotFound.
	t.Run("incidente inexistente", func(t *testing.T) {
		_, err := incidentes.CreateTags(t.Context(), incidente.CreateTagsTxParams{
			IncidenteID: 999999,
			Tags:        []sqlc.CreateTagParams{{Nombre: "a", Peso: 1}},
			ActorID:     actorID,
		})
		if !db.IsNotFound(err) {
			t.Fatalf("CreateTags() error = %v, quería pgx.ErrNoRows", err)
		}
	})

	// Con el incidente bloqueado, CreateTags vuelve a revisar los nombres sin
	// importar mayúsculas: el UNIQUE de la base sí las distingue.
	t.Run("nombre repetido con otras mayúsculas", func(t *testing.T) {
		d, err := incidentes.CreateIncidenteConTags(t.Context(), incidente.CreateTxParams{
			Incidente: sqlc.CreateIncidenteParams{Icono: "generico", Nombre: nombreIncidente(), Color: "#757575", EstaActivo: true},
			Tags:      []sqlc.CreateTagParams{{Nombre: "Profundo", Peso: 1}},
			ActorID:   actorID,
		})
		if err != nil {
			t.Fatalf("CreateIncidenteConTags() error = %v", err)
		}
		_, err = incidentes.CreateTags(t.Context(), incidente.CreateTagsTxParams{
			IncidenteID: d.Incidente.ID,
			Tags:        []sqlc.CreateTagParams{{Nombre: "profundo", Peso: 1}},
			ActorID:     actorID,
		})
		if !errors.Is(err, incidente.ErrTagNameTaken) {
			t.Fatalf("CreateTags() error = %v, quería %v", err, incidente.ErrTagNameTaken)
		}
	})
}

// conteosDeTags devuelve cuántas confirmaciones tiene cada tag del reporte,
// por nombre.
func conteosDeTags(tags []httpapi.Tag) map[string]int {
	conteos := make(map[string]int, len(tags))
	for _, t := range tags {
		conteos[t.Nombre] = t.Count
	}
	return conteos
}

func TestActualizarTagsReporte(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{
		{"nombre": "a"}, {"nombre": "b"}, {"nombre": "c"},
	}})
	otro := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{{"nombre": "x"}}})
	ids := map[string]int{}
	for _, tg := range append(inc.Tags, otro.Tags...) {
		ids[tg.Nombre] = tg.Id
	}

	uno := newTestClient(t)
	uno.loginComo("admin")
	rec := uno.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", map[string]any{
		"incidente_id": inc.Id, "latitude": 32.5149, "longitude": -117.0382,
	})
	reporteID := decode[httpapi.Reporte](t, rec).Id
	path := "/v1/reportes/" + reporteID.String() + "/tags"

	dos := newTestClient(t)
	dos.loginComo("admin")

	// actualizar manda los tags como c y revisa los conteos del reporte que
	// devuelve, que ya trae lo que recalculó el trigger.
	actualizar := func(c *testClient, nombres []string, want map[string]int) {
		t.Helper()
		tagIDs := []int{}
		for _, n := range nombres {
			tagIDs = append(tagIDs, ids[n])
		}
		rec := c.expect(http.StatusOK, http.MethodPut, path, map[string]any{"tag_ids": tagIDs})
		if got := conteosDeTags(decode[httpapi.Reporte](t, rec).Tags); !maps.Equal(got, want) {
			t.Fatalf("PUT %v: conteos = %v, quería %v", nombres, got, want)
		}
	}

	actualizar(uno, []string{"a", "b"}, map[string]int{"a": 1, "b": 1})
	actualizar(dos, []string{"b", "c"}, map[string]int{"a": 1, "b": 2, "c": 1})
	// Modificar: uno ya no confirma a; los de dos no se tocan.
	actualizar(uno, []string{"b"}, map[string]int{"b": 2, "c": 1})
	// Repetir la petición no cambia nada.
	actualizar(uno, []string{"b"}, map[string]int{"b": 2, "c": 1})
	// Una lista vacía quita todos los de ese usuario.
	actualizar(dos, []string{}, map[string]int{"b": 1})

	errores := []struct {
		name string
		path string
		body any
		want int
	}{
		{name: "tag de otro incidente", path: path, body: map[string]any{"tag_ids": []int{ids["b"], ids["x"]}}, want: http.StatusBadRequest},
		{name: "tag inexistente", path: path, body: map[string]any{"tag_ids": []int{999999}}, want: http.StatusBadRequest},
		{name: "tag fuera del rango de integer", path: path, body: map[string]any{"tag_ids": []int{math.MaxInt32 + 1}}, want: http.StatusBadRequest},
		{name: "sin tag_ids", path: path, body: map[string]any{}, want: http.StatusBadRequest},
		{name: "reporte inexistente", path: "/v1/reportes/" + uuid.NewString() + "/tags", body: map[string]any{"tag_ids": []int{ids["a"]}}, want: http.StatusNotFound},
	}
	for _, tt := range errores {
		t.Run(tt.name, func(t *testing.T) {
			tc := *uno
			tc.t = t
			tc.expect(tt.want, http.MethodPut, tt.path, tt.body)
		})
	}

	// Los errores no dejaron nada a medias.
	rec = uno.expect(http.StatusOK, http.MethodGet, "/v1/reportes/"+reporteID.String(), nil)
	if got := conteosDeTags(decode[httpapi.Reporte](t, rec).Tags); !maps.Equal(got, map[string]int{"b": 1}) {
		t.Errorf("conteos tras los errores = %v, quería map[b:1]", got)
	}

	t.Run("sin token", func(t *testing.T) {
		anonimo := newTestClient(t)
		anonimo.expect(http.StatusUnauthorized, http.MethodPut, path, map[string]any{"tag_ids": []int{ids["a"]}})
	})
}

// Sumar tags agrega los del usuario sin quitar los que ya había confirmado,
// que es la diferencia con el PUT.
func TestSumarTagsReporte(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{
		{"nombre": "a", "peso": 1}, {"nombre": "b", "peso": 10}, {"nombre": "c", "peso": 100},
	}})
	otro := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{{"nombre": "x"}}})
	ids := map[string]int{}
	for _, tg := range append(inc.Tags, otro.Tags...) {
		ids[tg.Nombre] = tg.Id
	}

	creador := newTestClient(t)
	creador.login()
	reporteID := decode[httpapi.Reporte](t, creador.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", map[string]any{
		"incidente_id": inc.Id, "latitude": 32.5149, "longitude": -117.0382,
	})).Id
	path := "/v1/reportes/" + reporteID.String() + "/tags"
	creador.expect(http.StatusOK, http.MethodPut, path, map[string]any{"tag_ids": []int{ids["a"], ids["b"]}})

	vecino := newTestClient(t)
	vecino.login()

	sumar := func(c *testClient, nombres []string, want map[string]int, wantScore int64) {
		t.Helper()
		tagIDs := []int{}
		for _, n := range nombres {
			tagIDs = append(tagIDs, ids[n])
		}
		rec := c.expect(http.StatusOK, http.MethodPost, path, map[string]any{"tag_ids": tagIDs})
		if got := conteosDeTags(decode[httpapi.Reporte](t, rec).Tags); !maps.Equal(got, want) {
			t.Fatalf("POST %v: conteos = %v, quería %v", nombres, got, want)
		}
		var score int64
		if err := testPool(t).QueryRow(t.Context(),
			`SELECT total_score FROM reportes_scores WHERE reporte_id = $1`, reporteID).Scan(&score); err != nil {
			t.Fatalf("leyendo el puntaje: %v", err)
		}
		if score != wantScore {
			t.Fatalf("POST %v: puntaje = %d, quería %d", nombres, score, wantScore)
		}
	}

	// Otro usuario confirma: suben los que coinciden y aparece el nuevo.
	sumar(vecino, []string{"b", "c"}, map[string]int{"a": 1, "b": 2, "c": 1}, 121)
	// Repetir no cuenta dos veces al mismo usuario.
	sumar(vecino, []string{"b", "c"}, map[string]int{"a": 1, "b": 2, "c": 1}, 121)
	// Quien ya tenía a y b confirma otra vez marcando solo c: conserva los suyos.
	sumar(creador, []string{"c"}, map[string]int{"a": 1, "b": 2, "c": 2}, 221)
	// A diferencia del PUT, una lista vacía no quita nada.
	sumar(creador, []string{}, map[string]int{"a": 1, "b": 2, "c": 2}, 221)

	// Solo quedan en el historial las tres peticiones que cambiaron algo.
	if n := contarHistorial(t, "reporte.actualizar_tags", "reporte", reporteID.String()); n != 3 {
		t.Errorf("eventos reporte.actualizar_tags = %d, quería 3", n)
	}

	errores := []struct {
		name string
		path string
		body any
		want int
	}{
		{name: "tag de otro incidente", path: path, body: map[string]any{"tag_ids": []int{ids["a"], ids["x"]}}, want: http.StatusBadRequest},
		{name: "sin tag_ids", path: path, body: map[string]any{}, want: http.StatusBadRequest},
		{name: "reporte inexistente", path: "/v1/reportes/" + uuid.NewString() + "/tags", body: map[string]any{"tag_ids": []int{ids["a"]}}, want: http.StatusNotFound},
	}
	for _, tt := range errores {
		t.Run(tt.name, func(t *testing.T) {
			tc := *vecino
			tc.t = t
			tc.expect(tt.want, http.MethodPost, tt.path, tt.body)
		})
	}
	// El 400 no dejó a medias el tag que sí era válido.
	sumar(vecino, []string{}, map[string]int{"a": 1, "b": 2, "c": 2}, 221)

	t.Run("sin token", func(t *testing.T) {
		anonimo := newTestClient(t)
		anonimo.expect(http.StatusUnauthorized, http.MethodPost, path, map[string]any{"tag_ids": []int{ids["a"]}})
	})
}

func TestEliminarReporte(t *testing.T) {
	creador := newTestClient(t)
	creador.login()
	reporte := creador.crearReporte()
	id := reporte.Id.String()
	creador.expect(http.StatusCreated, http.MethodPost, "/v1/reportes/"+id+"/comentarios", map[string]any{"comentario": "sigue ahí"})
	if rec := creador.subir(id, "file", jpegRuidoso(t, 64, 64)); rec.Code != http.StatusCreated {
		t.Fatalf("subiendo la foto: status = %d; body: %s", rec.Code, rec.Body)
	}

	// Un ciudadano no puede eliminar, ni siquiera el que lo creó.
	otro := newTestClient(t)
	otro.login()
	otro.expect(http.StatusForbidden, http.MethodDelete, "/v1/reportes/"+id, nil)
	creador.expect(http.StatusForbidden, http.MethodDelete, "/v1/reportes/"+id, nil)
	anonimo := newTestClient(t)
	anonimo.expect(http.StatusUnauthorized, http.MethodDelete, "/v1/reportes/"+id, nil)

	// Cualquier rol que no sea ciudadano puede, aunque no sea suyo.
	rescatista := newTestClient(t)
	rescatista.loginComo("rescatista")
	rescatista.expect(http.StatusNoContent, http.MethodDelete, "/v1/reportes/"+id, nil)

	// Se fue el reporte con todo lo que dependía de él, y su foto se borró de
	// multimedia.
	creador.expect(http.StatusNotFound, http.MethodGet, "/v1/reportes/"+id, nil)
	rescatista.expect(http.StatusNotFound, http.MethodDelete, "/v1/reportes/"+id, nil)
	var hijos int
	err := testPool(t).QueryRow(t.Context(), `SELECT
		(SELECT count(*) FROM comentarios WHERE reporte_id = $1) +
		(SELECT count(*) FROM multimedia WHERE reporte_id = $1) +
		(SELECT count(*) FROM location WHERE reporte_id = $1) +
		(SELECT count(*) FROM users_reports WHERE reporte_id = $1)`, reporte.Id).Scan(&hijos)
	if err != nil {
		t.Fatalf("contando filas hijas: %v", err)
	}
	if hijos != 0 {
		t.Errorf("quedaron %d filas que dependían del reporte, quería 0", hijos)
	}
	wantPath := "reportes/" + id + "/falso1.jpg"
	// Cada cliente tiene su multimedia falso: el borrado lo ve el de quien eliminó.
	if !slices.Equal(rescatista.multimedia.borrados, []string{wantPath}) {
		t.Errorf("archivos borrados = %v, quería [%s]", rescatista.multimedia.borrados, wantPath)
	}
	if n := contarHistorial(t, "reporte.eliminar", "reporte", id); n != 1 {
		t.Errorf("eventos reporte.eliminar = %d, quería 1", n)
	}

	t.Run("un gestor borra el de otro", func(t *testing.T) {
		ajeno := newTestClient(t)
		ajeno.login()
		r := ajeno.crearReporte()
		admin := newTestClient(t)
		admin.loginComo("admin")
		admin.expect(http.StatusNoContent, http.MethodDelete, "/v1/reportes/"+r.Id.String(), nil)
	})
}

// Dos PUT simultáneos del mismo usuario deben quedar como si hubieran
// corrido uno tras otro: al final está el conjunto de uno de los dos, nunca
// una mezcla ni nada.
func TestActualizarTagsReporte_Concurrente(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{
		{"nombre": "a"}, {"nombre": "b"}, {"nombre": "c"},
	}})
	ids := map[string]int{}
	for _, tg := range inc.Tags {
		ids[tg.Nombre] = tg.Id
	}

	c := newTestClient(t)
	c.loginComo("admin")
	me := decode[httpapi.UsuarioMeResponse](t, c.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil))
	rec := c.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", map[string]any{
		"incidente_id": inc.Id, "latitude": 32.5149, "longitude": -117.0382,
	})
	reporteID := decode[httpapi.Reporte](t, rec).Id
	path := "/v1/reportes/" + reporteID.String() + "/tags"

	uno := []int{ids["a"]}
	otro := []int{ids["b"], ids["c"]}
	for i := range 30 {
		c.expect(http.StatusOK, http.MethodPut, path, map[string]any{"tag_ids": []int{ids["a"], ids["b"]}})

		var wg sync.WaitGroup
		codes := make([]int, 2)
		for j, tagIDs := range [][]int{uno, otro} {
			wg.Go(func() {
				codes[j] = c.do(http.MethodPut, path, map[string]any{"tag_ids": tagIDs}).Code
			})
		}
		wg.Wait()
		if codes[0] != http.StatusOK || codes[1] != http.StatusOK {
			t.Fatalf("vuelta %d: status = %v, quería [200 200]", i, codes)
		}

		rows, err := testPool(t).Query(t.Context(),
			`SELECT tag_id FROM incidente_tags WHERE reporte_id = $1 AND added_by = $2 ORDER BY tag_id`,
			reporteID, me.Id)
		if err != nil {
			t.Fatalf("leyendo tags: %v", err)
		}
		got, err := pgx.CollectRows(rows, pgx.RowTo[int])
		if err != nil {
			t.Fatalf("leyendo tags: %v", err)
		}
		if !slices.Equal(got, uno) && !slices.Equal(got, otro) {
			t.Fatalf("vuelta %d: tags del usuario = %v, quería %v o %v", i, got, uno, otro)
		}
	}
}

// TestDependenciasCatalogo verifica que el router sirve el catálogo con el
// handler que arma server.New (no con un embedding nil), y que los PATCH
// parciales no reactivan una dependencia inactiva.
func TestDependenciasCatalogo(t *testing.T) {
	c := newTestClient(t)

	rec := c.expect(http.StatusOK, http.MethodGet, "/v1/dependencias", nil)
	lista := decode[httpapi.ListarDependencias200JSONResponse](t, rec)
	if len(lista) == 0 {
		t.Fatal("GET /v1/dependencias devolvió una lista vacía; falta wiring del handler")
	}

	admin := newTestClient(t)
	admin.loginComo("admin")

	nombre := "Dependencia de prueba " + uuid.NewString()[:8]
	creada := decode[httpapi.CrearDependencia201JSONResponse](t,
		admin.expect(http.StatusCreated, http.MethodPost, "/v1/dependencias", map[string]any{"nombre": nombre}))
	if creada.Nombre != nombre || !creada.EstaActiva {
		t.Fatalf("dependencia creada = %+v, quería %q activa", creada, nombre)
	}

	ruta := "/v1/dependencias/" + creada.Id.String()

	// Desactivar por estado, luego renombrar sin esta_activa: sigue inactiva.
	actualizada := decode[httpapi.ActualizarDependencia200JSONResponse](t,
		admin.expect(http.StatusOK, http.MethodPatch, ruta, map[string]any{"esta_activa": false}))
	if actualizada.EstaActiva {
		t.Fatal("PATCH esta_activa=false no desactivó la dependencia")
	}
	nombre2 := nombre + " renombrada"
	actualizada = decode[httpapi.ActualizarDependencia200JSONResponse](t,
		admin.expect(http.StatusOK, http.MethodPatch, ruta, map[string]any{"nombre": nombre2}))
	if actualizada.Nombre != nombre2 || actualizada.EstaActiva {
		t.Fatalf("PATCH nombre = %+v, quería nombre=%q y esta_activa=false", actualizada, nombre2)
	}

	// Una dependencia inactiva no admite nuevos links ni al crear ni al
	// asignar; el estado se valida dentro de la transacción que escribe.
	reporte := admin.crearReporte()
	admin.expect(http.StatusBadRequest, http.MethodPost, "/v1/reportes", map[string]any{
		"incidente_id": incidenteSocavon, "latitude": 32.5149, "longitude": -117.0382,
		"dependencia_id": creada.Id,
	})
	admin.expect(http.StatusBadRequest, http.MethodPatch,
		"/v1/reportes/"+reporte.Id.String()+"/dependencia", map[string]any{"dependencia_id": creada.Id, "dependencia_id_esperada": nil})

	// Un body vacío no debe interpretarse como desasignación.
	admin.expect(http.StatusBadRequest, http.MethodPatch,
		"/v1/reportes/"+reporte.Id.String()+"/dependencia", map[string]any{})

	admin.expect(http.StatusOK, http.MethodPatch, ruta, map[string]any{"esta_activa": true})

	// Vincular al admin a la dependencia para que no quede sin usuarios;
	// de lo contrario no se puede asignar un reporte a ella.
	me := decode[httpapi.UsuarioMeResponse](t, admin.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil))
	if _, err := testPool(t).Exec(t.Context(),
		`UPDATE users SET dependencia_id = $1 WHERE id = $2`, creada.Id, me.Id); err != nil {
		t.Fatalf("ligando admin a dependencia: %v", err)
	}

	asignado := decode[httpapi.Reporte](t, admin.expect(http.StatusOK, http.MethodPatch,
		"/v1/reportes/"+reporte.Id.String()+"/dependencia", map[string]any{"dependencia_id": creada.Id, "dependencia_id_esperada": nil}))
	if asignado.DependenciaId == nil || *asignado.DependenciaId != creada.Id {
		t.Fatalf("asignar dependencia = %+v, quería dependencia_id=%s", asignado.DependenciaId, creada.Id)
	}

	// Precondición incorrecta: conflicto y no sobrescribe.
	admin.expect(http.StatusConflict, http.MethodPatch,
		"/v1/reportes/"+reporte.Id.String()+"/dependencia", map[string]any{"dependencia_id": nil, "dependencia_id_esperada": "00000000-0000-0000-0000-000000000000"})
	sinCambios := decode[httpapi.Reporte](t, admin.expect(http.StatusOK, http.MethodGet, "/v1/reportes/"+reporte.Id.String(), nil))
	if sinCambios.DependenciaId == nil || *sinCambios.DependenciaId != creada.Id {
		t.Fatalf("conflicto sobrescribió dependencia = %+v, quería %s", sinCambios.DependenciaId, creada.Id)
	}

	admin.expect(http.StatusBadRequest, http.MethodDelete, ruta, nil)
	admin.expect(http.StatusOK, http.MethodPatch,
		"/v1/reportes/"+reporte.Id.String()+"/dependencia", map[string]any{"dependencia_id": nil, "dependencia_id_esperada": creada.Id})

	// Desvincular al admin de la dependencia para poder borrarla después.
	if _, err := testPool(t).Exec(t.Context(),
		`UPDATE users SET dependencia_id = NULL WHERE id = $2 AND dependencia_id = $1`, creada.Id, me.Id); err != nil {
		t.Fatalf("desvinculando admin de dependencia: %v", err)
	}

	// Borrar dos veces: la segunda debe ser 404 y no dejar historial nuevo.
	admin.expect(http.StatusNoContent, http.MethodDelete, ruta, nil)
	admin.expect(http.StatusNotFound, http.MethodDelete, ruta, nil)
}

// TestDependenciasNombresCaseInsensitiveYUsuariosLigados cubre:
// - la unicidad de nombres sin distinción de mayúsculas (índice lower(nombre));
// - que el nombre se guarda tal cual se envía;
// - que no se puede desactivar ni borrar una dependencia con usuarios ligados.
func TestDependenciasNombresCaseInsensitiveYUsuariosLigados(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")

	suf := uuid.NewString()[:8]

	// 1) Crear "CFE Test <suf>".
	nombreA := "CFE Test " + suf
	cfe := decode[httpapi.CrearDependencia201JSONResponse](t,
		admin.expect(http.StatusCreated, http.MethodPost, "/v1/dependencias", map[string]any{"nombre": nombreA}))
	if cfe.Nombre != nombreA {
		t.Fatalf("nombre guardado = %q, queria %q", cfe.Nombre, nombreA)
	}

	// 2) Crear "cfe test <suf>" (mismo nombre, distinto caso) -> 409.
	admin.expect(http.StatusConflict, http.MethodPost, "/v1/dependencias", map[string]any{"nombre": strings.ToLower(nombreA)})

	// 3) Crear otra distinta "Bomberos Test <suf>" -> 200, nombre preservado tal cual.
	nombreB := "Bomberos Test " + suf
	bomberos := decode[httpapi.CrearDependencia201JSONResponse](t,
		admin.expect(http.StatusCreated, http.MethodPost, "/v1/dependencias", map[string]any{"nombre": nombreB}))
	if bomberos.Nombre != nombreB {
		t.Fatalf("nombre guardado = %q, queria %q", bomberos.Nombre, nombreB)
	}

	// 4) Renombrar "CFE Test <suf>" al mismo nombre que "Bomberos Test <suf>" pero en
	//    minuscula (distinto caso, existente) -> 409 por el indice lower(nombre).
	ruta := "/v1/dependencias/" + cfe.Id.String()
	admin.expect(http.StatusConflict, http.MethodPatch, ruta, map[string]any{"nombre": strings.ToLower(nombreB)})

	// 5) Renombrar "CFE Test <suf>" a "Proteccion Civil Test <suf>" -> 200, nombre preservado tal cual.
	nombreC := "Proteccion Civil Test " + suf
	renombrada := decode[httpapi.ActualizarDependencia200JSONResponse](t,
		admin.expect(http.StatusOK, http.MethodPatch, ruta, map[string]any{"nombre": nombreC}))
	if renombrada.Nombre != nombreC {
		t.Fatalf("nombre renombrado = %q, queria %q", renombrada.Nombre, nombreC)
	}

	// 6) Ligar un usuario a "Proteccion Civil Test <suf>" y verificar que no se puede
	//    desactivar ni borrar (400).
	usuario := newTestClient(t)
	usuario.login()
	me := decode[httpapi.UsuarioMeResponse](t, usuario.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil))

	if _, err := testPool(t).Exec(t.Context(),
		`UPDATE users SET dependencia_id = $1 WHERE id = $2`, cfe.Id, me.Id); err != nil {
		t.Fatalf("ligando usuario a dependencia: %v", err)
	}

	admin.expect(http.StatusBadRequest, http.MethodPatch, ruta, map[string]any{"esta_activa": false})
	admin.expect(http.StatusBadRequest, http.MethodDelete, ruta, nil)

	// Desligar el usuario: ahora sí se puede desactivar y borrar.
	if _, err := testPool(t).Exec(t.Context(),
		`UPDATE users SET dependencia_id = NULL WHERE id = $1`, me.Id); err != nil {
		t.Fatalf("desligando usuario: %v", err)
	}
	admin.expect(http.StatusOK, http.MethodPatch, ruta, map[string]any{"esta_activa": false})
	admin.expect(http.StatusNoContent, http.MethodDelete, ruta, nil)

	// "Bomberos Test <suf>" sigue borrable (sin usuarios ligados).
	rutaB := "/v1/dependencias/" + bomberos.Id.String()
	admin.expect(http.StatusNoContent, http.MethodDelete, rutaB, nil)
}

// TestPermisosReportePorDependencia verifica que:
//   - admin toca cualquier reporte (con o sin dependencia).
//   - un gestor toca reportes de su propia dependencia y los que no tienen
//     dependencia, pero NO reportes de otra dependencia.
//   - un gestor sin dependencia toca reportes sin dependencia, pero NO los que
//     tienen dependencia.
//   - un ciudadano no toca ningún reporte.
func TestPermisosReportePorDependencia(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")

	depA := decode[httpapi.CrearDependencia201JSONResponse](t,
		admin.expect(http.StatusCreated, http.MethodPost, "/v1/dependencias", map[string]any{"nombre": "Dep A " + uuid.NewString()[:8]}))
	depB := decode[httpapi.CrearDependencia201JSONResponse](t,
		admin.expect(http.StatusCreated, http.MethodPost, "/v1/dependencias", map[string]any{"nombre": "Dep B " + uuid.NewString()[:8]}))

	ligarDep := func(c *testClient, depID uuid.UUID) {
		me := decode[httpapi.UsuarioMeResponse](t, c.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil))
		if _, err := testPool(t).Exec(t.Context(),
			`UPDATE users SET dependencia_id = $1 WHERE id = $2`, depID, me.Id); err != nil {
			t.Fatalf("ligando usuario a dependencia: %v", err)
		}
	}
	gestorA := newTestClient(t)
	gestorA.loginComo("rescatista")
	ligarDep(gestorA, depA.Id)
	gestorB := newTestClient(t)
	gestorB.loginComo("rescatista")
	ligarDep(gestorB, depB.Id)
	gestorSinDep := newTestClient(t)
	gestorSinDep.loginComo("rescatista")
	ciudadano := newTestClient(t)
	ciudadano.login()

	crearReporte := func(c *testClient, depID *uuid.UUID) uuid.UUID {
		body := map[string]any{"incidente_id": incidenteSocavon, "latitude": 32.5149, "longitude": -117.0382}
		if depID != nil {
			body["dependencia_id"] = *depID
		}
		return decode[httpapi.Reporte](t, c.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", body)).Id
	}
	ptr := func(v uuid.UUID) *uuid.UUID { return &v }

	// Reportes: de A, de B y sin dependencia.
	repA := crearReporte(admin, ptr(depA.Id))
	repB := crearReporte(admin, ptr(depB.Id))
	repSinDep := crearReporte(admin, nil)

	// --- CambiarEstado -----------------------------------------------------
	// Deny: no se modifica el estado, se puede reusar el mismo reporte.
	gestorB.expect(http.StatusForbidden, http.MethodPatch,
		"/v1/reportes/"+repA.String()+"/estado", map[string]any{"estado": "Verificado"})
	gestorSinDep.expect(http.StatusForbidden, http.MethodPatch,
		"/v1/reportes/"+repA.String()+"/estado", map[string]any{"estado": "Verificado"})
	ciudadano.expect(http.StatusForbidden, http.MethodPatch,
		"/v1/reportes/"+repA.String()+"/estado", map[string]any{"estado": "Verificado"})
	ciudadano.expect(http.StatusForbidden, http.MethodPatch,
		"/v1/reportes/"+repSinDep.String()+"/estado", map[string]any{"estado": "Verificado"})

	// Allow: reportes frescos porque Verificado es final.
	estadoOK := func(c *testClient, depID *uuid.UUID) {
		id := crearReporte(c, depID)
		c.expect(http.StatusOK, http.MethodPatch,
			"/v1/reportes/"+id.String()+"/estado", map[string]any{"estado": "Verificado"})
	}
	estadoOK(admin, nil) // admin toca cualquier reporte
	estadoOK(admin, ptr(depA.Id))
	estadoOK(gestorA, ptr(depA.Id)) // gestor A sobre reporte de A
	estadoOK(gestorA, nil)          // gestor A sobre reporte sin dependencia
	estadoOK(gestorSinDep, nil)     // gestor sin dep sobre reporte sin dependencia

	// --- ActualizarTags (PUT /tags) ---------------------------------------
	// Cualquier usuario autenticado puede reemplazar sus propias
	// confirmaciones de tags en cualquier reporte, con o sin dependencia.
	tagsOK := func(c *testClient, id uuid.UUID) {
		c.expect(http.StatusOK, http.MethodPut,
			"/v1/reportes/"+id.String()+"/tags", map[string]any{"tag_ids": []int{}})
	}
	tagsOK(gestorA, repA) // gestor A sobre reporte de A
	tagsOK(gestorB, repA) // gestor B sobre reporte de A (cualquier autenticado puede)
	tagsOK(gestorSinDep, repA)
	tagsOK(ciudadano, repA) // ciudadano sobre reporte de A
	tagsOK(gestorB, repB) // gestor B sobre reporte de B
	tagsOK(gestorA, repB) // gestor A sobre reporte de B (cualquier autenticado puede)
	tagsOK(gestorA, repSinDep)
	tagsOK(gestorB, repSinDep)
	tagsOK(gestorSinDep, repSinDep)
	tagsOK(ciudadano, repSinDep) // ciudadano sobre reporte sin dependencia

	// --- Eliminar (DELETE) ------------------------------------------------
	elim := func(c *testClient, depID *uuid.UUID) uuid.UUID {
		return crearReporte(c, depID)
	}
	del := func(c *testClient, id uuid.UUID, want int) {
		c.expect(want, http.MethodDelete, "/v1/reportes/"+id.String(), nil)
	}

	// admin borra cualquier reporte (con o sin dependencia).
	del(admin, repB, http.StatusNoContent)      // repB es de dep B
	del(admin, repSinDep, http.StatusNoContent) // sin dependencia

	// gestor A borra reporte de su propia dependencia (repA es de dep A).
	del(gestorA, repA, http.StatusNoContent)

	// gestor B no borra reporte de dep A: lo crea (permitido al crear) pero
	// no puede borrarlo.
	idB := elim(gestorB, ptr(depA.Id))
	del(gestorB, idB, http.StatusForbidden)

	// gestor sin dependencia no borra reporte con dependencia.
	idSD := elim(gestorSinDep, ptr(depA.Id))
	del(gestorSinDep, idSD, http.StatusForbidden)

	// ciudadano no borra un reporte ajeno con dependencia (lo crea admin).
	idC := elim(admin, ptr(depA.Id))
	del(ciudadano, idC, http.StatusForbidden)

	// ciudadano no borra un reporte sin dependencia aunque sea el que creo.
	idCSin := crearReporte(ciudadano, nil)
	del(ciudadano, idCSin, http.StatusForbidden)

	// Allow: gestores borran reportes sin dependencia; admin borra cualquier
	// reporte sobrante.
	del(gestorA, elim(gestorA, nil), http.StatusNoContent)
	del(gestorSinDep, elim(gestorSinDep, nil), http.StatusNoContent)
	del(admin, elim(admin, nil), http.StatusNoContent)

	// --- AsignarDependencia (PATCH /dependencia) --------------------------
	// La precondicion dependencia_id_esperada se evalúa ANTÉS de la
	// autorización, así que para que ciudadano reciba 403 (y no 409) la
	// expectación debe coincidir con el valor actual.
	asignarOK := func(c *testClient, id uuid.UUID, depID, esperada *uuid.UUID) {
		body := map[string]any{"dependencia_id": depID, "dependencia_id_esperada": esperada}
		c.expect(http.StatusOK, http.MethodPatch,
			"/v1/reportes/"+id.String()+"/dependencia", body)
	}
	asignarNo := func(c *testClient, id uuid.UUID, depID, esperada *uuid.UUID) {
		body := map[string]any{"dependencia_id": depID, "dependencia_id_esperada": esperada}
		c.expect(http.StatusForbidden, http.MethodPatch,
			"/v1/reportes/"+id.String()+"/dependencia", body)
	}

	asigSinDep := crearReporte(admin, nil) // sin dependencia
	// ciudadano no puede asignar (precondición coincide: nil == nil, se llega a la autorización).
	asignarNo(ciudadano, asigSinDep, ptr(depA.Id), nil)
	// gestor A asigna depA a un reporte sin dependencia.
	asignarOK(gestorA, asigSinDep, ptr(depA.Id), nil)

	asigSinDep2 := crearReporte(admin, nil) // sin dependencia
	// gestor sin dependencia asigna depB a un reporte sin dependencia.
	asignarOK(gestorSinDep, asigSinDep2, ptr(depB.Id), nil)

	asigDepA := crearReporte(admin, ptr(depA.Id)) // de dep A
	// gestor B no puede reasignar un reporte de dep A a dep B.
	asignarNo(gestorB, asigDepA, ptr(depB.Id), ptr(depA.Id))
	// admin puede reasignar cualquier reporte.
	asignarOK(admin, asigDepA, ptr(depB.Id), ptr(depA.Id))
}
