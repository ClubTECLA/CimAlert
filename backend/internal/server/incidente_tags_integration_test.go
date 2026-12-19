package server_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// actualizarIncidente manda el PUT del incidente con sus mismos datos y los
// tags dados (sin la clave "tags" si tags es nil) y espera el status want.
// Con tags manda la version_tags actual del incidente, que lee antes con un
// GET: los tests de concurrencia usan actualizarConVersion.
func (c *testClient) actualizarIncidente(want int, inc httpapi.Incidente, tags []map[string]any) *httptest.ResponseRecorder {
	c.t.Helper()

	var version *int
	if tags != nil {
		actual := decode[httpapi.Incidente](c.t, c.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/v1/incidentes/%d", inc.Id), nil))
		version = &actual.VersionTags
	}
	return c.actualizarConVersion(want, inc, version, tags)
}

// actualizarConVersion es actualizarIncidente con la version_tags dada (sin
// la clave si version es nil).
func (c *testClient) actualizarConVersion(want int, inc httpapi.Incidente, version *int, tags []map[string]any) *httptest.ResponseRecorder {
	c.t.Helper()

	body := map[string]any{
		"nombre": inc.Nombre, "etiqueta": inc.Etiqueta, "color": inc.Color,
		"esta_activo": inc.EstaActivo, "tiempo_limite": inc.TiempoLimite, "radio": inc.Radio,
	}
	if version != nil {
		body["version_tags"] = *version
	}
	if tags != nil {
		body["tags"] = tags
	}
	return c.expect(want, http.MethodPut, fmt.Sprintf("/v1/incidentes/%d", inc.Id), body)
}

// idsDeTags devuelve el id de cada tag del catálogo, por nombre.
func idsDeTags(tags []httpapi.TagCatalogo) map[string]int {
	ids := make(map[string]int, len(tags))
	for _, t := range tags {
		ids[t.Nombre] = t.Id
	}
	return ids
}

// pesosDeTags devuelve el peso de cada tag del catálogo, por nombre.
func pesosDeTags(tags []httpapi.TagCatalogo) map[string]int {
	pesos := make(map[string]int, len(tags))
	for _, t := range tags {
		pesos[t.Nombre] = t.Peso
	}
	return pesos
}

// puntaje devuelve el total_score del reporte (0 si no tiene fila).
func puntaje(t *testing.T, reporteID uuid.UUID) int64 {
	t.Helper()

	var n int64
	err := testPool(t).QueryRow(t.Context(),
		`SELECT COALESCE((SELECT total_score FROM reportes_scores WHERE reporte_id = $1), 0)`, reporteID).Scan(&n)
	if err != nil {
		t.Fatalf("leyendo puntaje: %v", err)
	}
	return n
}

// reporteCon crea un reporte del incidente con el cliente c.
func (c *testClient) reporteCon(incidenteID int) uuid.UUID {
	c.t.Helper()

	rec := c.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", map[string]any{
		"incidente_id": incidenteID, "latitude": 32.5149, "longitude": -117.0382,
	})
	return decode[httpapi.Reporte](c.t, rec).Id
}

// confirmar deja los tags del usuario de c en el reporte y devuelve los
// conteos del reporte.
func (c *testClient) confirmar(reporteID uuid.UUID, tagIDs ...int) map[string]int {
	c.t.Helper()

	if tagIDs == nil {
		tagIDs = []int{}
	}
	rec := c.expect(http.StatusOK, http.MethodPut, "/v1/reportes/"+reporteID.String()+"/tags", map[string]any{"tag_ids": tagIDs})
	return conteosDeTags(decode[httpapi.Reporte](c.t, rec).Tags)
}

// conteosReporte devuelve los conteos de tags del reporte tal como los da la API.
func (c *testClient) conteosReporte(reporteID uuid.UUID) map[string]int {
	c.t.Helper()

	rec := c.expect(http.StatusOK, http.MethodGet, "/v1/reportes/"+reporteID.String(), nil)
	return conteosDeTags(decode[httpapi.Reporte](c.t, rec).Tags)
}

