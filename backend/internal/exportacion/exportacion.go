// Package exportacion tiene lo común de los archivos CSV y XLSX que descarga
// el panel web: los formatos, la zona horaria de las fechas y la protección
// contra fórmulas. Las columnas las pone cada funcionalidad. No importa a
// ninguna.
package exportacion

import (
	"strings"
	"time"
	// La imagen de Alpine no trae la base de zonas horarias: se embebe para
	// que America/Tijuana tenga su horario de verano.
	_ "time/tzdata"
)

// Formato del archivo exportado.
type Formato string

const (
	FormatoCSV  Formato = "csv"
	FormatoXLSX Formato = "xlsx"
)

// Content-Type de cada formato.
const (
	ContentTypeCSV  = "text/csv"
	ContentTypeXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
)

// BOM va al inicio de un CSV en UTF-8 para que Excel respete los acentos al
// abrirlo.
const BOM = "\xEF\xBB\xBF"

// Archivo exportado.
type Archivo struct {
	Nombre      string
	ContentType string
	Contenido   []byte
}

// ZonaTijuana para escribir las fechas en hora local. Con una zona fija de
// UTC-8, un reporte de las 00:30 en horario de verano saldría con el día
// anterior.
var ZonaTijuana = func() *time.Location {
	loc, err := time.LoadLocation("America/Tijuana")
	if err != nil {
		panic(err) // no pasa: time/tzdata va embebido
	}
	return loc
}()

// InicioDeFormula son los caracteres con los que una hoja de cálculo toma una
// celda de CSV como fórmula.
const InicioDeFormula = "=+-@\t\r"

// TextoSeguro antepone ' a un texto que una hoja de cálculo tomaría como
// fórmula: la dirección la escribe el ciudadano, y "=HYPERLINK(...)" se
// ejecutaría al abrir el CSV. También a uno que ya empieza con ', para que se
// distinga de la protección: -Norte sale como '-Norte, y '-Norte sale con dos
// apóstrofos. En el .xlsx no hace falta: los textos se guardan como texto.
func TextoSeguro(s string) string {
	if s != "" && (s[0] == '\'' || strings.ContainsRune(InicioDeFormula, rune(s[0]))) {
		return "'" + s
	}
	return s
}
