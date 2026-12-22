package reporte

import (
	"bytes"
	"encoding/csv"
	"strconv"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/exportacion"
	"github.com/xuri/excelize/v2"
)

// LimiteExportar es cuántos reportes caben en una exportación. El archivo se
// arma completo en memoria; con más, se pide acotar el filtro en vez de
// entregar un archivo cortado.
const LimiteExportar = 50_000

// FiltroExportar es qué reportes se exportan. Una lista vacía o una fecha nil
// significan "sin filtro".
type FiltroExportar struct {
	IncidenteIDs []int
	// ExcluirIncidenteIDs deja fuera esos tipos y no toca los demás, incluidos
	// los que quien pide todavía no conoce.
	ExcluirIncidenteIDs []int
	Estados             []sqlc.Estado
	Desde               *time.Time
	Hasta               *time.Time
	SoloOficiales       bool
	IncluirHistoricos   bool
}

// columnasExportadas son las del archivo. Nada que identifique a un usuario
// (ids, correos, nombres), ni comentarios ni rutas de fotos.
var columnasExportadas = []string{
	"ID", "Fecha (hora de Tijuana)", "Categoría", "Estado", "Dirección",
	"Latitud", "Longitud", "Avistamientos", "Oficial", "Histórico",
}

// escribirCSV en UTF-8 con BOM. La fecha va como AAAA-MM-DD HH:MM. Los textos
// libres pasan por exportacion.TextoSeguro.
func escribirCSV(filas []sqlc.ListReportesExportarRow) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(exportacion.BOM)
	w := csv.NewWriter(&buf)
	if err := w.Write(columnasExportadas); err != nil {
		return nil, err
	}
	for _, f := range filas {
		if err := w.Write([]string{
			f.ID.String(),
			f.CreatedAt.In(exportacion.ZonaTijuana).Format("2006-01-02 15:04"),
			exportacion.TextoSeguro(f.Categoria),
			etiquetaEstado(f.EstadoActual),
			exportacion.TextoSeguro(textoDe(f.Direccion)),
			strconv.FormatFloat(f.Latitude, 'f', -1, 64),
			strconv.FormatFloat(f.Longitude, 'f', -1, 64),
			strconv.Itoa(f.Avistamientos),
			siNo(f.EsOficial),
			siNo(f.EsHistorico),
		}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// escribirXLSX en una hoja "Reportes", con la fecha como fecha de Excel para
// que se pueda ordenar y filtrar.
func escribirXLSX(filas []sqlc.ListReportesExportarRow) ([]byte, error) {
	const hoja = "Reportes"
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", hoja); err != nil {
		return nil, err
	}
	sw, err := f.NewStreamWriter(hoja)
	if err != nil {
		return nil, err
	}
	formatoFecha := "yyyy-mm-dd hh:mm"
	estiloFecha, err := f.NewStyle(&excelize.Style{CustomNumFmt: &formatoFecha})
	if err != nil {
		return nil, err
	}
	// Con el ancho por defecto, Excel muestra la fecha como ########.
	if err := sw.SetColWidth(1, len(columnasExportadas), 18); err != nil {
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
		if err := sw.SetRow(celda, []any{
			fila.ID.String(),
			excelize.Cell{StyleID: estiloFecha, Value: horaLocal(fila.CreatedAt)},
			fila.Categoria,
			etiquetaEstado(fila.EstadoActual),
			textoDe(fila.Direccion),
			fila.Latitude,
			fila.Longitude,
			fila.Avistamientos,
			siNo(fila.EsOficial),
			siNo(fila.EsHistorico),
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

// horaLocal devuelve la hora de Tijuana etiquetada como UTC: Excel no guarda
// zona horaria, así que la celda debe llevar directamente la hora local.
func horaLocal(t time.Time) time.Time {
	l := t.In(exportacion.ZonaTijuana)
	return time.Date(l.Year(), l.Month(), l.Day(), l.Hour(), l.Minute(), l.Second(), 0, time.UTC)
}

// etiquetaEstado es el nombre con el que la web y la app muestran el estado
// (ESTADO_LABELS en la web): Pendiente se ve como "Recibido" y los demás
// conservan su nombre.
func etiquetaEstado(e sqlc.Estado) string {
	if e == sqlc.EstadoPendiente {
		return "Recibido"
	}
	return string(e)
}

func textoDe(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func siNo(b bool) string {
	if b {
		return "Sí"
	}
	return "No"
}