// historialTags devuelve datos.tags del último evento del incidente.
func historialTags(t *testing.T, incidenteID int) map[string]any {
	t.Helper()

	ev := ultimoHistorial(t, "incidente", strconv.Itoa(incidenteID))
	if len(ev.Datos) == 0 {
		return nil // sin cambios, el historial guarda NULL
	}
	var datos map[string]map[string]any
	if err := json.Unmarshal(ev.Datos, &datos); err != nil {
		t.Fatalf("datos = %s: %v", ev.Datos, err)
	}
	return datos["tags"]
}

func TestActualizarIncidente_Tags(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")

	// El caso de la revisión: inundación con dos tags, un reporte usa uno, se
	// elimina ese tag de la categoría y el reporte se queda sin tag.
	t.Run("eliminar un tag lo quita de los reportes", func(t *testing.T) {
		tc := *admin
		tc.t = t
		inc := tc.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{
			{"nombre": "Auto varado", "peso": 3}, {"nombre": "Nivel subiendo", "peso": 2},
		}})
		ids := idsDeTags(inc.Tags)

		uno := newTestClient(t)
		uno.login()
		dos := newTestClient(t)
		dos.login()
		reporte := uno.reporteCon(inc.Id)
		otro := uno.reporteCon(inc.Id)
		uno.confirmar(reporte, ids["Auto varado"])
		dos.confirmar(reporte, ids["Auto varado"])
		uno.confirmar(otro, ids["Auto varado"], ids["Nivel subiendo"])
		if got := puntaje(t, reporte); got != 6 {
			t.Fatalf("puntaje antes = %d, quería 6 (2 confirmaciones × peso 3)", got)
		}

		rec := tc.actualizarIncidente(http.StatusOK, inc, []map[string]any{
			{"id": ids["Nivel subiendo"], "nombre": "Nivel subiendo", "peso": 2},
		})
		got := decode[httpapi.Incidente](t, rec)
		if !slices.Equal(nombresDeTags(got.Tags), []string{"Nivel subiendo"}) {
			t.Fatalf("tags del incidente = %v, quería [Nivel subiendo]", nombresDeTags(got.Tags))
		}

		// El reporte se queda sin tags y con puntaje 0; el otro conserva el suyo.
		if c := uno.conteosReporte(reporte); len(c) != 0 {
			t.Errorf("tags del reporte = %v, quería ninguno", c)
		}
		if p := puntaje(t, reporte); p != 0 {
			t.Errorf("puntaje del reporte = %d, quería 0", p)
		}
		if c := uno.conteosReporte(otro); !maps.Equal(c, map[string]int{"Nivel subiendo": 1}) {
			t.Errorf("tags del otro reporte = %v, quería map[Nivel subiendo:1]", c)
		}
		if p := puntaje(t, otro); p != 2 {
			t.Errorf("puntaje del otro reporte = %d, quería 2", p)
		}

		// Ya nadie puede confirmar el tag eliminado.
		dos.expect(http.StatusBadRequest, http.MethodPut, "/v1/reportes/"+reporte.String()+"/tags",
			map[string]any{"tag_ids": []int{ids["Auto varado"]}})

		h := historialTags(t, inc.Id)
		if fmt.Sprint(h["eliminados"]) != "[Auto varado]" || h["reportes_afectados"] != float64(2) {
			t.Errorf("historial tags = %v, quería eliminados [Auto varado] y reportes_afectados 2", h)
		}
	})

	// Sin recalcular, quitar una confirmación hecha con peso 1 después de
	// subirlo a 5 restaría 5 y el puntaje quedaría en -3.
	t.Run("cambiar el peso recalcula los puntajes", func(t *testing.T) {
		tc := *admin
		tc.t = t
		inc := tc.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{
			{"nombre": "x", "peso": 1}, {"nombre": "y", "peso": 1},
		}})
		ids := idsDeTags(inc.Tags)

		uno := newTestClient(t)
		uno.login()
		dos := newTestClient(t)
		dos.login()
		reporte := uno.reporteCon(inc.Id)
		uno.confirmar(reporte, ids["x"], ids["y"])
		dos.confirmar(reporte, ids["x"])
		if got := puntaje(t, reporte); got != 3 {
			t.Fatalf("puntaje antes = %d, quería 3", got)
		}

		rec := tc.actualizarIncidente(http.StatusOK, inc, []map[string]any{
			{"id": ids["x"], "nombre": "x", "peso": 5}, {"id": ids["y"], "nombre": "y", "peso": 1},
		})
		if p := pesosDeTags(decode[httpapi.Incidente](t, rec).Tags); !maps.Equal(p, map[string]int{"x": 5, "y": 1}) {
			t.Fatalf("pesos = %v, quería map[x:5 y:1]", p)
		}
		if got := puntaje(t, reporte); got != 11 {
			t.Fatalf("puntaje tras recalcular = %d, quería 11 (2×5 + 1×1)", got)
		}

		dos.confirmar(reporte)
		if got := puntaje(t, reporte); got != 6 {
			t.Fatalf("puntaje tras quitar una confirmación = %d, quería 6 (1×5 + 1×1)", got)
		}

		h := historialTags(t, inc.Id)
		if h["puntajes_recalculados"] != float64(1) {
			t.Errorf("historial tags = %v, quería puntajes_recalculados 1", h)
		}
	})

	t.Run("crear, renombrar e intercambiar nombres", func(t *testing.T) {
		tc := *admin
		tc.t = t
		inc := tc.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{
			{"nombre": "a"}, {"nombre": "b"}, {"nombre": "c"},
		}})
		ids := idsDeTags(inc.Tags)

		// a↔b se intercambian; "C" sin id es el c que ya existe (cambia de
		// nombre y de peso, conserva su id) y "d" es nuevo.
		rec := tc.actualizarIncidente(http.StatusOK, inc, []map[string]any{
			{"id": ids["a"], "nombre": "b", "peso": 1},
			{"id": ids["b"], "nombre": "a", "peso": 1},
			{"nombre": "C", "peso": 4},
			{"nombre": "d", "peso": 1},
		})
		tags := decode[httpapi.Incidente](t, rec).Tags
		got := idsDeTags(tags)
		if got["b"] != ids["a"] || got["a"] != ids["b"] || got["C"] != ids["c"] || got["d"] == 0 || len(got) != 4 {
			t.Fatalf("tags = %v (antes %v), quería a y b intercambiados, C con el id de c y d nuevo", got, ids)
		}
		if p := pesosDeTags(tags)["C"]; p != 4 {
			t.Errorf("peso de C = %d, quería 4", p)
		}

		h := historialTags(t, inc.Id)
		if fmt.Sprint(h["creados"]) != "[d]" || h["eliminados"] != nil {
			t.Errorf("historial tags = %v, quería creados [d] y nada eliminado", h)
		}
		if m, _ := h["modificados"].([]any); len(m) != 3 {
			t.Errorf("historial modificados = %v, quería 3", h["modificados"])
		}
	})

	// El admin manda un tag nuevo, la respuesta se pierde y reintenta la misma
	// petición (sin el id del tag creado): no se elimina ni se pierden las
	// confirmaciones que ya tenga.
	t.Run("reintentar el PUT no borra el tag creado", func(t *testing.T) {
		tc := *admin
		tc.t = t
		inc := tc.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{{"nombre": "a"}}})
		pedido := []map[string]any{{"id": inc.Tags[0].Id, "nombre": "a", "peso": 1}, {"nombre": "nuevo", "peso": 2}}

		creado := idsDeTags(decode[httpapi.Incidente](t, tc.actualizarIncidente(http.StatusOK, inc, pedido)).Tags)["nuevo"]

		uno := newTestClient(t)
		uno.login()
		reporte := uno.reporteCon(inc.Id)
		uno.confirmar(reporte, creado)

		otra := idsDeTags(decode[httpapi.Incidente](t, tc.actualizarIncidente(http.StatusOK, inc, pedido)).Tags)["nuevo"]
		if otra != creado {
			t.Fatalf("id de nuevo tras reintentar = %d, quería %d", otra, creado)
		}
		if c := uno.conteosReporte(reporte); !maps.Equal(c, map[string]int{"nuevo": 1}) {
			t.Errorf("tags del reporte = %v, quería map[nuevo:1]", c)
		}
		if p := puntaje(t, reporte); p != 2 {
			t.Errorf("puntaje = %d, quería 2", p)
		}
	})

	// Una confirmación que está en curso cuando el admin elimina su tag: el
	// PUT espera a que termine, la quita, la cuenta y descuenta su peso.
	t.Run("eliminar un tag espera las confirmaciones en curso", func(t *testing.T) {
		tc := *admin
		tc.t = t
		inc := tc.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{
			{"nombre": "a", "peso": 3}, {"nombre": "b", "peso": 1},
		}})
		ids := idsDeTags(inc.Tags)
		uno := newTestClient(t)
		uno.login()
		reporte := uno.reporteCon(inc.Id)

		// Lo mismo que hace ActualizarTags del reporte, sin hacer commit aún.
		tx, err := testPool(t).Begin(t.Context())
		if err != nil {
			t.Fatalf("Begin: %v", err)
		}
		defer tx.Rollback(t.Context())
		if _, err := tx.Exec(t.Context(), `SELECT id FROM tags WHERE incidente_id = $1 ORDER BY id FOR SHARE`, inc.Id); err != nil {
			t.Fatalf("lock compartido: %v", err)
		}
		if _, err := tx.Exec(t.Context(), `INSERT INTO incidente_tags (reporte_id, tag_id, added_by) VALUES ($1, $2, $3)`,
			reporte, ids["a"], uno.usuarioActual()); err != nil {
			t.Fatalf("confirmando: %v", err)
		}

		hecho := make(chan int, 1)
		go func() {
			rec := tc.do(http.MethodPut, fmt.Sprintf("/v1/incidentes/%d", inc.Id), map[string]any{
				"nombre": inc.Nombre, "etiqueta": inc.Etiqueta, "color": inc.Color,
				"esta_activo": inc.EstaActivo, "tiempo_limite": inc.TiempoLimite, "radio": inc.Radio,
				"version_tags": inc.VersionTags,
				"tags":         []map[string]any{{"id": ids["b"], "nombre": "b", "peso": 1}},
			})
			hecho <- rec.Code
		}()

		select {
		case code := <-hecho:
			t.Fatalf("el PUT terminó (%d) sin esperar la confirmación en curso", code)
		case <-time.After(300 * time.Millisecond):
		}
		if err := tx.Commit(t.Context()); err != nil {
			t.Fatalf("Commit: %v", err)
		}
		if code := <-hecho; code != http.StatusOK {
			t.Fatalf("PUT = %d, quería 200", code)
		}

		if c := uno.conteosReporte(reporte); len(c) != 0 {
			t.Errorf("tags del reporte = %v, quería ninguno", c)
		}
		if p := puntaje(t, reporte); p != 0 {
			t.Errorf("puntaje = %d, quería 0", p)
		}
		if h := historialTags(t, inc.Id); h["reportes_afectados"] != float64(1) {
			t.Errorf("historial tags = %v, quería reportes_afectados 1", h)
		}
	})

	t.Run("sin tags no se tocan", func(t *testing.T) {
		tc := *admin
		tc.t = t
		inc := tc.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{{"nombre": "a", "peso": 2}}})

		rec := tc.actualizarIncidente(http.StatusOK, inc, nil)
		if p := pesosDeTags(decode[httpapi.Incidente](t, rec).Tags); !maps.Equal(p, map[string]int{"a": 2}) {
			t.Fatalf("tags = %v, quería map[a:2]", p)
		}
		if h := historialTags(t, inc.Id); h != nil {
			t.Errorf("historial tags = %v, quería nada", h)
		}
	})

	t.Run("lista vacía elimina todos", func(t *testing.T) {
		tc := *admin
		tc.t = t
		inc := tc.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{{"nombre": "a"}, {"nombre": "b"}}})

		rec := tc.actualizarIncidente(http.StatusOK, inc, []map[string]any{})
		if tags := decode[httpapi.Incidente](t, rec).Tags; len(tags) != 0 {
			t.Fatalf("tags = %v, quería []", nombresDeTags(tags))
		}
	})

	inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{{"nombre": "a"}, {"nombre": "b"}}})
	ids := idsDeTags(inc.Tags)
	otro := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{{"nombre": "x"}}})

	errores := []struct {
		name string
		tags []map[string]any
		want int
	}{
		{name: "id de otro incidente", tags: []map[string]any{{"id": otro.Tags[0].Id, "nombre": "x", "peso": 1}}, want: http.StatusBadRequest},
		{name: "id inexistente", tags: []map[string]any{{"id": 999999, "nombre": "z", "peso": 1}}, want: http.StatusBadRequest},
		{name: "nombres repetidos", tags: []map[string]any{{"id": ids["a"], "nombre": "a", "peso": 1}, {"nombre": "A", "peso": 1}}, want: http.StatusBadRequest},
		{name: "id repetido", tags: []map[string]any{{"id": ids["a"], "nombre": "a", "peso": 1}, {"id": ids["a"], "nombre": "c", "peso": 1}}, want: http.StatusBadRequest},
		{name: "peso 0", tags: []map[string]any{{"id": ids["a"], "nombre": "a", "peso": 0}}, want: http.StatusBadRequest},
		{name: "sin peso", tags: []map[string]any{{"id": ids["a"], "nombre": "a"}}, want: http.StatusBadRequest},
		{name: "peso 1001", tags: []map[string]any{{"id": ids["a"], "nombre": "a", "peso": 1001}}, want: http.StatusBadRequest},
	}
	for _, tt := range errores {
		t.Run(tt.name, func(t *testing.T) {
			tc := *admin
			tc.t = t
			tc.actualizarIncidente(tt.want, inc, tt.tags)
		})
	}

	// Ningún error dejó cambios a medias.
	got := decode[httpapi.Incidente](t, admin.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/v1/incidentes/%d", inc.Id), nil))
	if !maps.Equal(idsDeTags(got.Tags), ids) {
		t.Errorf("tags tras los errores = %v, quería %v", idsDeTags(got.Tags), ids)
	}

	t.Run("ciudadano", func(t *testing.T) {
		ciudadano := newTestClient(t)
		ciudadano.login()
		ciudadano.actualizarIncidente(http.StatusForbidden, inc, []map[string]any{})
	})
}

