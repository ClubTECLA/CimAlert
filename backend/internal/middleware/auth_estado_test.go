package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	testSecret = "0123456789abcdef0123456789abcdef"
	testScopes = "scopes"
)

func firmar(t *testing.T, userID uuid.UUID, rol, pwdAt string) string {
	t.Helper()
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":                  userID.String(),
		"rol":                  rol,
		ClaimVersionCredencial: pwdAt,
		"exp":                  time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// llamar monta Auth + RequireRole sobre una ruta que exige admin y devuelve
// el status de la petición con ese token.
func llamar(t *testing.T, estado AuthStateFunc, token string) int {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(
		func(c *gin.Context) { c.Set(testScopes, []string{"admin"}) },
		Auth(testSecret, testScopes, estado),
		RequireRole(testScopes),
	)
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec.Code
}

func estadoFijo(rol string) AuthStateFunc {
	return func(context.Context, uuid.UUID) (AuthState, error) {
		return AuthState{Rol: rol}, nil
	}
}

func TestAuth_RolVigenteIgualAlDelToken(t *testing.T) {
	id := uuid.New()
	if got := llamar(t, estadoFijo("admin"), firmar(t, id, "admin", "")); got != http.StatusOK {
		t.Errorf("status = %d, want %d", got, http.StatusOK)
	}
}

func TestAuth_RolCambiadoDaUnauthorized(t *testing.T) {
	id := uuid.New()
	// El token dice admin, pero en la base ya es ciudadano.
	if got := llamar(t, estadoFijo("ciudadano"), firmar(t, id, "admin", "")); got != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", got, http.StatusUnauthorized)
	}
}

func TestAuth_PromovidoNoGanaAccesoConTokenViejo(t *testing.T) {
	id := uuid.New()
	// El token dice ciudadano; en la base ya es admin: 401, no 200.
	if got := llamar(t, estadoFijo("admin"), firmar(t, id, "ciudadano", "")); got != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", got, http.StatusUnauthorized)
	}
}

func TestAuth_CiudadanoVigenteSinPermisoDaForbidden(t *testing.T) {
	id := uuid.New()
	if got := llamar(t, estadoFijo("ciudadano"), firmar(t, id, "ciudadano", "")); got != http.StatusForbidden {
		t.Errorf("status = %d, want %d", got, http.StatusForbidden)
	}
}

func TestAuth_UsuarioInexistenteDaUnauthorized(t *testing.T) {
	estado := func(context.Context, uuid.UUID) (AuthState, error) {
		return AuthState{}, pgx.ErrNoRows
	}
	if got := llamar(t, estado, firmar(t, uuid.New(), "admin", "")); got != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", got, http.StatusUnauthorized)
	}
}

func TestAuth_ErrorDeLaBaseNoDejaPasar(t *testing.T) {
	estado := func(context.Context, uuid.UUID) (AuthState, error) {
		return AuthState{}, context.DeadlineExceeded
	}
	if got := llamar(t, estado, firmar(t, uuid.New(), "admin", "")); got == http.StatusOK {
		t.Errorf("status = %d, no debía dejar pasar", got)
	}
}

func TestAuth_ContraseñaCambiadaDaUnauthorized(t *testing.T) {
	cambio := time.Now()
	estado := func(context.Context, uuid.UUID) (AuthState, error) {
		return AuthState{Rol: "admin", PasswordChangedAt: &cambio}, nil
	}
	// El token lleva pwd_at vacío: se firmó antes del cambio.
	if got := llamar(t, estado, firmar(t, uuid.New(), "admin", "")); got != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", got, http.StatusUnauthorized)
	}
	// Con la versión vigente sí pasa.
	if got := llamar(t, estado, firmar(t, uuid.New(), "admin", VersionCredencial(&cambio, 0))); got != http.StatusOK {
		t.Errorf("status = %d, want %d", got, http.StatusOK)
	}
}

func TestAuth_SuspendidoDaUnauthorized(t *testing.T) {
	estado := func(context.Context, uuid.UUID) (AuthState, error) {
		return AuthState{Rol: "admin", Suspendido: true}, nil
	}
	if got := llamar(t, estado, firmar(t, uuid.New(), "admin", "")); got != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", got, http.StatusUnauthorized)
	}
}

// Reactivado tras una suspensión: el token de antes sigue sin servir.
func TestAuth_TokenAnteriorALaSuspensionDaUnauthorized(t *testing.T) {
	cambio := time.Now()
	casos := []struct {
		nombre    string
		changedAt *time.Time
	}{
		{"sin cambio de contraseña", nil},
		{"con cambio de contraseña", &cambio},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			estado := func(context.Context, uuid.UUID) (AuthState, error) {
				return AuthState{Rol: "admin", PasswordChangedAt: c.changedAt, SesionVersion: 1}, nil
			}
			viejo := firmar(t, uuid.New(), "admin", VersionCredencial(c.changedAt, 0))
			if got := llamar(t, estado, viejo); got != http.StatusUnauthorized {
				t.Errorf("token viejo: status = %d, want %d", got, http.StatusUnauthorized)
			}
			nuevo := firmar(t, uuid.New(), "admin", VersionCredencial(c.changedAt, 1))
			if got := llamar(t, estado, nuevo); got != http.StatusOK {
				t.Errorf("token nuevo: status = %d, want %d", got, http.StatusOK)
			}
		})
	}
}

func TestAuth_TokenSinRolPasaEnRutaSoloAutenticada(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(
		func(c *gin.Context) { c.Set(testScopes, []string{}) }, // autenticado, sin rol requerido
		Auth(testSecret, testScopes, estadoFijo("ciudadano")),
		RequireRole(testScopes),
	)
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

	// Token firmado sin el claim "rol".
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":                  uuid.New().String(),
		ClaimVersionCredencial: "",
		"exp":                  time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("Auth() status = %d, want %d", rec.Code, http.StatusOK)
	}
}
