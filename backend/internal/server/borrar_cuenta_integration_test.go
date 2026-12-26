package server_test

// Tests de integración del borrado de cuenta (DELETE /v1/auth/me). Van aparte
// de router_integration_test.go y usan sus helpers (newTestClient, login,
// crearReporte, subir, decode, contarHistorial...).
//
// Lo que más importa aquí no se ve con el falso en memoria de los tests
// unitarios: que el SQL real respete las llaves foráneas sin cascade, que los
// reportes sobrevivan sin su creador y que la cuenta borrada no pueda volver a
// entrar.

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	almacenpkg "github.com/ClubTECLA/cimalert/backend/internal/almacen"
	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/google/uuid"
)

// tablasDeUsuario son todas las tablas que referencian a users y la columna
// con la que lo hacen. Las siete primeras se limpian por cascade; las demás,
// con las consultas de DeleteUserTx (o, en historial, se anonimizan).
var tablasDeUsuario = []struct{ tabla, columna string }{
	{"auth_providers", "user_id"},
	{"refresh_tokens", "user_id"},
	{"recovery_pins", "user_id"},
	{"notificaciones", "user_id"},
	{"notificaciones_counts", "user_id"},
	{"comentario_denuncias", "user_id"},
	{"multimedia_denuncias", "user_id"},
	{"comentarios", "user_id"},
	{"multimedia", "user_id"},
	{"incidente_tags", "added_by"},
	{"location", "user_id"},
	{"users_reports", "user_id"},
	{"historial", "actor_id"},
	{"users", "id"},
}

// filasDeUsuario devuelve cuántas filas del usuario hay en cada tabla, solo
// las que tienen al menos una. Un mapa vacío significa que no quedó nada.
func filasDeUsuario(t *testing.T, id uuid.UUID) map[string]int {
	t.Helper()

	filas := map[string]int{}
	for _, tc := range tablasDeUsuario {
		var n int
		consulta := fmt.Sprintf("SELECT count(*) FROM %s WHERE %s = $1", tc.tabla, tc.columna)
		if err := testPool(t).QueryRow(t.Context(), consulta, id).Scan(&n); err != nil {
			t.Fatalf("contando filas de %s: %v", tc.tabla, err)
		}
		if n > 0 {
			filas[tc.tabla] = n
		}
	}
	return filas
}

// TestBorrarCuenta arma un usuario con aportaciones en todas las tablas sin
// cascade, lo borra y revisa tanto lo que desaparece como lo que se conserva.
func TestBorrarCuenta(t *testing.T) {
	// Un admin crea un incidente, para que haya algo que confirmar.
	admin := newTestClient(t)
	admin.loginComo("admin")
	inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente()})

	// El reporte de otro usuario, que debe sobrevivir. Su dueño confirma "b".
	dueno := newTestClient(t)
	dueno.login()
	rec := dueno.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", map[string]any{
		"incidente_id": inc.Id, "latitude": 32.5149, "longitude": -117.0382,
	})
	ajeno := decode[httpapi.Reporte](t, rec)
	ajenoPath := "/v1/reportes/" + ajeno.Id.String()

	// El usuario que se va: aporta al reporte ajeno y tiene uno propio con foto.
	ana := newTestClient(t)
	email, password := ana.loginComoConCredenciales("ciudadano")
	anaID := decode[httpapi.UsuarioMeResponse](t, ana.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil)).Id

	ana.expect(http.StatusCreated, http.MethodPost, ajenoPath+"/comentarios", map[string]any{"comentario": "yo también lo vi"})

	// También denuncia contenido ajeno, que se conserva sin su denuncia.
	rutasDenuncia := dueno.contenidoDenunciable(ajenoPath)
	for _, ruta := range rutasDenuncia {
		ana.expect(http.StatusCreated, http.MethodPost, ruta, map[string]any{"motivo_ids": []int{1}})
	}

	propio := ana.crearReporte()
	propioID := propio.Id.String()
	if rec := ana.subir(propioID, "file", jpegRuidoso(t, 64, 64)); rec.Code != http.StatusCreated {
		t.Fatalf("subiendo la foto: status = %d; body: %s", rec.Code, rec.Body)
	}
	wantPath := "reportes/" + propioID + "/falso1.jpg"

	// Antes de borrar, el escenario debe tener filas en todo lo que se va a
	// limpiar; si no, el test pasaría sin probar nada.
	antes := filasDeUsuario(t, anaID)
	for _, tabla := range []string{"users", "auth_providers", "comentarios", "multimedia", "location", "users_reports", "historial", "comentario_denuncias", "multimedia_denuncias"} {
		if antes[tabla] == 0 {
			t.Fatalf("antes de borrar, %s no tiene filas del usuario (%v); el escenario no prueba esa tabla", tabla, antes)
		}
	}
	rec = dueno.expect(http.StatusOK, http.MethodGet, ajenoPath, nil)

	ana.expect(http.StatusNoContent, http.MethodDelete, "/v1/auth/me", nil)

	t.Run("no queda nada del usuario", func(t *testing.T) {
		if resto := filasDeUsuario(t, anaID); len(resto) != 0 {
			t.Errorf("quedaron filas del usuario borrado: %v, quería ninguna", resto)
		}
	})

	t.Run("la cuenta ya no entra", func(t *testing.T) {
		// El access token sigue sin expirar: debe rechazarse porque el usuario ya no existe.
		ana.expect(http.StatusUnauthorized, http.MethodGet, "/v1/auth/me", nil)
		ana.expect(http.StatusUnauthorized, http.MethodPost, "/v1/auth/login", map[string]any{
			"email": email, "password": password,
		})
	})

	t.Run("se borran sus archivos", func(t *testing.T) {
		if !slices.Equal(ana.multimedia.borrados, []string{wantPath}) {
			t.Errorf("archivos borrados = %v, quería [%s]", ana.multimedia.borrados, wantPath)
		}
	})

	t.Run("queda constancia sin identificar al actor", func(t *testing.T) {
		// El evento se registra antes de anonimizar el historial.
		if n := contarHistorial(t, "usuario.borrar", "usuario", anaID.String()); n != 1 {
			t.Errorf("eventos usuario.borrar = %d, quería 1", n)
		}
	})

	t.Run("el reporte ajeno se conserva sin lo del usuario", func(t *testing.T) {
		tc := *dueno
		tc.t = t
		r := decode[httpapi.Reporte](t, tc.expect(http.StatusOK, http.MethodGet, ajenoPath, nil))
		if len(r.Comentarios) != 1 {
			t.Errorf("comentarios = %d, quería 1 (el del dueño, sin el del usuario borrado)", len(r.Comentarios))
		}
	})

	t.Run("su propio reporte se conserva, sin foto ni creador", func(t *testing.T) {
		tc := *dueno
		tc.t = t
		r := decode[httpapi.Reporte](t, tc.expect(http.StatusOK, http.MethodGet, "/v1/reportes/"+propioID, nil))
		if len(r.Multimedia) != 0 {
			t.Errorf("multimedia = %+v, quería ninguna", r.Multimedia)
		}

		// Sigue en el mapa: el centroide vive en puntos_origen, no en location.
		const cercanos = "/v1/reportes/cercanos?lat=32.5149&lng=-117.0382&radio=500&limite=500"
		rs := decode[[]httpapi.ReporteCercano](t, tc.expect(http.StatusOK, http.MethodGet, cercanos, nil))
		if !slices.ContainsFunc(rs, func(r httpapi.ReporteCercano) bool { return r.Id == propio.Id }) {
			t.Errorf("el listado de cercanos no incluye el reporte %v del usuario borrado", propio.Id)
		}
	})
}