// TestActualizarIncidente_VersionTags prueba que un PUT armado sobre un
// catálogo que ya cambió (otro admin lo editó, o es el reintento de un PUT
// que ya se aplicó) responde 409 sin tocar nada, en vez de borrar o editar
// tags que el admin no vio.
func TestActualizarIncidente_VersionTags(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{
		{"nombre": "a", "peso": 1}, {"nombre": "b", "peso": 1},
	}})
	ids := idsDeTags(inc.Tags)
	if inc.VersionTags != 0 {
		t.Fatalf("version_tags al crear = %d, quería 0", inc.VersionTags)
	}
	leer := func() httpapi.Incidente {
		t.Helper()
		return decode[httpapi.Incidente](t, admin.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/v1/incidentes/%d", inc.Id), nil))
	}

	// Tags sin version_tags.
	admin.actualizarConVersion(http.StatusBadRequest, inc, nil, []map[string]any{{"id": ids["a"], "nombre": "a", "peso": 1}})

	// Otro admin renombra b -> c con la versión 0.
	otro := newTestClient(t)
	otro.loginComo("admin")
	rec := otro.actualizarConVersion(http.StatusOK, inc, ptrTo(0), []map[string]any{
		{"id": ids["a"], "nombre": "a", "peso": 1}, {"id": ids["b"], "nombre": "c", "peso": 1},
	})
	if v := decode[httpapi.Incidente](t, rec).VersionTags; v != 1 {
		t.Fatalf("version_tags tras el cambio = %d, quería 1", v)
	}

	// El primer admin manda lo que vio (versión 0): antes habría borrado c y
	// recreado b; ahora es 409 y nada cambia.
	admin.actualizarConVersion(http.StatusConflict, inc, ptrTo(0), []map[string]any{
		{"id": ids["a"], "nombre": "a", "peso": 1}, {"nombre": "b", "peso": 1}, {"nombre": "d", "peso": 1},
	})
	if got := idsDeTags(leer().Tags); !maps.Equal(got, map[string]int{"a": ids["a"], "c": ids["b"]}) {
		t.Fatalf("tags tras el 409 = %v, quería a y c sin cambios", got)
	}

	// Reintento de un PUT que ya se aplicó: el segundo es 409 y no duplica nada.
	crearD := []map[string]any{{"id": ids["a"], "nombre": "a", "peso": 1}, {"id": ids["b"], "nombre": "c", "peso": 1}, {"nombre": "d", "peso": 1}}
	admin.actualizarConVersion(http.StatusOK, inc, ptrTo(1), crearD)
	admin.actualizarConVersion(http.StatusConflict, inc, ptrTo(1), crearD)
	actual := leer()
	if len(actual.Tags) != 3 || actual.VersionTags != 2 {
		t.Fatalf("tras el reintento: tags %v, version %d; quería 3 tags y version 2", idsDeTags(actual.Tags), actual.VersionTags)
	}

	// Un PUT con tags que no cambia nada no sube la versión; uno sin tags, tampoco.
	admin.actualizarConVersion(http.StatusOK, inc, ptrTo(2), crearD)
	admin.actualizarConVersion(http.StatusOK, inc, nil, nil)
	if v := leer().VersionTags; v != 2 {
		t.Fatalf("version_tags sin cambios = %d, quería 2", v)
	}

	// POST /tags también cambia el catálogo: la versión anterior ya no sirve.
	admin.expect(http.StatusCreated, http.MethodPost, fmt.Sprintf("/v1/incidentes/%d/tags", inc.Id), []map[string]any{{"nombre": "e"}})
	if v := leer().VersionTags; v != 3 {
		t.Fatalf("version_tags tras POST /tags = %d, quería 3", v)
	}
	admin.actualizarConVersion(http.StatusConflict, inc, ptrTo(2), crearD)

	// Dos PUT a la vez con la misma versión: entra uno y el otro es 409.
	codigos := make(chan int, 2)
	for _, nombre := range []string{"x", "y"} {
		go func() {
			rec := admin.do(http.MethodPut, fmt.Sprintf("/v1/incidentes/%d", inc.Id), map[string]any{
				"nombre": inc.Nombre, "etiqueta": inc.Etiqueta, "color": inc.Color,
				"esta_activo": inc.EstaActivo, "tiempo_limite": inc.TiempoLimite, "radio": inc.Radio,
				"version_tags": 3,
				"tags":         []map[string]any{{"nombre": nombre, "peso": 1}},
			})
			codigos <- rec.Code
		}()
	}
	got := []int{<-codigos, <-codigos}
	slices.Sort(got)
	if !slices.Equal(got, []int{http.StatusOK, http.StatusConflict}) {
		t.Fatalf("PUT concurrentes = %v, quería uno 200 y otro 409", got)
	}
	if tags := leer().Tags; len(tags) != 1 {
		t.Fatalf("tags tras los PUT concurrentes = %v, quería solo el del que entró", idsDeTags(tags))
	}
}

