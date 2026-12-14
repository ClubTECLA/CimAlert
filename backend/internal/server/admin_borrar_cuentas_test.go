package server_test

// Tests de integración de DELETE /v1/auth/{id}: un administrador borra la cuenta
// de otro usuario. Reutilizan los helpers de borrar_cuenta_integration_test.go.

import (
	"net/http"
	"slices"
	"testing"

	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/google/uuid"
)

// actoresDeEliminacion devuelve el actor de cada fila "usuario.eliminar" del objetivo (nil = actor NULL).
func actoresDeEliminacion(t *testing.T, objetivo uuid.UUID) []*string {
	t.Helper()
	rows, err := testPool(t).Query(t.Context(),
		`SELECT actor_id::text FROM historial
		  WHERE accion = 'usuario.eliminar' AND entidad = 'usuario' AND entidad_id = $1`,
		objetivo.String())
	if err != nil {
		t.Fatalf("consultando historial: %v", err)
	}
	defer rows.Close()

	var actores []*string
	for rows.Next() {
		var actor *string
		if err := rows.Scan(&actor); err != nil {
			t.Fatalf("leyendo historial: %v", err)
		}
		actores = append(actores, actor)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("recorriendo historial: %v", err)
	}
	return actores
}

func TestEliminarUsuario(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")
	adminID := decode[httpapi.UsuarioMeResponse](t, admin.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil)).Id

	ana := newTestClient(t)
	ana.loginComo("ciudadano")
	anaID := decode[httpapi.UsuarioMeResponse](t, ana.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil)).Id

	propio := ana.crearReporte()
	if rec := ana.subir(propio.Id.String(), "file", jpegRuidoso(t, 64, 64)); rec.Code != http.StatusCreated {
		t.Fatalf("subiendo la foto: status = %d; body: %s", rec.Code, rec.Body)
	}
	wantPath := "reportes/" + propio.Id.String() + "/falso1.jpg"

	if antes := filasDeUsuario(t, anaID); antes["users"] == 0 || antes["multimedia"] == 0 || antes["historial"] == 0 {
		t.Fatalf("antes de borrar, el escenario no tiene filas en todo lo que se prueba: %v", antes)
	}

	rec := admin.expect(http.StatusNoContent, http.MethodDelete, "/v1/auth/"+anaID.String(), nil)

	t.Run("no queda nada del usuario", func(t *testing.T) {
		if resto := filasDeUsuario(t, anaID); len(resto) != 0 {
			t.Errorf("quedaron filas del usuario borrado: %v, quería ninguna", resto)
		}
	})

	t.Run("la cuenta borrada ya no entra", func(t *testing.T) {
		ana.expect(http.StatusUnauthorized, http.MethodGet, "/v1/auth/me", nil)
	})

	t.Run("se borran sus archivos", func(t *testing.T) {
		if !slices.Equal(admin.multimedia.borrados, []string{wantPath}) {
			t.Errorf("archivos borrados = %v, quería [%s]", admin.multimedia.borrados, wantPath)
		}
	})

	t.Run("el administrador conserva su sesión", func(t *testing.T) {
		if c := rec.Header().Values("Set-Cookie"); len(c) != 0 {
			t.Errorf("la respuesta toca cookies: %v, quería ninguna", c)
		}
		admin.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil)
	})

	t.Run("una sola constancia, con el administrador como actor", func(t *testing.T) {
		actores := actoresDeEliminacion(t, anaID)
		if len(actores) != 1 || actores[0] == nil || *actores[0] != adminID.String() {
			t.Errorf("actores de usuario.eliminar = %v, quería solo el admin %v", actores, adminID)
		}
		// Esa vía no deja además la fila del autoborrado.
		if n := contarHistorial(t, "usuario.borrar", "usuario", anaID.String()); n != 0 {
			t.Errorf("eventos usuario.borrar = %d, quería 0", n)
		}
	})

	t.Run("su reporte se conserva", func(t *testing.T) {
		admin.expect(http.StatusOK, http.MethodGet, "/v1/reportes/"+propio.Id.String(), nil)
	})
}

// TestEliminarUsuario_Rechazos: en todos estos casos la petición se rechaza y no cambia nada.
func TestEliminarUsuario_Rechazos(t *testing.T) {
	tests := []struct {
		name        string
		rolActor    string // "" = sin token
		rolObjetivo string
		propia      bool // la petición apunta a la cuenta del propio actor
		want        int
	}{
		{name: "sin token", rolActor: "", rolObjetivo: "ciudadano", want: http.StatusUnauthorized},
		{name: "un ciudadano no puede", rolActor: "ciudadano", rolObjetivo: "ciudadano", want: http.StatusForbidden},
		{name: "personal no administrador no puede", rolActor: "rescatista", rolObjetivo: "ciudadano", want: http.StatusForbidden},
		{name: "el admin no puede borrarse a sí mismo", rolActor: "admin", rolObjetivo: "ciudadano", propia: true, want: http.StatusForbidden},
		{name: "el admin no borra a otro miembro del personal", rolActor: "admin", rolObjetivo: "rescatista", want: http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			objetivo := newTestClient(t)
			objetivo.loginComo(tt.rolObjetivo)
			id := decode[httpapi.UsuarioMeResponse](t, objetivo.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil)).Id

			actor := newTestClient(t)
			if tt.rolActor != "" {
				actor.loginComo(tt.rolActor)
				if tt.propia {
					id = decode[httpapi.UsuarioMeResponse](t, actor.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil)).Id
				}
			}

			actor.expect(tt.want, http.MethodDelete, "/v1/auth/"+id.String(), nil)

			// Nada cambió: el objetivo sigue entrando, no hay constancia de borrado ni archivos tocados.
			objetivo.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil)
			if tt.rolActor != "" {
				actor.expect(http.StatusOK, http.MethodGet, "/v1/auth/me", nil)
			}
			if n := len(actoresDeEliminacion(t, id)); n != 0 {
				t.Errorf("constancias usuario.eliminar = %d, quería 0", n)
			}
			if len(actor.multimedia.borrados) != 0 {
				t.Errorf("archivos borrados = %v, quería ninguno", actor.multimedia.borrados)
			}
		})
	}
}

func TestEliminarUsuario_IdInvalido(t *testing.T) {
	admin := newTestClient(t)
	admin.loginComo("admin")

	t.Run("no existe", func(t *testing.T) {
		tc := *admin
		tc.t = t

		id := uuid.New()
		tc.expect(http.StatusNotFound, http.MethodDelete, "/v1/auth/"+id.String(), nil)

		if n := len(actoresDeEliminacion(t, id)); n != 0 {
			t.Errorf("constancias de usuario.eliminar = %d, queria 0", n)
		}
	})

	t.Run("no es un uuid", func(t *testing.T) {
		admin.expect(http.StatusBadRequest, http.MethodDelete, "/v1/auth/no-es-un-uuid", nil)
	})
}
