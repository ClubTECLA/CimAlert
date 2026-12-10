package realtime

import "time"

// TipoEvento clasifica el suceso que se empuja por SSE a los frontends.
type TipoEvento string

const (
	// EventoReporteCreado se publica cuando se crea un reporte nuevo.
	EventoReporteCreado TipoEvento = "reporte_creado"
	// EventoReporteEliminado se publica cuando se borra un reporte.
	EventoReporteEliminado TipoEvento = "reporte_eliminado"
	// EventoReporteActualizado se publica cuando cambian tags, histórico,
	// avistamientos u otros campos del reporte.
	EventoReporteActualizado TipoEvento = "reporte_actualizado"
	// EventoReporteEstado se publica cuando cambia el estado del reporte.
	EventoReporteEstado TipoEvento = "reporte_estado_cambiado"
)

// Evento es el mensaje que se serializa a JSON y se envía por SSE.
type Evento struct {
	Tipo      TipoEvento `json:"tipo"`
	ReporteID string     `json:"reporte_id"`
	UserID    string     `json:"user_id,omitempty"`
	Fecha     int64      `json:"fecha"` // unix microsegundos
	Dato      any        `json:"dato,omitempty"`
}

// Publicador es la interfaz que permite publicar eventos al hub SSE.
type Publicador interface {
	Publicar(evt Evento)
}

func AhoraMicro() int64 {
	return time.Now().UnixMicro()
}