func ptrTo(n int) *int { return &n }

// TestPuntajeSinDesbordamiento prueba la parte 4 de la migración 007: un
// puntaje por encima del máximo de INTEGER se guarda bien al recalcular por
// un cambio de peso y al sumar una confirmación, y la base rechaza un peso
// fuera de 1..1000 aunque no pase por la API.
func TestPuntajeSinDesbordamiento(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{
		{"nombre": "x", "peso": 1}, {"nombre": "y", "peso": 1},
	}})
	ids := idsDeTags(inc.Tags)

	uno := newTestClient(t)
	uno.login()
	reporte := uno.reporteCon(inc.Id)
	uno.confirmar(reporte, ids["x"])

	// Tantas confirmaciones como no se pueden crear en un test: se ajusta el
	// conteo a mano. 3 000 000 × 1000 = 3e9 > 2^31-1.
	const conteo = 3_000_000
	pool := testPool(t)
	if _, err := pool.Exec(t.Context(),
		`UPDATE reporte_tag_counts SET count = $1 WHERE reporte_id = $2 AND tag_id = $3`,
		conteo, reporte, ids["x"]); err != nil {
		t.Fatalf("ajustando conteo: %v", err)
	}

	admin.actualizarIncidente(http.StatusOK, inc, []map[string]any{
		{"id": ids["x"], "nombre": "x", "peso": 1000}, {"id": ids["y"], "nombre": "y", "peso": 1000},
	})
	if got, want := puntaje(t, reporte), int64(conteo)*1000; got != want {
		t.Fatalf("puntaje tras recalcular = %d, quería %d", got, want)
	}

	// La confirmación pasa por el trigger, que también suma en BIGINT.
	uno.confirmar(reporte, ids["x"], ids["y"])
	if got, want := puntaje(t, reporte), int64(conteo)*1000+1000; got != want {
		t.Fatalf("puntaje tras confirmar = %d, quería %d", got, want)
	}

	for _, peso := range []int{0, 1001} {
		_, err := pool.Exec(t.Context(), `UPDATE tags SET peso = $1 WHERE id = $2`, peso, ids["x"])
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.ConstraintName != "tags_peso_rango" {
			t.Errorf("peso %d directo en la base: err = %v, quería violación del CHECK", peso, err)
		}
	}
}

