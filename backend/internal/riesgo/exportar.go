package riesgo

import (
	"bytes"
	"encoding/csv"
	"strconv"
	"strings"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/exportacion"
	"github.com/xuri/excelize/v2"
)

// Lo común con las demás exportaciones vive en el paquete exportacion; estos
// alias evitan repetir su nombre en todo riesgo.
type (
	Formato = exportacion.Formato
	Archivo = exportacion.Archivo
)

const (
	FormatoCSV  = exportacion.FormatoCSV
	FormatoXLSX = exportacion.FormatoXLSX
)

var zonaTijuana = exportacion.ZonaTijuana

// Columnas que se agregan al exportar; al importar se ignoran.
const (
	ColOrigen  = "Origen"
	ColDataset = "Dataset"
)

// columnasExportadas: las del formato de importación, en su orden, más el
// origen. Sin Personas afectadas ni Fallecidos: los reportes de la app no
// traen esos datos (al importar son opcionales).
var columnasExportadas = []string{
	ColColonia, ColLatitud, ColLongitud, ColFecha, ColCategoria, ColOrigen, ColDataset,
}

// FilaExportada es un reporte histórico, de la app o importado.
type FilaExportada struct {
	Colonia   string
	Latitude  float64
	Longitude float64
	Fecha     time.Time
	Categoria string
	Origen    string // "Reporte" o "Importado"
	Dataset   string // sha256 del archivo; vacío si es un reporte de la app
}

// EscribirCSV en UTF-8 con BOM, para que Excel respete los acentos al abrirlo.
// La fecha va como AAAA-MM-DD. Los textos pasan por exportacion.TextoSeguro.
func EscribirCSV(filas []FilaExportada) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(exportacion.BOM)
	w := csv.NewWriter(&buf)
	if err := w.Write(columnasExportadas); err != nil {
		return nil, err
	}
	for _, f := range filas {
		if err := w.Write([]string{
			exportacion.TextoSeguro(f.Colonia),
			strconv.FormatFloat(f.Latitude, 'f', -1, 64),
			strconv.FormatFloat(f.Longitude, 'f', -1, 64),
			f.Fecha.In(zonaTijuana).Format("2006-01-02"),
			exportacion.TextoSeguro(f.Categoria),
			f.Origen,
			exportacion.TextoSeguro(f.Dataset),
		}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// EscribirXLSX en una hoja "Formato para importación" con la fecha como fecha
// de Excel (mm/aaaa), igual que el formato de importación. Los números quedan
// con 15 dígitos significativos, el límite de Excel (en una coordenada, menos
// de un micrómetro).
func EscribirXLSX(filas []FilaExportada) ([]byte, error) {
	const hoja = "Formato para importación"
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", hoja); err != nil {
		return nil, err
	}
	sw, err := f.NewStreamWriter(hoja)
	if err != nil {
		return nil, err
	}
	formatoFecha := "mm/yyyy"
	estiloFecha, err := f.NewStyle(&excelize.Style{CustomNumFmt: &formatoFecha})
	if err != nil {
		return nil, err
	}

	encabezado := make([]any, len(columnasExportadas))
	for i, c := range columnasExportadas {
		encabezado[i] = c
	}
	if err := sw.SetRow("A1", encabezado); err != nil {
		return nil, err
	}
	for i, fila := range filas {
		celda, err := excelize.CoordinatesToCellName(1, i+2)
		if err != nil {
			return nil, err
		}
		fecha := fila.Fecha.In(zonaTijuana)
		if err := sw.SetRow(celda, []any{
			fila.Colonia,
			fila.Latitude,
			fila.Longitude,
			excelize.Cell{StyleID: estiloFecha, Value: time.Date(fecha.Year(), fecha.Month(), fecha.Day(), 0, 0, 0, 0, time.UTC)},
			fila.Categoria,
			fila.Origen,
			fila.Dataset,
		}); err != nil {
			return nil, err
		}
	}
	if err := sw.Flush(); err != nil {
		return nil, err
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// sinProteccion deshace exportacion.TextoSeguro, para que exportar y volver a
// importar un CSV no cambie el texto. Solo quita el ' si le sigue un carácter
// que TextoSeguro protege: un 'Apóstrofo escrito a mano se queda igual.
func sinProteccion(s string) string {
	if len(s) >= 2 && s[0] == '\'' && (s[1] == '\'' || strings.ContainsRune(exportacion.InicioDeFormula, rune(s[1]))) {
		return s[1:]
	}
	return s
}
