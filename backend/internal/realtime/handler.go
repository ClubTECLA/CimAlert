package realtime

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// validarToken valida un JWT HS256 y devuelve el userID del claim "sub".
// Se usa en SSE porque EventSource no permite enviar el header
// Authorization personalizado; el token viaja por query param ?token=<jwt>.
func validarToken(secret, tokenString string) (uuid.UUID, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("método de firma inesperado: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil || !token.Valid {
		return uuid.Nil, errors.New("token inválido")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return uuid.Nil, errors.New("token inválido")
	}

	sub, _ := claims["sub"].(string)
	return uuid.Parse(sub)
}

// SSEHandler sirve un stream de eventos de reportes por Server-Sent Events.
//
// Se autentica mediante query param ?token=<jwt>. Cada cliente conectado
// recibe los eventos publicados por el hub (reportes creados, eliminados o
// actualizados) hasta que cierra la conexión.
//
// Headers de respuesta:
//   - Content-Type: text/event-stream
//   - Cache-Control: no-cache
//   - Connection: keep-alive
//   - X-Accel-Buffering: no   (para que nginx no bufeé el stream)
func SSEHandler(h *Hub, jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := c.Query("token")
		if tokenStr == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "falta token de autenticación"})
			return
		}

		userID, err := validarToken(jwtSecret, tokenStr)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "token inválido"})
			return
		}
		_ = userID // se valida que exista; los eventos se filtran por el frontend

		c.Writer.Header().Set("Content-Type", "text/event-stream")
		c.Writer.Header().Set("Cache-Control", "no-cache, no-transform")
		c.Writer.Header().Set("Connection", "keep-alive")
		c.Writer.Header().Set("X-Accel-Buffering", "no")
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")

		// Envía los headers inmediatamente para que el cliente (EventSource /
		// curl) vea la respuesta antes de entrar a esperar eventos. Sin esto,
		// Gin no llama a WriteHeader hasta el primer Write y el cliente se
		// queda esperando para siempre sin recibir nada.
		c.Writer.WriteHeader(http.StatusOK)
		if flusher, ok := c.Writer.(http.Flusher); ok {
			flusher.Flush()
		}

		ch := h.Registrar()
		defer h.Desregistrar(ch)

		ctx := c.Request.Context()

		for {
			select {
			case <-ctx.Done():
				return
			case evt := <-ch:
				escribirEvento(c.Writer, evt)
				if flusher, ok := c.Writer.(http.Flusher); ok {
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