// TestTriggerTagBorradoDirecto prueba la migración 007: borrar un tag
// confirmado directo en la base (sin pasar por la API) ya no falla (antes
// rompía el NOT NULL de reportes_scores o la FK de reporte_tag_counts) y
// descuenta su peso del puntaje.
func TestTriggerTagBorradoDirecto(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{
		{"nombre": "a", "peso": 3}, {"nombre": "b", "peso": 2},
	}})
	ids := idsDeTags(inc.Tags)

	uno := newTestClient(t)
	uno.login()
	dos := newTestClient(t)
	dos.login()
	reporte := uno.reporteCon(inc.Id)
	uno.confirmar(reporte, ids["a"], ids["b"])
	dos.confirmar(reporte, ids["a"])
	if p := puntaje(t, reporte); p != 8 {
		t.Fatalf("puntaje antes = %d, quería 8 (2×3 + 1×2)", p)
	}

	borrar := func(id int) {
		t.Helper()
		if _, err := testPool(t).Exec(t.Context(), `DELETE FROM tags WHERE id = $1`, id); err != nil {
			t.Fatalf("DELETE directo del tag: %v", err)
		}
	}

	borrar(ids["a"])
	if c := uno.conteosReporte(reporte); !maps.Equal(c, map[string]int{"b": 1}) {
		t.Errorf("tags del reporte = %v, quería map[b:1]", c)
	}
	if p := puntaje(t, reporte); p != 2 {
		t.Errorf("puntaje tras borrar a = %d, quería 2", p)
	}

	// Era el único que quedaba: el puntaje vuelve a 0.
	borrar(ids["b"])
	if c := uno.conteosReporte(reporte); len(c) != 0 {
		t.Errorf("tags del reporte = %v, quería ninguno", c)
	}
	if p := puntaje(t, reporte); p != 0 {
		t.Errorf("puntaje tras borrar b = %d, quería 0", p)
	}
}

