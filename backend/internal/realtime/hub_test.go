package realtime

import (
	"testing"

	"github.com/google/uuid"
)

func cerrado(ch chan Evento) bool {
	select {
	case _, abierto := <-ch:
		return !abierto
	default:
		return false
	}
}

func TestHub_Expulsar(t *testing.T) {
	h := NewHub()
	expulsado, otro := uuid.New(), uuid.New()
	a, b, c := h.Registrar(expulsado), h.Registrar(expulsado), h.Registrar(otro)

	h.Expulsar(expulsado)

	if !cerrado(a) || !cerrado(b) {
		t.Error("Expulsar() dejó abierta una conexión del usuario")
	}
	if cerrado(c) {
		t.Error("Expulsar() cerró la conexión de otro usuario")
	}
	// El handler todavía desregistra al salir: no debe cerrar dos veces.
	h.Desregistrar(a)
	h.Desregistrar(b)
	h.Publicar(Evento{})
	if len(c) != 1 {
		t.Errorf("eventos en la conexión que sigue = %d, quería 1", len(c))
	}
	h.Desregistrar(c)
}
