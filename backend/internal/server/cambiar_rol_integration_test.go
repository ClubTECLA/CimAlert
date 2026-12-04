package server_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func cambiarRolRuta(id uuid.UUID) string { return "/v1/users/" + id.String() + "/rol" }

func TestCambiarRol(t *testing.T) {
	a := newTestClient(t)
	a.loginComo("admin")
	aID := a.usuarioActual()

	b := newTestClient(t)
	emailB, passB := b.loginComoConCredenciales("admin")
	bID := b.usuarioActual()

	ciudadano := newTestClient(t)
	ciudadano.login()
	cID := ciudadano.usuarioActual()

	t.Run("ciudadano no puede cambiar roles", func(t *testing.T) {
		tc := *ciudadano
		tc.t = t
		tc.expect(http.StatusForbidden, http.MethodPatch, cambiarRolRuta(bID), map[string]any{"rol": "ciudadano"})
	})

	t.Run("no puede cambiar su propio rol", func(t *testing.T) {
		tc := *a
		tc.t = t
		tc.expect(http.StatusForbidden, http.MethodPatch, cambiarRolRuta(aID), map[string]any{"rol": "ciudadano"})
	})

	t.Run("rol inexistente responde 400", func(t *testing.T) {
		tc := *a
		tc.t = t
		tc.expect(http.StatusBadRequest, http.MethodPatch, cambiarRolRuta(cID), map[string]any{"rol": "superheroe"})
	})

	t.Run("usuario inexistente responde 404", func(t *testing.T) {
		tc := *a
		tc.t = t
		tc.expect(http.StatusNotFound, http.MethodPatch, cambiarRolRuta(uuid.New()), map[string]any{"rol": "ciudadano"})
	})

	t.Run("admin promueve y queda en historial", func(t *testing.T) {
		tc := *a
		tc.t = t
		tc.expect(http.StatusOK, http.MethodPatch, cambiarRolRuta(cID), map[string]any{"rol": "admin"})

		ev := ultimoHistorial(t, "usuario", cID.String())
		if ev.Accion != "usuario.cambiar_rol" || ev.ActorID == nil || *ev.ActorID != aID {
			t.Fatalf("evento = %+v, quería usuario.cambiar_rol del admin %v", ev, aID)
		}
	})

	t.Run("token viejo del promovido da 401", func(t *testing.T) {
		tc := *ciudadano
		tc.t = t
		tc.expect(http.StatusUnauthorized, http.MethodGet, "/v1/users", nil)
	})

	t.Run("degradado: token viejo 401, tras entrar de nuevo 403", func(t *testing.T) {
		viejo := *b
		viejo.t = t
		viejo.expect(http.StatusOK, http.MethodGet, "/v1/users", nil)

		tc := *a
		tc.t = t
		tc.expect(http.StatusOK, http.MethodPatch, cambiarRolRuta(bID), map[string]any{"rol": "ciudadano"})

		viejo.expect(http.StatusUnauthorized, http.MethodGet, "/v1/users", nil)

		viejo.reloginar(emailB, passB)
		viejo.expect(http.StatusForbidden, http.MethodGet, "/v1/users", nil)
	})
}
