package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// SSEHandler sirve un stream de eventos de reportes por Server-Sent Events.
//
// Se autentica mediante un ticket temporal de un solo uso, y activo dice si su
// dueño todavía puede usarlo: pudieron suspenderlo después de pedirlo.
// Cada cliente conectado recibe los eventos publicados por el hub
// hasta que cierra la conexión.
//
// Envía un heartbeat periódico para mantener activa la conexión.
//
// Headers:
//   - Content-Type: text/event-stream
//   - Cache-Control: no-cache
//   - Connection: keep-alive
//   - X-Accel-Buffering: no

func SSEHandler(h *Hub, tickets *TicketManager, activo func(ctx context.Context, userID uuid.UUID, sesionVersion int) bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ticket := c.Query("ticket")
		if ticket == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "falta ticket de conexión",
			})
			return
		}

		userID, sesionVersion, err := tickets.Consumir(ticket)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "ticket inválido o expirado",
			})
			return
		}

		// Registra al cliente y establece la limpieza diferida antes de escribir
		// la respuesta exitosa. Así ningún evento publicado entre el encabezado
		// y el registro se pierde.
		ch := h.Registrar(userID)
		defer h.Desregistrar(ch)

		// Después de registrar, para que no haya hueco: si lo suspenden antes de
		// esta consulta, ella lo ve; si es después, Expulsar ya encuentra ch.
		if !activo(c.Request.Context(), userID, sesionVersion) {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "ticket inválido o expirado",
			})
			return
		}

		c.Writer.Header().Set("Content-Type", "text/event-stream")
		c.Writer.Header().Set("Cache-Control", "no-cache, no-transform")
		c.Writer.Header().Set("Connection", "keep-alive")
		c.Writer.Header().Set("X-Accel-Buffering", "no")
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")

		c.Writer.WriteHeader(http.StatusOK)

		flusher, ok := c.Writer.(http.Flusher)
		if ok {
			flusher.Flush()
		}

		heartbeat := time.NewTicker(25 * time.Second)
		defer heartbeat.Stop()

		ctx := c.Request.Context()

		for {
			select {
			case <-ctx.Done():
				return

			case <-heartbeat.C:
				// Comentario SSE: mantiene activa la conexión sin generar un evento.
				if _, err := c.Writer.Write([]byte(": ping\n\n")); err != nil {
					return
				}
				if ok {
					flusher.Flush()
				}

			case evt, abierto := <-ch:
				if !abierto {
					return
				}

				escribirEvento(c.Writer, evt)

				if ok {
					flusher.Flush()
				}
			}
		}
	}
}

func escribirEvento(w http.ResponseWriter, evt Evento) {
	b, err := json.Marshal(evt)
	if err != nil {
		b = []byte(`{"message":"error al serializar evento"}`)
	}

	w.Write([]byte("data: "))
	w.Write(b)
	w.Write([]byte("\n\n"))
}