// TestAgregarTags_LimiteDelCatalogo: el PUT manda el catálogo completo (hasta
// 50 tags), así que agregar tags tampoco puede pasar de 50.
func TestAgregarTags_LimiteDelCatalogo(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")

	lote := func(desde int) []map[string]any {
		tags := make([]map[string]any, 0, 20)
		for i := desde; i < desde+20; i++ {
			tags = append(tags, map[string]any{"nombre": fmt.Sprintf("tag %d", i)})
		}
		return tags
	}
	inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": lote(0)})
	path := fmt.Sprintf("/v1/incidentes/%d/tags", inc.Id)

	admin.expect(http.StatusCreated, http.MethodPost, path, lote(20))
	admin.expect(http.StatusBadRequest, http.MethodPost, path, lote(40)) // serían 60
	admin.expect(http.StatusCreated, http.MethodPost, path, lote(40)[:10])
	admin.expect(http.StatusBadRequest, http.MethodPost, path, []map[string]any{{"nombre": "uno más"}})

	got := decode[httpapi.Incidente](t, admin.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/v1/incidentes/%d", inc.Id), nil))
	if len(got.Tags) != 50 {
		t.Errorf("tags del incidente = %d, quería 50", len(got.Tags))
	}
}

// TestActualizarIncidente_CatalogoDeMasDe50: un catálogo que ya pasaba de
// 50 tags (antes POST /tags solo limitaba 50 por petición) se puede editar
// por PUT sin perder tags, pero no crecer; POST /tags ya no le agrega más.
func TestActualizarIncidente_CatalogoDeMasDe50(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente()})

	// Como lo habría dejado la versión anterior: 60 tags, insertados directo.
	if _, err := testPool(t).Exec(t.Context(),
		`INSERT INTO tags (incidente_id, nombre, peso) SELECT $1, 'tag ' || i, 1 FROM generate_series(1, 60) i`, inc.Id); err != nil {
		t.Fatalf("insertando tags: %v", err)
	}
	leer := func() httpapi.Incidente {
		t.Helper()
		return decode[httpapi.Incidente](t, admin.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/v1/incidentes/%d", inc.Id), nil))
	}
	todos := func(actual httpapi.Incidente) []map[string]any {
		tags := make([]map[string]any, 0, len(actual.Tags))
		for _, tg := range actual.Tags {
			tags = append(tags, map[string]any{"id": tg.Id, "nombre": tg.Nombre, "peso": tg.Peso})
		}
		return tags
	}

	// Editar sin crecer: renombrar uno y cambiar el peso de otro.
	actual := leer()
	tags := todos(actual)
	tags[0]["nombre"], tags[1]["peso"] = "renombrado", 3
	admin.actualizarConVersion(http.StatusOK, inc, &actual.VersionTags, tags)
	if got := leer(); len(got.Tags) != 60 {
		t.Fatalf("tags tras editar = %d, quería 60", len(got.Tags))
	}

	// Crecer a 61: no, y nada cambia.
	actual = leer()
	admin.actualizarConVersion(http.StatusBadRequest, inc, &actual.VersionTags, append(todos(actual), map[string]any{"nombre": "nuevo", "peso": 1}))
	admin.expect(http.StatusBadRequest, http.MethodPost, fmt.Sprintf("/v1/incidentes/%d/tags", inc.Id), []map[string]any{{"nombre": "nuevo"}})
	if got := leer(); len(got.Tags) != 60 || got.VersionTags != actual.VersionTags {
		t.Fatalf("tras crecer: %d tags, version %d; quería 60 y %d", len(got.Tags), got.VersionTags, actual.VersionTags)
	}

	// Bajar a 55 sí.
	admin.actualizarConVersion(http.StatusOK, inc, &actual.VersionTags, todos(actual)[:55])
	if got := leer(); len(got.Tags) != 55 {
		t.Fatalf("tags tras quitar 5 = %d, quería 55", len(got.Tags))
	}
}

