package server_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
)

// importar manda el archivo en el campo file a POST /v1/riesgo/datasets.
func (c *testClient) importar(archivo string, contenido []byte) *httptest.ResponseRecorder {
	c.t.Helper()

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", archivo)
	if err != nil {
		c.t.Fatalf("CreateFormFile() = %v", err)
	}
	fw.Write(contenido)
	w.Close()

	req := httptest.NewRequest(http.MethodPost, "/v1/riesgo/datasets", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	rec := httptest.NewRecorder()
	c.router.ServeHTTP(rec, req)
	return rec
}

func (c *testClient) importarEsperando(want int, archivo string, contenido []byte) *httptest.ResponseRecorder {
	c.t.Helper()
	rec := c.importar(archivo, contenido)
	if rec.Code != want {
		c.t.Fatalf("POST /v1/riesgo/datasets = %d, quería %d: %s", rec.Code, want, rec.Body.String())
	}
	return rec
}

func TestDatasetsHistoricos(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	// Categoría propia del test: filtrando por ella el resultado no depende de
	// lo que hayan creado otros tests. El archivo la nombra en mayúsculas.
	inc := admin.crearIncidente(map[string]any{"nombre": nombreIncidente(), "color": "#3366FF", "esta_activo": true})
	resumen := func(c *testClient) httpapi.ResumenRiesgo {
		return decode[httpapi.ResumenRiesgo](t, c.expect(http.StatusOK, http.MethodGet,
			fmt.Sprintf("/v1/riesgo/resumen?incidente_id=%d", inc.Id), nil))
	}

	// 5 incidentes a menos de 100 m (una zona) y uno lejos; uno sin colonia.
	cat := strings.ToUpper(inc.Nombre)
	archivo := "Colonia;Latitud;Longitud;Mes/año del Incidente;Categoria;Personas afectadas (total);Fallecidos\n" +
		"Colonia Dataset;32,4500;-116,9000;02/2017;" + cat + ";1;1\n" +
		"Colonia Dataset;32,4503;-116,9002;01/2023;" + cat + ";2;\n" +
		"Colonia Dataset;32,4498;-116,8997;08/2023;" + cat + ";21;\n" +
		"Colonia Dataset;32,4502;-116,9004;02/1998;" + cat + ";0;\n" +
		";32,4499;-116,9003;12/2010;" + cat + ";;\n" +
		"Lejos;32,5300;-117,0300;09/2026;" + cat + ";160;\n"

	// El dataset se importa aquí y no dentro de un subtest: los demás lo usan,
	// y con -run se puede correr uno solo (p. ej. TestDatasetsHistoricos/exportar).
	d := decode[httpapi.DatasetHistorico](t, admin.importarEsperando(http.StatusCreated, "lluvias.csv", []byte(archivo)))

	t.Run("importar", func(t *testing.T) {
		tc := *admin
		tc.t = t
		suma := sha256.Sum256([]byte(archivo))
		if d.Sha256 != hex.EncodeToString(suma[:]) || d.Reportes != 6 {
			t.Errorf("dataset = %+v", d)
		}
		// Un solo evento por importación, no uno por reporte.
		if n := contarHistorial(t, "riesgo.importar_dataset", "dataset_historico", d.Sha256); n != 1 {
			t.Errorf("eventos de importar_dataset = %d, quería 1", n)
		}

		// Cada fila es un reporte histórico, oficial y verificado, con las
		// personas afectadas como avistamientos y la colonia en la dirección;
		// tiene su location y su puntos_origen, y no está en users_reports.
		var (
			reportes, oficiales, conPunto, enUsuarios, avistamientos21 int
			direccion                                                  string
		)
		err := testPool(t).QueryRow(t.Context(), `
			SELECT count(*),
			       count(*) FILTER (WHERE r.es_historico AND r.es_oficial AND r.estado_actual = 'Verificado'),
			       count(p.reporte_id),
			       (SELECT count(*) FROM users_reports u JOIN dataset_historico x ON x.reporte_id = u.reporte_id WHERE x.sha256 = $1),
			       count(*) FILTER (WHERE r.avistamientos = 21),
			       max(r.direccion) FILTER (WHERE r.avistamientos = 21)
			FROM dataset_historico d
			JOIN reporte r ON r.id = d.reporte_id
			LEFT JOIN puntos_origen p ON p.reporte_id = r.id
			WHERE d.sha256 = $1`, d.Sha256).Scan(&reportes, &oficiales, &conPunto, &enUsuarios, &avistamientos21, &direccion)
		if err != nil {
			t.Fatal(err)
		}
		if reportes != 6 || oficiales != 6 || conPunto != 6 || enUsuarios != 0 || avistamientos21 != 1 || direccion != " · Colonia Dataset" {
			t.Errorf("reportes = %d, oficiales = %d, con punto = %d, en users_reports = %d, con 21 = %d, direccion = %q",
				reportes, oficiales, conPunto, enUsuarios, avistamientos21, direccion)
		}

		res := resumen(&tc)
		if res.TotalHistoricos != 6 || res.VersionModelo != 2 {
			t.Errorf("total_historicos = %d, version_modelo = %d, quería 6 y 2", res.TotalHistoricos, res.VersionModelo)
		}
		if len(res.Zonas) != 1 || res.Zonas[0].Reportes != 5 || res.Zonas[0].Nombre != "Colonia Dataset" {
			t.Errorf("zonas = %+v, quería una de 5 en Colonia Dataset", res.Zonas)
		}
		// Por peso: Colonia Dataset (4 incidentes, ≈ 8.9) antes que Lejos (1
		// incidente con 160 afectados, 1 + ln 161 ≈ 6.1).
		if len(res.Colonias) != 2 || res.Colonias[0].Nombre != "Colonia Dataset" || res.Colonias[0].Reportes != 4 {
			t.Errorf("colonias = %+v", res.Colonias)
		}

		mapa := decode[httpapi.MapaCalor](t, tc.expect(http.StatusOK, http.MethodGet,
			fmt.Sprintf("/v1/riesgo/mapa-calor?min_lat=32.44&max_lat=32.46&min_lng=-116.91&max_lng=-116.89&zoom=13&incidente_id=%d", inc.Id), nil))
		total := 0
		for _, c := range mapa.Celdas {
			total += c.Reportes
		}
		if total != 5 {
			t.Errorf("reportes en las celdas = %d, quería 5", total)
		}

		// El periodo filtra por el mes del incidente.
		desde := decode[httpapi.ResumenRiesgo](t, tc.expect(http.StatusOK, http.MethodGet,
			fmt.Sprintf("/v1/riesgo/resumen?incidente_id=%d&desde=2023-01-01T00:00:00Z", inc.Id), nil))
		if desde.TotalHistoricos != 3 {
			t.Errorf("desde 2023: total_historicos = %d, quería 3", desde.TotalHistoricos)
		}
	})

	t.Run("listar", func(t *testing.T) {
		tc := *admin
		tc.t = t
		ds := decode[[]httpapi.DatasetHistorico](t, tc.expect(http.StatusOK, http.MethodGet, "/v1/riesgo/datasets", nil))
		if !slices.ContainsFunc(ds, func(x httpapi.DatasetHistorico) bool { return x.Sha256 == d.Sha256 && x.Reportes == 6 }) {
			t.Errorf("el dataset importado no aparece en la lista")
		}
	})

	t.Run("el mismo archivo no se importa dos veces", func(t *testing.T) {
		tc := *admin
		tc.t = t
		tc.importarEsperando(http.StatusConflict, "otra-vez.csv", []byte(archivo))
	})

	t.Run("dos importaciones simultáneas del mismo archivo", func(t *testing.T) {
		tc := *admin
		tc.t = t
		// sha256 no es único en la tabla: el lock por archivo hace que una
		// espere a la otra y responda 409.
		nuevo := "Latitud,Longitud,Fecha,Categoria\n32.45,-116.9,2019-05," + inc.Nombre + "\n"
		codigos := make(chan int, 2)
		var wg sync.WaitGroup
		for range 2 {
			wg.Go(func() { codigos <- tc.importar("simultaneo.csv", []byte(nuevo)).Code })
		}
		wg.Wait()
		close(codigos)
		var got []int
		for c := range codigos {
			got = append(got, c)
		}
		slices.Sort(got)
		if !slices.Equal(got, []int{http.StatusCreated, http.StatusConflict}) {
			t.Fatalf("códigos = %v, quería un 201 y un 409", got)
		}
		suma := sha256.Sum256([]byte(nuevo))
		tc.expect(http.StatusNoContent, http.MethodDelete, "/v1/riesgo/datasets/"+hex.EncodeToString(suma[:]), nil)
	})

	t.Run("filas inválidas", func(t *testing.T) {
		tc := *admin
		tc.t = t
		// La fila 4 está en San Diego: coordenadas válidas, fuera de Baja California.
		malo := "Latitud,Longitud,Fecha,Categoria\n32.45,-116.9,2023-01," + inc.Nombre + "\n32.45,-116.9,,Otro\n" +
			"32.7157,-117.1611,2023-01," + inc.Nombre + "\n"
		res := decode[httpapi.ErrorImportacion](t, tc.importarEsperando(http.StatusUnprocessableEntity, "malo.csv", []byte(malo)))
		want := []httpapi.ErrorFilaImportacion{
			{Fila: 3, Columna: "Mes/año del Incidente", Mensaje: "falta la fecha"},
			{Fila: 3, Columna: "Categoria", Mensaje: `la categoría "Otro" no existe en el catálogo`},
			{Fila: 4, Columna: "", Mensaje: "la ubicación está fuera de la zona permitida (Baja California)"},
		}
		if res.TotalErrores != 3 || !slices.Equal(res.Errores, want) {
			t.Errorf("errores = %+v (total %d)", res.Errores, res.TotalErrores)
		}
		// No se importó nada, ni siquiera la fila buena.
		if r := resumen(&tc); r.TotalHistoricos != 6 {
			t.Errorf("total_historicos = %d tras un archivo inválido, quería 6", r.TotalHistoricos)
		}
	})

	t.Run("archivo sin el formato", func(t *testing.T) {
		tc := *admin
		tc.t = t
		rec := tc.importarEsperando(http.StatusBadRequest, "x.csv", []byte("Colonia,Lat\nCentro,32\n"))
		if msg := decode[httpapi.ErrorResponse](t, rec).Message; !strings.Contains(msg, "faltan columnas del formato") {
			t.Errorf("message = %q", msg)
		}
		tc.importarEsperando(http.StatusRequestEntityTooLarge, "grande.csv", bytes.Repeat([]byte("a"), 1<<20))
	})

	t.Run("exportar", func(t *testing.T) {
		tc := *admin
		tc.t = t
		// Un reporte de la app marcado a mano también se exporta, junto con los importados.
		r := decode[httpapi.Reporte](t, tc.expect(http.StatusCreated, http.MethodPost, "/v1/reportes", map[string]any{
			"incidente_id": inc.Id, "latitude": 32.4501, "longitude": -116.9001, "direccion": "Calle 1 · Colonia Reporte",
		}))
		tc.expect(http.StatusOK, http.MethodPut, "/v1/reportes/"+r.Id.String()+"/historico", nil)

		rec := tc.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/v1/riesgo/exportar?incidente_id=%d", inc.Id), nil)
		if ct, cd := rec.Header().Get("Content-Type"), rec.Header().Get("Content-Disposition"); ct != "text/csv" ||
			!strings.HasPrefix(cd, `attachment; filename="riesgo-historico-`) {
			t.Errorf("Content-Type = %q, Content-Disposition = %q", ct, cd)
		}
		filas, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(rec.Body.Bytes(), []byte("\xEF\xBB\xBF")))).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		// Sin Personas afectadas ni Fallecidos.
		if len(filas) != 8 || strings.Join(filas[0], "|") != "Colonia|Latitud|Longitud|Mes/año del Incidente|Categoria|Origen|Dataset" {
			t.Fatalf("CSV = %v, quería encabezado + 7 filas", filas)
		}
		// Ordenado por fecha: el primero es el de 1998.
		if got := strings.Join(filas[1], "|"); got != "Colonia Dataset|32.4502|-116.9004|1998-02-01|"+inc.Etiqueta+"|Importado|"+d.Sha256 {
			t.Errorf("primera fila = %s", got)
		}
		origenes := map[string]int{}
		for _, f := range filas[1:] {
			origenes[f[5]]++
			if f[5] == "Reporte" && (f[0] != "Colonia Reporte" || f[6] != "") {
				t.Errorf("fila del reporte = %v", f)
			}
		}
		if origenes["Importado"] != 6 || origenes["Reporte"] != 1 {
			t.Errorf("origenes = %v, quería 6 importados y 1 reporte", origenes)
		}

		x := tc.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/v1/riesgo/exportar?formato=xlsx&incidente_id=%d", inc.Id), nil)
		if ct := x.Header().Get("Content-Type"); ct != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" || !bytes.HasPrefix(x.Body.Bytes(), []byte("PK")) {
			t.Errorf("xlsx: Content-Type = %q", ct)
		}
		tc.expect(http.StatusBadRequest, http.MethodGet, "/v1/riesgo/exportar?formato=pdf", nil)

		// Lo exportado se vuelve a importar (es otro archivo: lleva el reporte).
		re := decode[httpapi.DatasetHistorico](t, tc.importarEsperando(http.StatusCreated, "exportado.xlsx", x.Body.Bytes()))
		if re.Reportes != 7 {
			t.Errorf("reimportado: reportes = %d, quería 7", re.Reportes)
		}
		tc.expect(http.StatusNoContent, http.MethodDelete, "/v1/riesgo/datasets/"+re.Sha256, nil)
		tc.expect(http.StatusOK, http.MethodDelete, "/v1/reportes/"+r.Id.String()+"/historico", nil)
	})

	t.Run("roles", func(t *testing.T) {
		/* 		ciudadano := newTestClient(t)
		   		ciudadano.login()
		   		ciudadano.expect(http.StatusForbidden, http.MethodGet, "/v1/riesgo/datasets", nil)
		   		ciudadano.expect(http.StatusForbidden, http.MethodGet, "/v1/riesgo/exportar", nil)
		   		ciudadano.expect(http.StatusForbidden, http.MethodDelete, "/v1/riesgo/datasets/"+d.Sha256, nil)
		   		if rec := ciudadano.importar("a.csv", []byte(archivo)); rec.Code != http.StatusForbidden {
		   			t.Errorf("ciudadano importando = %d, quería 403", rec.Code)
		   		} */
		for _, rol := range []string{"moderador", "analista", "proteccion_civil", "rescatista"} {
			c := newTestClient(t)
			c.loginComo(rol)
			c.expect(http.StatusOK, http.MethodGet, "/v1/riesgo/datasets", nil)
			c.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/v1/riesgo/exportar?incidente_id=%d", inc.Id), nil)
		}
		analista := newTestClient(t)
		analista.loginComo("analista")
		otro := "Latitud,Longitud,Fecha,Categoria\n32.45,-116.9,2023-01," + inc.Nombre + "\n"
		od := decode[httpapi.DatasetHistorico](t, analista.importarEsperando(http.StatusCreated, "analista.csv", []byte(otro)))
		analista.expect(http.StatusNoContent, http.MethodDelete, "/v1/riesgo/datasets/"+od.Sha256, nil)
	})

	t.Run("eliminar", func(t *testing.T) {
		tc := *admin
		tc.t = t
		tc.expect(http.StatusNoContent, http.MethodDelete, "/v1/riesgo/datasets/"+d.Sha256, nil)
		if n := contarHistorial(t, "riesgo.eliminar_dataset", "dataset_historico", d.Sha256); n != 1 {
			t.Errorf("eventos de eliminar_dataset = %d, quería 1", n)
		}
		if r := resumen(&tc); r.TotalHistoricos != 0 {
			t.Errorf("total_historicos = %d tras borrar el dataset, quería 0", r.TotalHistoricos)
		}
		// Con los reportes se fueron sus location, puntos_origen y renglones de dataset_historico.
		var quedan int
		if err := testPool(t).QueryRow(t.Context(), `
			SELECT (SELECT count(*) FROM dataset_historico WHERE sha256 = $1)
			     + (SELECT count(*) FROM location l JOIN reporte r ON r.id = l.reporte_id WHERE r.incidente_id = $2 AND r.direccion LIKE ' · %')
			     + (SELECT count(*) FROM puntos_origen p JOIN reporte r ON r.id = p.reporte_id WHERE r.incidente_id = $2 AND r.direccion LIKE ' · %')`,
			d.Sha256, inc.Id).Scan(&quedan); err != nil {
			t.Fatal(err)
		}
		if quedan != 0 {
			t.Errorf("quedaron %d filas del dataset borrado", quedan)
		}
		tc.expect(http.StatusNotFound, http.MethodDelete, "/v1/riesgo/datasets/"+d.Sha256, nil)
		tc.expect(http.StatusNotFound, http.MethodDelete, "/v1/riesgo/datasets/"+strings.Repeat("0", 64), nil)
		tc.expect(http.StatusBadRequest, http.MethodDelete, "/v1/riesgo/datasets/no-es-sha256", nil)
		tc.expect(http.StatusBadRequest, http.MethodDelete, "/v1/riesgo/datasets/"+strings.ToUpper(d.Sha256), nil)
		// Borrado, el mismo archivo se puede volver a importar.
		again := decode[httpapi.DatasetHistorico](t, tc.importarEsperando(http.StatusCreated, "lluvias.csv", []byte(archivo)))
		tc.expect(http.StatusNoContent, http.MethodDelete, "/v1/riesgo/datasets/"+again.Sha256, nil)
	})
}
