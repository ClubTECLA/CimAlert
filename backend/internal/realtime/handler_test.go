package realtime

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestSSEHandler_UsuarioInactivo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, tickets := NewHub(), NewTicketManager()
	userID := uuid.New()
	ticket, err := tickets.Crear(userID, 2)
	if err != nil {
		t.Fatal(err)
	}

	var consultado uuid.UUID
	var version int
	r := gin.New()
	r.GET("/stream", SSEHandler(h, tickets, func(_ context.Context, id uuid.UUID, v int) bool {
		consultado, version = id, v
		return false
	}))

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/stream?ticket="+ticket, nil))

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, quería %d", rec.Code, http.StatusUnauthorized)
	}
	if consultado != userID {
		t.Errorf("consultó al usuario %s, quería %s", consultado, userID)
	}
	if version != 2 {
		t.Errorf("versión del ticket = %d, quería 2", version)
	}
	if len(h.clientes) != 0 {
		t.Errorf("quedaron %d conexiones registradas", len(h.clientes))
	}
}
