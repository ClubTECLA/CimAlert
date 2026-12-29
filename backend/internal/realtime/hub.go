package realtime

import (
	"log/slog"
	"sync"

	"github.com/google/uuid"
)

// Hub distribuye eventos SSE a los clientes conectados. Es seguro para uso
// concurrente: varios handlers de reportes publican mientras muchos clientes
// escuchan.
type Hub struct {
	mu       sync.RWMutex
	clientes map[chan Evento]uuid.UUID // de quién es cada conexión
}

// NewHub crea un hub vacío.
func NewHub() *Hub {
	return &Hub{clientes: make(map[chan Evento]uuid.UUID)}
}

// Registrar agrega un cliente de userID y devuelve su canal de eventos. El
// llamador debe invocar Desregistrar cuando el cliente se desconecte.
func (h *Hub) Registrar(userID uuid.UUID) chan Evento {
	ch := make(chan Evento, 8)
	h.mu.Lock()
	h.clientes[ch] = userID
	h.mu.Unlock()
	return ch
}

// Desregistrar remueve un cliente y cierra su canal. No hace nada si Expulsar
// ya lo había cerrado.
func (h *Hub) Desregistrar(ch chan Evento) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clientes[ch]; !ok {
		return
	}
	delete(h.clientes, ch)
	close(ch)
}

// Expulsar cierra todas las conexiones de userID.
// shortcut: en memoria, solo alcanza las conexiones de esta instancia de la API.
func (h *Hub) Expulsar(userID uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch, dueno := range h.clientes {
		if dueno == userID {
			delete(h.clientes, ch)
			close(ch)
		}
	}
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
