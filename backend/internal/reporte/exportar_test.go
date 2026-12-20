package reporte

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

// filasExportar son dos reportes: uno normal a las 00:30 en Tijuana en horario
// de verano (UTC-7), y uno sin dirección, oficial e histórico, en invierno.
func filasExportar(direccion string) []sqlc.ListReportesExportarRow {
	return []sqlc.ListReportesExportarRow{
		{
			ID: uuid.MustParse("d0000000-0000-0000-0000-000000000001"), CreatedAt: time.Date(2026, 6, 1, 7, 30, 15, 0, time.UTC),
			Categoria: "Inundación", EstadoActual: sqlc.EstadoPendiente, Direccion: &direccion,
			Latitude: 32.5149, Longitude: -117.0382, Avistamientos: 3,
		},
		{
			ID: uuid.MustParse("d0000000-0000-0000-0000-000000000002"), CreatedAt: time.Date(2026, 1, 15, 20, 5, 0, 0, time.UTC),
			Categoria: "Socavón", EstadoActual: sqlc.EstadoResuelto, Latitude: 32.5, Longitude: -117, EsOficial: true, EsHistorico: true,
		},
	}
}

func TestEscribirCSV(t *testing.T) {
	contenido, err := escribirCSV(filasExportar("Calle 1, Núm. 5 · Centro"))
	if err != nil {
		t.Fatalf("escribirCSV() error = %v, want nil", err)
	}
	want := "\xEF\xBB\xBFID,Fecha (hora de Tijuana),Categoría,Estado,Dirección,Latitud,Longitud,Avistamientos,Oficial,Histórico\n" +
		"d0000000-0000-0000-0000-000000000001,2026-06-01 00:30,Inundación,Pendiente,\"Calle 1, Núm. 5 · Centro\",32.5149,-117.0382,3,No,No\n" +
		"d0000000-0000-0000-0000-000000000002,2026-01-15 12:05,Socavón,Resuelto,,32.5,-117,0,Sí,Sí\n"
	if string(contenido) != want {
		t.Errorf("escribirCSV() =\n%s\nwant\n%s", contenido, want)
	}
}

// La dirección la escribe el ciudadano: una que Excel tomaría como fórmula
// lleva ' adelante. Las coordenadas negativas no se tocan: son números.
func TestEscribirCSV_TextoQueSeriaFormula(t *testing.T) {
	contenido, err := escribirCSV(filasExportar("=1+1"))
	if err != nil {
		t.Fatalf("escribirCSV() error = %v, want nil", err)
	}
	if want := ",'=1+1,32.5149,-117.0382,"; !strings.Contains(string(contenido), want) {
		t.Errorf("escribirCSV() = %s, want que contenga %q", contenido, want)
	}
}

func TestEscribirXLSX(t *testing.T) {
	contenido, err := escribirXLSX(filasExportar("=1+1"))
	if err != nil {
		t.Fatalf("escribirXLSX() error = %v, want nil", err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(contenido))
	if err != nil {
		t.Fatalf("abriendo el xlsx: %v", err)
	}
	defer f.Close()

	filas, err := f.GetRows("Reportes")
	if err != nil {
		t.Fatalf("GetRows() error = %v, want nil", err)
	}
	want := []string{
		strings.Join(columnasExportadas, "|"),
		"d0000000-0000-0000-0000-000000000001|2026-06-01 00:30|Inundación|Pendiente|=1+1|32.5149|-117.0382|3|No|No",
		"d0000000-0000-0000-0000-000000000002|2026-01-15 12:05|Socavón|Resuelto||32.5|-117|0|Sí|Sí",
	}
	if len(filas) != len(want) {
		t.Fatalf("escribirXLSX() = %d filas, want %d", len(filas), len(want))
	}
	for i := range want {
		if got := strings.Join(filas[i], "|"); got != want[i] {
			t.Errorf("fila %d = %s, want %s", i+1, got, want[i])
		}
	}
	// En el .xlsx el texto va como texto: no es una fórmula ni necesita el '.
	if formula, err := f.GetCellFormula("Reportes", "E2"); err != nil || formula != "" {
		t.Errorf("E2 tiene la fórmula %q (error %v), want ninguna", formula, err)
	}
}
