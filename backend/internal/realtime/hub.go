package realtime

import (
	"log/slog"
	"sync"
)

// Hub distribuye eventos SSE a los clientes conectados. Es seguro para uso
// concurrente: varios handlers de reportes publican mientras muchos clientes
// escuchan.
type Hub struct {
	mu       sync.RWMutex
	clientes map[chan Evento]struct{}
}

// NewHub crea un hub vacío.
func NewHub() *Hub {
	return &Hub{clientes: make(map[chan Evento]struct{})}
}

// Registrar agrega un cliente y devuelve su canal de eventos. El llamador
// debe invocar Desregistrar cuando el cliente se desconecte.
func (h *Hub) Registrar() chan Evento {
	ch := make(chan Evento, 8)
	h.mu.Lock()
	h.clientes[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

// Desregistrar remueve un cliente y cierra su canal.
func (h *Hub) Desregistrar(ch chan Evento) {
	h.mu.Lock()
	delete(h.clientes, ch)
	close(ch)
	h.mu.Unlock()
}

// Publicar implementa Publicador: envía el evento a todos los clientes
// conectados. No bloquea si un cliente está lento (se descarta el evento).
func (h *Hub) Publicar(evt Evento) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.clientes {
		select {
		case ch <- evt:
		default:
			slog.Warn("canal SSE lleno, se descarta evento", "tipo", evt.Tipo)
		}
	}
}