// TestBorrarCuenta_EsperaEdicionDelCatalogo: si un admin está cambiando el
// peso de un tag cuando un usuario que lo confirmó borra su cuenta, el
// borrado espera a la edición y descuenta el peso nuevo. Sin esperar,
// restaría el peso anterior sobre el puntaje ya recalculado.
func TestBorrarCuenta_EsperaEdicionDelCatalogo(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "tags": []map[string]any{{"nombre": "a", "peso": 1}}})
	tagID := inc.Tags[0].Id

	uno := newTestClient(t)
	uno.login()
	dos := newTestClient(t)
	dos.login()
	reporte := uno.reporteCon(inc.Id)
	uno.confirmar(reporte, tagID)
	dos.confirmar(reporte, tagID)
	if p := puntaje(t, reporte); p != 2 {
		t.Fatalf("puntaje antes = %d, quería 2", p)
	}

	// Lo mismo que hace el PUT del incidente al subir el peso a 5, sin hacer
	// commit aún: bloquear los tags, cambiar el peso y recalcular.
	tx, err := testPool(t).Begin(t.Context())
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	defer tx.Rollback(t.Context())
	q := sqlc.New(tx)
	if _, err := q.ListTagsByIncidenteIdForUpdate(t.Context(), inc.Id); err != nil {
		t.Fatalf("bloqueando tags: %v", err)
	}
	if _, err := q.UpdateTag(t.Context(), sqlc.UpdateTagParams{ID: tagID, IncidenteID: inc.Id, Nombre: "a", Peso: 5}); err != nil {
		t.Fatalf("cambiando peso: %v", err)
	}
	if _, err := q.RecalcularScoresPorTags(t.Context(), []int{tagID}); err != nil {
		t.Fatalf("recalculando: %v", err)
	}

	hecho := make(chan int, 1)
	go func() { hecho <- dos.do(http.MethodDelete, "/v1/auth/me", nil).Code }()

	select {
	case code := <-hecho:
		t.Fatalf("el borrado de cuenta terminó (%d) sin esperar la edición del catálogo", code)
	case <-time.After(300 * time.Millisecond):
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if code := <-hecho; code != http.StatusNoContent {
		t.Fatalf("DELETE /auth/me = %d, quería 204", code)
	}

	if c := uno.conteosReporte(reporte); !maps.Equal(c, map[string]int{"a": 1}) {
		t.Errorf("tags del reporte = %v, quería map[a:1]", c)
	}
	if p := puntaje(t, reporte); p != 5 {
		t.Errorf("puntaje = %d, quería 5 (la confirmación que queda × peso 5)", p)
	}
}
