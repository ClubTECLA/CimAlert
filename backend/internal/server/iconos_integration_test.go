package server_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"

	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/ClubTECLA/cimalert/backend/internal/incidente"
)

// subirIcono manda un PNG válido con el nombre dado y devuelve la respuesta sin revisarla.
func (c *testClient) subirIcono(nombre string) *httptest.ResponseRecorder {
	c.t.Helper()

	img := image.NewNRGBA(image.Rect(0, 0, incidente.LadoIcono, incidente.LadoIcono))
	for i := 20; i < 80; i++ {
		img.Set(i, i, color.Black)
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if err := w.WriteField("nombre", nombre); err != nil {
		c.t.Fatal(err)
	}
	fw, err := w.CreateFormFile("file", "icono.png")
	if err != nil {
		c.t.Fatal(err)
	}
	if err := png.Encode(fw, img); err != nil {
		c.t.Fatal(err)
	}
	w.Close()

	req := httptest.NewRequest(http.MethodPost, "/v1/iconos", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	rec := httptest.NewRecorder()
	c.router.ServeHTTP(rec, req)
	return rec
}

func TestIconos(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	ciudadano := newTestClient(t)
	ciudadano.login()
	anonimo := newTestClient(t)

	rec := admin.subirIcono("Bache")
	if rec.Code != http.StatusCreated {
		t.Fatalf("subir = %d %s", rec.Code, rec.Body)
	}
	subido := decode[httpapi.Icono](t, rec)
	if ev := ultimoHistorial(t, "icono", subido.Clave); ev.Accion != "icono.subir" || *ev.ActorID != admin.usuarioActual() {
		t.Errorf("historial = %+v", ev)
	}

	t.Run("solo un admin sube", func(t *testing.T) {
		if rec := ciudadano.subirIcono("x"); rec.Code != http.StatusForbidden {
			t.Errorf("ciudadano = %d, quería 403", rec.Code)
		}
		if rec := anonimo.subirIcono("x"); rec.Code != http.StatusUnauthorized {
			t.Errorf("sin sesión = %d, quería 401", rec.Code)
		}
	})

	t.Run("nombre vacío", func(t *testing.T) {
		if rec := admin.subirIcono(" "); rec.Code != http.StatusBadRequest {
			t.Errorf("subir = %d %s, quería 400", rec.Code, rec.Body)
		}
	})

	t.Run("la lista trae los del sistema y los subidos", func(t *testing.T) {
		iconos := decode[[]httpapi.Icono](t, ciudadano.expect(http.StatusOK, http.MethodGet, "/v1/iconos", nil))
		if iconos[0].Subido || !slices.Contains(iconos, subido) ||
			!slices.Contains(iconos, httpapi.Icono{Clave: "socavon", Nombre: "Socavón"}) {
			t.Errorf("iconos = %+v", iconos)
		}
	})

	t.Run("la imagen es pública", func(t *testing.T) {
		rec := anonimo.expect(http.StatusOK, http.MethodGet, "/v1/iconos/"+subido.Clave+"/imagen", nil)
		if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
			t.Errorf("Content-Type = %q", ct)
		}
		if rec.Header().Get("Cache-Control") == "" {
			t.Error("falta Cache-Control")
		}
		if _, err := png.Decode(rec.Body); err != nil {
			t.Errorf("imagen: %v", err)
		}
		anonimo.expect(http.StatusNotFound, http.MethodGet, "/v1/iconos/socavon/imagen", nil)
		anonimo.expect(http.StatusNotFound, http.MethodGet, "/v1/iconos/no-existe/imagen", nil)
		anonimo.expect(http.StatusBadRequest, http.MethodGet, "/v1/iconos/a%00b/imagen", nil)
	})

	t.Run("en una categoría", func(t *testing.T) {
		inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "icono": subido.Clave})
		if inc.Icono != subido.Clave {
			t.Fatalf("icono al crear = %q", inc.Icono)
		}
		ruta := "/v1/incidentes/" + strconv.Itoa(inc.Id)
		cambio := func(extra map[string]any) map[string]any {
			body := map[string]any{"nombre": inc.Nombre, "etiqueta": "Otro nombre", "color": inc.Color,
				"esta_activo": true, "tiempo_limite": nil, "radio": nil}
			for k, v := range extra {
				body[k] = v
			}
			return body
		}

		// Sin icono (un cliente anterior) se conserva el que tenía.
		got := decode[httpapi.Incidente](t, admin.expect(http.StatusOK, http.MethodPut, ruta, cambio(nil)))
		if got.Icono != subido.Clave || got.Etiqueta != "Otro nombre" || got.Nombre != inc.Nombre {
			t.Errorf("tras cambiar la etiqueta = %+v", got)
		}
		got = decode[httpapi.Incidente](t, admin.expect(http.StatusOK, http.MethodPut, ruta, cambio(map[string]any{"icono": "arbol"})))
		if got.Icono != "arbol" {
			t.Errorf("icono = %q, quería arbol", got.Icono)
		}

		admin.expect(http.StatusBadRequest, http.MethodPut, ruta, cambio(map[string]any{"icono": "no-existe"}))
		admin.expect(http.StatusBadRequest, http.MethodPut, ruta, cambio(map[string]any{"icono": ""}))
		admin.expect(http.StatusBadRequest, http.MethodPost, "/v1/incidentes", map[string]any{"nombre": nombreIncidente(), "icono": "no-existe"})
		// El nombre identifica a la categoría: cambiarlo rompía su icono y los filtros.
		admin.expect(http.StatusBadRequest, http.MethodPut, ruta, cambio(map[string]any{"nombre": nombreIncidente()}))
	})

	t.Run("sin icono se usa el genérico", func(t *testing.T) {
		if inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente()}); inc.Icono != "generico" {
			t.Errorf("icono = %q, quería generico", inc.Icono)
		}
	})
}
