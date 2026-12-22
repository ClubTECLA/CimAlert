package server_test

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/xuri/excelize/v2"
)

func TestExportarReportes(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	// Categorías propias del test: filtrando por ellas el resultado no depende
	// de lo que hayan creado otros tests.
	inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "color": "#3366FF", "esta_activo": true})
	otra := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "color": "#3366FF", "esta_activo": true})

	// crear devuelve el id del reporte, con la fecha puesta directo en la base.
	crear := func(incidenteID int, fecha string, oficial bool) string {
		r := decode[httpapi.Reporte](t, admin.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", map[string]any{
			"incidente_id": incidenteID, "latitude": 32.4501, "longitude": -116.9001, "es_oficial": oficial, "direccion": "=1+1 · Centro",
		}))
		if _, err := testPool(t).Exec(t.Context(), `UPDATE reporte SET created_at = $1 WHERE id = $2`, fecha, r.Id); err != nil {
			t.Fatalf("poniendo la fecha: %v", err)
		}
		return r.Id.String()
	}
	junio := crear(inc.Id, "2026-06-01T07:30:00Z", false) // 00:30 en Tijuana
	julio := crear(inc.Id, "2026-07-01T12:00:00Z", true)
	agosto := crear(inc.Id, "2026-08-01T12:00:00Z", false)
	historico := crear(inc.Id, "2026-09-01T12:00:00Z", false)
	deOtra := crear(otra.Id, "2026-05-01T12:00:00Z", false)
	admin.expect(http.StatusOK, http.MethodPatch, "/v1/reportes/"+agosto+"/estado", map[string]any{"estado": "Resuelto"})
	admin.expect(http.StatusOK, http.MethodPut, "/v1/reportes/"+historico+"/historico", nil)

	// Nada de esto debe salir en el archivo.
	const comentario = "comentario-que-no-se-exporta"
	admin.expect(http.StatusCreated, http.MethodPost, "/v1/reportes/"+junio+"/comentarios", map[string]any{"comentario": comentario})

	ruta := func(query string) string {
		return fmt.Sprintf("/v1/reportes/exportar?incidente_id=%d%s", inc.Id, query)
	}
	leerCSV := func(t *testing.T, c *testClient, path string) [][]string {
		t.Helper()
		tc := *c
		tc.t = t
		rec := tc.expect(http.StatusOK, http.MethodGet, path, nil)
		filas, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(rec.Body.Bytes(), []byte("\xEF\xBB\xBF")))).ReadAll()
		if err != nil {
			t.Fatalf("leyendo el CSV: %v", err)
		}
		return filas
	}

	t.Run("csv", func(t *testing.T) {
		tc := *admin
		tc.t = t
		var antes, despues int
		contar := func(n *int) {
			if err := testPool(t).QueryRow(t.Context(), `SELECT count(*) FROM historial`).Scan(n); err != nil {
				t.Fatal(err)
			}
		}
		contar(&antes)
		rec := tc.expect(http.StatusOK, http.MethodGet, ruta(""), nil)
		contar(&despues)
		if antes != despues {
			t.Errorf("exportar escribió en el historial: %d eventos, quería %d", despues, antes)
		}
		if ct, cd := rec.Header().Get("Content-Type"), rec.Header().Get("Content-Disposition"); ct != "text/csv" ||
			!strings.HasPrefix(cd, `attachment; filename="reportes-`) || !strings.HasSuffix(cd, `.csv"`) {
			t.Errorf("Content-Type = %q, Content-Disposition = %q", ct, cd)
		}
		if !bytes.HasPrefix(rec.Body.Bytes(), []byte("\xEF\xBB\xBF")) {
			t.Error("el CSV no empieza con BOM")
		}
		for _, privado := range []string{comentario, "tester", "@example.com"} {
			if strings.Contains(rec.Body.String(), privado) {
				t.Errorf("el CSV contiene %q", privado)
			}
		}

		filas := leerCSV(t, admin, ruta(""))
		if got := strings.Join(filas[0], "|"); got != "ID|Fecha (hora de Tijuana)|Categoría|Estado|Dirección|Latitud|Longitud|Avistamientos|Oficial|Histórico" {
			t.Errorf("encabezado = %s", got)
		}
		// El estado es el de la base: se lee de ahí y no se escribe a mano.
		var estado string
		if err := testPool(t).QueryRow(t.Context(), `SELECT estado_actual::text FROM reporte WHERE id = $1`, junio).Scan(&estado); err != nil {
			t.Fatal(err)
		}
		// En el archivo, Pendiente lleva el nombre que muestra la web.
		if estado == "Pendiente" {
			estado = "Recibido"
		}
		want := junio + "|2026-06-01 00:30|" + inc.Etiqueta + "|" + estado + "|'=1+1 · Centro|32.4501|-116.9001|0|No|No"
		if got := strings.Join(filas[len(filas)-1], "|"); got != want {
			t.Errorf("última fila = %s, quería %s", got, want)
		}
	})

	// Del más reciente al más antiguo, y sin históricos si no se piden.
	t.Run("filtros", func(t *testing.T) {
		for _, tt := range []struct {
			nombre, query string
			want          []string
		}{
			{"sin filtro", "", []string{agosto, julio, junio}},
			{"con históricos", "&incluir_historicos=true", []string{historico, agosto, julio, junio}},
			{"dos categorías", fmt.Sprintf("&incidente_id=%d", otra.Id), []string{agosto, julio, junio, deOtra}},
			{"excluir una categoría", fmt.Sprintf("&incidente_id=%d&excluir_incidente_id=%d", otra.Id, inc.Id), []string{deOtra}},
			{"excluir otra no quita nada", fmt.Sprintf("&excluir_incidente_id=%d", otra.Id), []string{agosto, julio, junio}},
			{"estado", "&estado=Resuelto", []string{agosto}},
			{"dos estados", "&estado=Resuelto&estado=Descartado", []string{agosto}},
			{"solo oficiales", "&solo_oficiales=true", []string{julio}},
			{"desde (inclusive)", "&desde=" + url.QueryEscape("2026-07-01T12:00:00Z"), []string{agosto, julio}},
			{"hasta (inclusive)", "&hasta=" + url.QueryEscape("2026-07-01T12:00:00Z"), []string{julio, junio}},
			{"ninguno", "&estado=Descartado", []string{}},
		} {
			t.Run(tt.nombre, func(t *testing.T) {
				got := []string{}
				for _, f := range leerCSV(t, admin, ruta(tt.query))[1:] {
					got = append(got, f[0])
				}
				if !slices.Equal(got, tt.want) {
					t.Errorf("ids = %v, quería %v", got, tt.want)
				}
			})
		}
	})

	t.Run("xlsx", func(t *testing.T) {
		tc := *admin
		tc.t = t
		rec := tc.expect(http.StatusOK, http.MethodGet, ruta("&formato=xlsx"), nil)
		if ct, cd := rec.Header().Get("Content-Type"), rec.Header().Get("Content-Disposition"); ct != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" || !strings.HasSuffix(cd, `.xlsx"`) {
			t.Errorf("Content-Type = %q, Content-Disposition = %q", ct, cd)
		}
		f, err := excelize.OpenReader(rec.Body)
		if err != nil {
			t.Fatalf("abriendo el xlsx: %v", err)
		}
		defer f.Close()
		if filas, err := f.GetRows("Reportes"); err != nil || len(filas) != 4 {
			t.Errorf("filas = %v (error %v), quería encabezado + 3", filas, err)
		}
	})

	t.Run("datos inválidos", func(t *testing.T) {
		tc := *admin
		tc.t = t
		for _, query := range []string{
			"&formato=pdf",
			"&estado=Inventado",
			"&incidente_id=99999999999",
			"&desde=ayer",
			"&desde=2026-02-01T00:00:00Z&hasta=2026-01-01T00:00:00Z",
		} {
			tc.expect(http.StatusBadRequest, http.MethodGet, ruta(query), nil)
		}
	})

	t.Run("roles", func(t *testing.T) {
		newTestClient(t).expect(http.StatusUnauthorized, http.MethodGet, ruta(""), nil)
		ciudadano := newTestClient(t)
		ciudadano.login()
		ciudadano.expect(http.StatusForbidden, http.MethodGet, ruta(""), nil)
		for _, rol := range []string{"moderador", "analista", "proteccion_civil", "rescatista"} {
			c := newTestClient(t)
			c.loginComo(rol)
			c.expect(http.StatusOK, http.MethodGet, ruta(""), nil)
		}
	})
}