// TestBorrarCuenta_NoCiudadano comprueba que las cuentas de gestión no se
// borran por este endpoint, y que ni siquiera se tocan sus archivos.
func TestBorrarCuenta_NoCiudadano(t *testing.T) {
	t.Run("sin token", func(t *testing.T) {
		newTestClient(t).expect(http.StatusUnauthorized, http.MethodDelete, "/v1/auth/me", nil)
	})

	for _, rol := range []string{"admin", "rescatista"} {
		t.Run(rol, func(t *testing.T) {
			c := newTestClient(t)
			email, password := c.loginComoConCredenciales(rol)
			r := c.crearReporte()
			if rec := c.subir(r.Id.String(), "file", jpegRuidoso(t, 64, 64)); rec.Code != http.StatusCreated {
				t.Fatalf("subiendo la foto: status = %d; body: %s", rec.Code, rec.Body)
			}

			c.expect(http.StatusForbidden, http.MethodDelete, "/v1/auth/me", nil)

			// Intacta: sigue entrando y no se borró ningún archivo.
			c.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil)
			c.reloginar(email, password)
			if len(c.multimedia.borrados) != 0 {
				t.Errorf("archivos borrados = %v, quería ninguno (el rol se revisa antes de tocar archivos)", c.multimedia.borrados)
			}
		})
	}
}

// TestBorrarCuenta_MultimediaCaido comprueba que, si multimedia no responde,
// la cuenta se elimina igualmente y la ruta queda en la cola para mantenimiento.
func TestBorrarCuenta_MultimediaCaido(t *testing.T) {
	c := newTestClient(t)
	c.loginComo("ciudadano")
	r := c.crearReporte()
	if rec := c.subir(r.Id.String(), "file", jpegRuidoso(t, 64, 64)); rec.Code != http.StatusCreated {
		t.Fatalf("subiendo la foto: status = %d; body: %s", rec.Code, rec.Body)
	}

	c.multimedia.errBorrar = fmt.Errorf("%w: caído", almacenpkg.ErrNoDisponible)
	c.expect(http.StatusNoContent, http.MethodDelete, "/v1/auth/me", nil)

	// La cuenta ya no existe aunque multimedia haya fallado. El borrado físico
	// queda pendiente en la cola persistente para que mantenimiento lo reintente.
	c.expect(http.StatusUnauthorized, http.MethodGet, "/v1/auth/me", nil)

	wantPath := "reportes/" + r.Id.String() + "/falso1.jpg"
	if !slices.Equal(c.multimedia.intentosBorrar, []string{wantPath}) {
		t.Errorf("intentos de borrado = %v, quería [%s]", c.multimedia.intentosBorrar, wantPath)
	}
	if len(c.multimedia.borrados) != 0 {
		t.Errorf("borrados exitosos = %v, quería ninguno mientras multimedia está caída", c.multimedia.borrados)
	}
}
