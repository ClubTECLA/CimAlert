package usuario

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/almacen"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/googleid"
	"github.com/ClubTECLA/cimalert/backend/internal/middleware"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// errUniqueViolation imita lo que devuelve Postgres al romper el UNIQUE de
// users.email, para ejercer la traducción a ErrEmailTaken.
var errUniqueViolation = &pgconn.PgError{Code: "23505", ConstraintName: "users_email_key"}

// fakeAuthStore implementa authStore en memoria.
// rolName es el rol que devuelve GetUserWithRolByID; vacío = "ciudadano".
type fakeAuthStore struct {
	byEmail       map[string]sqlc.User
	defaultRoleID int
	rolName       string

	// LoginGoogleTx devuelve googleRes o googleErr y guarda lo que recibió.
	googleRes     GoogleLoginResult
	googleErr     error
	googleParams  GoogleLoginParams
	googleLlamado bool

	// sesiones son las filas de refresh_tokens (ver sesion_test.go).
	sesiones []*sqlc.RefreshToken
	// errSesion, si no es nil, lo devuelve GetSesionPorTokenHash (base caída).
	errSesion error
	// rivalRota hace que el próximo RotarSesion rote primero con otro token y
	// devuelva 0 filas, como si otra petición hubiera ganado la carrera.
	rivalRota bool

	// multimedia representa las rutas asociadas a cada usuario antes de borrarlo.
	multimedia map[uuid.UUID][]string
	// archivosPorBorrar imita la cola persistente de archivos pendientes.
	archivosPorBorrar []string
	// Errores simulados de las consultas que administran la cola.
	errListArchivosPorBorrar  error
	errDeleteArchivoPorBorrar error
	// deleteTxLlamadas cuenta las veces que se invoca la transacción. La
	// validación del rol ocurre dentro de DeleteUserTx, como en el Store real.
	deleteTxLlamadas int
	ultimoDeleteTx   DeleteUserTxParams
	// errDeleteTx, si no es nil, lo devuelve DeleteUserTx (transacción caída).
	errDeleteTx error
}

func (f *fakeAuthStore) LoginGoogleTx(_ context.Context, p GoogleLoginParams) (GoogleLoginResult, error) {
	f.googleLlamado = true
	f.googleParams = p
	return f.googleRes, f.googleErr
}

func (f *fakeAuthStore) CreateUserWithLocalProvider(_ context.Context, arg sqlc.CreateUserParams) (sqlc.User, error) {
	email := ""
	if arg.Email != nil {
		email = *arg.Email
	}
	if _, exists := f.byEmail[email]; exists {
		return sqlc.User{}, errUniqueViolation
	}
	u := sqlc.User{
		ID:           uuid.New(),
		Email:        arg.Email,
		Username:     arg.Username,
		RolID:        arg.RolID,
		PasswordHash: arg.PasswordHash,
		CreatedAt:    time.Now(),
	}
	f.byEmail[email] = u
	return u, nil
}

func (f *fakeAuthStore) GetUserByEmail(_ context.Context, email *string) (sqlc.User, error) {
	if email != nil {
		if u, ok := f.byEmail[*email]; ok {
			return u, nil
		}
	}
	return sqlc.User{}, pgx.ErrNoRows
}

func (f *fakeAuthStore) GetUserByID(_ context.Context, id uuid.UUID) (sqlc.User, error) {
	for _, u := range f.byEmail {
		if u.ID == id {
			return u, nil
		}
	}
	return sqlc.User{}, pgx.ErrNoRows
}

func (f *fakeAuthStore) GetUserWithRolByID(_ context.Context, id uuid.UUID) (sqlc.GetUserWithRolByIDRow, error) {
	for _, u := range f.byEmail {
		if u.ID == id {
			return sqlc.GetUserWithRolByIDRow{
				ID:       u.ID,
				Email:    u.Email,
				Username: u.Username,
				RolID:    u.RolID,
				RolName:  f.rol(),
			}, nil
		}
	}
	return sqlc.GetUserWithRolByIDRow{}, pgx.ErrNoRows
}

func (f *fakeAuthStore) GetDefaultRole(_ context.Context) (sqlc.Role, error) {
	return sqlc.Role{ID: f.defaultRoleID, Nombre: "ciudadano"}, nil
}

func (f *fakeAuthStore) ListArchivosPorBorrar(_ context.Context, limit int32) ([]string, error) {
	if f.errListArchivosPorBorrar != nil {
		return nil, f.errListArchivosPorBorrar
	}
	if limit <= 0 || len(f.archivosPorBorrar) == 0 {
		return []string{}, nil
	}
	n := len(f.archivosPorBorrar)
	if int(limit) < n {
		n = int(limit)
	}
	return append([]string(nil), f.archivosPorBorrar[:n]...), nil
}

func (f *fakeAuthStore) DeleteArchivoPorBorrar(_ context.Context, path string) error {
	if f.errDeleteArchivoPorBorrar != nil {
		return f.errDeleteArchivoPorBorrar
	}
	f.archivosPorBorrar = slices.DeleteFunc(f.archivosPorBorrar, func(p string) bool {
		return p == path
	})
	return nil
}

// DeleteUserTx imita la transacción real: valida el rol, encola las rutas,
// elimina los datos del usuario y sus sesiones (por cascade en Postgres).
// Devuelve las rutas encoladas y pgx.ErrNoRows si el usuario no existe.
func (f *fakeAuthStore) DeleteUserTx(_ context.Context, arg DeleteUserTxParams) ([]string, error) {
	f.deleteTxLlamadas++
	f.ultimoDeleteTx = arg
	if f.errDeleteTx != nil {
		return nil, f.errDeleteTx
	}
	for email, u := range f.byEmail {
		if u.ID != arg.UserID {
			continue
		}
		if u.RolID != arg.RolCiudadanoID {
			return nil, ErrBorrarCuentaNoPermitido
		}

		paths := append([]string(nil), f.multimedia[u.ID]...)
		f.archivosPorBorrar = append(f.archivosPorBorrar, paths...)
		delete(f.byEmail, email)
		delete(f.multimedia, u.ID)
		f.sesiones = slices.DeleteFunc(f.sesiones, func(s *sqlc.RefreshToken) bool {
			return s.UserID == arg.UserID
		})
		return paths, nil
	}
	return nil, pgx.ErrNoRows
}

func TestAuthService_RegisterAndLogin(t *testing.T) {
	store := &fakeAuthStore{byEmail: map[string]sqlc.User{}, defaultRoleID: 1}
	ctx := context.Background()
	svc, err := NewAuth(ctx, store, []byte("test-secret-at-least-32-bytes!!"), time.Hour)
	if err != nil {
		t.Fatalf("NewAuth() error = %v", err)
	}

	user, tk, err := svc.Register(ctx, "  Test@Example.com  ", "tester", "s3cretpw", false, true)
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if tk.Access == "" || tk.Refresh == "" || tk.TTL != time.Hour {
		t.Fatalf("Register() tokens = %+v, want access y refresh no vacíos y ttl=1h", tk)
	}
	if user.Email == nil || *user.Email != "test@example.com" {
		t.Fatalf("Register() email = %v, want normalized \"test@example.com\"", user.Email)
	}
	if user.RolID != 1 {
		t.Fatalf("Register() rolID = %d, want 1 (rol por defecto)", user.RolID)
	}

	if _, _, err := svc.Register(ctx, "test@example.com", "otro", "s3cretpw", false, true); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("Register() with duplicate email error = %v, want ErrEmailTaken", err)
	}

	if _, _, err := svc.Login(ctx, "test@example.com", "wrong-password", false); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() with wrong password error = %v, want ErrInvalidCredentials", err)
	}
	if _, _, err := svc.Login(ctx, "nobody@example.com", "whatever", false); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() with unknown email error = %v, want ErrInvalidCredentials", err)
	}
	if _, tk, err := svc.Login(ctx, "test@example.com", "s3cretpw", false); err != nil || tk.Access == "" {
		t.Fatalf("Login() with correct credentials error = %v, token = %q", err, tk.Access)
	}

	if _, err := svc.GetUser(ctx, uuid.New()); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("GetUser() with unknown id error = %v, want ErrUserNotFound", err)
	}
}

func (f *fakeAuthStore) rol() string {
	if f.rolName == "" {
		return "ciudadano"
	}
	return f.rolName
}

// rolDelToken valida el token con el secreto y devuelve su claim "rol", el
// mismo que lee middleware.Auth.
func rolDelToken(t *testing.T, token string, secret []byte) string {
	t.Helper()

	var claims tokenClaims
	if _, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return secret, nil }); err != nil {
		t.Fatalf("ParseWithClaims() error = %v", err)
	}
	return claims.Rol
}

func TestAuthService_TokenLlevaRol(t *testing.T) {
	store := &fakeAuthStore{byEmail: map[string]sqlc.User{}, defaultRoleID: 1}
	secret := []byte("test-secret-at-least-32-bytes!!")
	ctx := context.Background()
	svc, err := NewAuth(ctx, store, secret, time.Hour)
	if err != nil {
		t.Fatalf("NewAuth() error = %v", err)
	}

	_, tk, err := svc.Register(ctx, "test@example.com", "tester", "s3cretpw", false, true)
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if rol := rolDelToken(t, tk.Access, secret); rol != "ciudadano" {
		t.Fatalf("Register() token rol = %q, want \"ciudadano\" (rol por defecto)", rol)
	}

	// Login lee el rol actual de la base, no asume el rol por defecto.
	store.rolName = "admin"
	_, tk, err = svc.Login(ctx, "test@example.com", "s3cretpw", false)
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if rol := rolDelToken(t, tk.Access, secret); rol != "admin" {
		t.Fatalf("Login() token rol = %q, want \"admin\"", rol)
	}
}

const secretoGoogle = "test-secret-at-least-32-bytes!!"

// fakeGoogleVerifier devuelve los claims o el error configurados.
type fakeGoogleVerifier struct {
	claims googleid.Claims
	err    error
}

func (f fakeGoogleVerifier) Verificar(context.Context, string) (googleid.Claims, error) {
	return f.claims, f.err
}

// fakeMailer avisa por enviado cada vez que se manda el aviso de vínculo,
// porque LoginGoogle lo manda en segundo plano.
type fakeMailer struct {
	NoopMailer
	enviado chan string
}

func (f *fakeMailer) EnviarAvisoCuentaVinculadaGoogle(_ context.Context, _ uuid.UUID, email string) error {
	f.enviado <- email
	return nil
}

// claimsGoogle son claims válidos de una cuenta @gmail.com.
func claimsGoogle() googleid.Claims {
	return googleid.Claims{Sub: "sub-1", Email: "ana@gmail.com", Name: "Ana", Aud: "web-client", EmailVerified: true}
}

// authConGoogle arma Auth con el verificador y el mailer dados; sin
// verificador queda sin Google.
func authConGoogle(t *testing.T, store *fakeAuthStore, v googleVerifier, m Mailer) *Auth {
	t.Helper()
	var opts []AuthOption
	if v != nil {
		opts = append(opts, WithGoogle(v, m))
	}
	a, err := NewAuth(context.Background(), store, []byte(secretoGoogle), time.Hour, opts...)
	if err != nil {
		t.Fatalf("NewAuth() error = %v", err)
	}
	return a
}

// capturarLog reemplaza slog.Default por uno que escribe JSON en el buffer
// devuelto, y lo restaura al terminar el test.
func capturarLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })
	return &buf
}

// registrosLoginGoogle devuelve los registros "login google" del buffer.
func registrosLoginGoogle(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, linea := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if linea == "" {
			continue
		}
		var r map[string]any
		if err := json.Unmarshal([]byte(linea), &r); err != nil {
			t.Fatalf("registro de log no es JSON: %q", linea)
		}
		if r["msg"] == "login google" {
			out = append(out, r)
		}
	}
	return out
}

func TestLoginGoogle_Errores(t *testing.T) {
	tests := []struct {
		name       string
		verifier   googleVerifier
		storeErr   error
		wantErr    error
		wantReason string
		wantStore  bool
	}{
		{name: "sin verificador", wantErr: ErrGoogleNoConfigurado, wantReason: "google_no_configurado"},
		{name: "token inválido", verifier: fakeGoogleVerifier{err: googleid.ErrTokenInvalido}, wantErr: ErrTokenGoogleInvalido, wantReason: "token_invalido"},
		{name: "otro error del verificador", verifier: fakeGoogleVerifier{err: errors.New("x")}, wantErr: ErrTokenGoogleInvalido, wantReason: "token_invalido"},
		{name: "claves no disponibles", verifier: fakeGoogleVerifier{err: googleid.ErrClavesNoDisponibles}, wantErr: ErrGoogleNoDisponible, wantReason: "claves_no_disponibles"},
		{name: "email no verificado", verifier: fakeGoogleVerifier{claims: googleid.Claims{Sub: "s", Email: "ana@gmail.com"}}, wantErr: ErrEmailGoogleNoVerificado, wantReason: "email_no_verificado"},
		{name: "email vacío", verifier: fakeGoogleVerifier{claims: googleid.Claims{Sub: "s", EmailVerified: true}}, wantErr: ErrEmailGoogleNoVerificado, wantReason: "email_no_verificado"},
		{name: "email no autoritativo", verifier: fakeGoogleVerifier{claims: claimsGoogle()}, storeErr: ErrGoogleEmailNoAdmitido, wantErr: ErrGoogleEmailNoAdmitido, wantReason: "email_no_autoritativo", wantStore: true},
		{name: "suspendido", verifier: fakeGoogleVerifier{claims: claimsGoogle()}, storeErr: ErrUsuarioSuspendido, wantErr: ErrUsuarioSuspendido, wantReason: "suspendido", wantStore: true},
		{name: "cuenta distinta", verifier: fakeGoogleVerifier{claims: claimsGoogle()}, storeErr: ErrGoogleCuentaDistinta, wantErr: ErrGoogleCuentaDistinta, wantReason: "cuenta_distinta", wantStore: true},
		{name: "vínculo no permitido", verifier: fakeGoogleVerifier{claims: claimsGoogle()}, storeErr: ErrGoogleVinculoNoPermitido, wantErr: ErrGoogleVinculoNoPermitido, wantReason: "vinculo_no_permitido", wantStore: true},
		{name: "error interno", verifier: fakeGoogleVerifier{claims: claimsGoogle()}, storeErr: errors.New("db caída"), wantReason: "interno", wantStore: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := capturarLog(t)
			store := &fakeAuthStore{googleErr: tt.storeErr}
			a := authConGoogle(t, store, tt.verifier, &fakeMailer{enviado: make(chan string, 1)})

			_, _, _, err := a.LoginGoogle(context.Background(), "token", false, true)
			if err == nil {
				t.Fatal("LoginGoogle() error = nil, quería un error")
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("LoginGoogle() error = %v, quería %v", err, tt.wantErr)
			}
			if store.googleLlamado != tt.wantStore {
				t.Errorf("store llamado = %v, quería %v", store.googleLlamado, tt.wantStore)
			}

			regs := registrosLoginGoogle(t, buf)
			if len(regs) != 1 {
				t.Fatalf("registros de log = %d, quería 1", len(regs))
			}
			if regs[0]["outcome"] != "rejected" || regs[0]["reason"] != tt.wantReason {
				t.Errorf("log outcome/reason = %v/%v, quería rejected/%s", regs[0]["outcome"], regs[0]["reason"], tt.wantReason)
			}
			wantLevel := "INFO"
			if tt.wantReason == "claves_no_disponibles" {
				wantLevel = "WARN"
			}
			if regs[0]["level"] != wantLevel {
				t.Errorf("log level = %v, quería %s", regs[0]["level"], wantLevel)
			}
		})
	}
}

func TestLoginGoogle_Exito(t *testing.T) {
	changedAt := time.Date(2026, 11, 24, 10, 0, 0, 123_000, time.UTC)
	usuario := sqlc.User{ID: uuid.New(), Username: "Ana", PasswordChangedAt: &changedAt}

	tests := []struct {
		name        string
		res         GoogleLoginResult
		wantOutcome string
		wantLevel   string
		wantAviso   bool
	}{
		{name: "sesión", res: GoogleLoginResult{User: usuario, RolNombre: "ciudadano"}, wantOutcome: "logged_in", wantLevel: "INFO"},
		{name: "alta", res: GoogleLoginResult{User: usuario, RolNombre: "ciudadano", Created: true}, wantOutcome: "registered", wantLevel: "INFO"},
		{name: "vínculo sin quitar password", res: GoogleLoginResult{User: usuario, RolNombre: "ciudadano", Linked: true}, wantOutcome: "linked", wantLevel: "WARN"},
		{name: "vínculo quitando password", res: GoogleLoginResult{User: usuario, RolNombre: "ciudadano", Linked: true, PasswordRemoved: true}, wantOutcome: "linked", wantLevel: "WARN", wantAviso: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := capturarLog(t)
			store := &fakeAuthStore{googleRes: tt.res}
			mailer := &fakeMailer{enviado: make(chan string, 1)}
			claims := claimsGoogle()
			claims.Email = "  Ana@Gmail.COM "
			claims.HD = "empresa.mx"
			a := authConGoogle(t, store, fakeGoogleVerifier{claims: claims}, mailer)

			user, tk, created, err := a.LoginGoogle(context.Background(), "token", false, true)
			if err != nil {
				t.Fatalf("LoginGoogle() error = %v", err)
			}
			if user.ID != usuario.ID || tk.TTL != time.Hour || created != tt.res.Created {
				t.Errorf("LoginGoogle() user/ttl/created = %v/%v/%v", user.ID, tk.TTL, created)
			}

			// Lo que llega al store: email normalizado, sub y hd tal cual.
			p := store.googleParams
			if p.Email != "ana@gmail.com" || p.Sub != "sub-1" || p.HD != "empresa.mx" || p.Username != "Ana" || p.DefaultRoleName != "ciudadano" {
				t.Errorf("params al store = %+v", p)
			}

			// El token sale de la fila que devolvió el store.
			var tc tokenClaims
			if _, err := jwt.ParseWithClaims(tk.Access, &tc, func(*jwt.Token) (any, error) { return []byte(secretoGoogle), nil }); err != nil {
				t.Fatalf("token inválido: %v", err)
			}
			if tc.Subject != usuario.ID.String() || tc.Rol != "ciudadano" || tc.PwdAt != middleware.VersionCredencial(usuario.PasswordChangedAt, usuario.SesionVersion) {
				t.Errorf("claims del token = sub %q rol %q pwd_at %q", tc.Subject, tc.Rol, tc.PwdAt)
			}

			regs := registrosLoginGoogle(t, buf)
			if len(regs) != 1 {
				t.Fatalf("registros de log = %d, quería 1", len(regs))
			}
			r := regs[0]
			if r["outcome"] != tt.wantOutcome || r["level"] != tt.wantLevel || r["aud"] != "web-client" {
				t.Errorf("log = %v, quería outcome %s level %s aud web-client", r, tt.wantOutcome, tt.wantLevel)
			}
			if _, ok := r["reason"]; ok {
				t.Errorf("log con reason en un éxito: %v", r)
			}
			if tt.wantOutcome == "linked" && r["password_removed"] != tt.res.PasswordRemoved {
				t.Errorf("log password_removed = %v, quería %v", r["password_removed"], tt.res.PasswordRemoved)
			}

			// El aviso se manda en segundo plano: se espera hasta 100 ms.
			select {
			case email := <-mailer.enviado:
				if !tt.wantAviso {
					t.Errorf("se mandó aviso a %q, no debía", email)
				} else if email != "ana@gmail.com" {
					t.Errorf("aviso a %q, quería ana@gmail.com", email)
				}
			case <-time.After(100 * time.Millisecond):
				if tt.wantAviso {
					t.Error("no se mandó el aviso de vínculo")
				}
			}
		})
	}
}

func TestLogin_Suspendido(t *testing.T) {
	store := &fakeAuthStore{byEmail: map[string]sqlc.User{}, defaultRoleID: 1}
	ctx := context.Background()
	svc, err := NewAuth(ctx, store, []byte(secretoGoogle), time.Hour)
	if err != nil {
		t.Fatalf("NewAuth() error = %v", err)
	}
	if _, _, err := svc.Register(ctx, "ana@example.com", "ana", "s3cretpw", false, true); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	u := store.byEmail["ana@example.com"]
	u.State = sqlc.NullUserState{UserState: sqlc.UserStateSuspendido, Valid: true}
	store.byEmail["ana@example.com"] = u

	if _, _, err := svc.Login(ctx, "ana@example.com", "s3cretpw", false); !errors.Is(err, ErrUsuarioSuspendido) {
		t.Errorf("Login() con el password correcto error = %v, quería ErrUsuarioSuspendido", err)
	}
	// Sin el password correcto no se revela la suspensión.
	if _, _, err := svc.Login(ctx, "ana@example.com", "incorrecto", false); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("Login() con un password incorrecto error = %v, quería ErrInvalidCredentials", err)
	}
}

func storeParaBorrar() *fakeAuthStore {
	return &fakeAuthStore{
		byEmail:       map[string]sqlc.User{},
		defaultRoleID: 1,
		rolName:       "ciudadano",
		multimedia:    map[uuid.UUID][]string{},
	}
}

func sembrarUsuario(s *fakeAuthStore, email string, rolID int) sqlc.User {
	u := sqlc.User{ID: uuid.New(), Email: &email, Username: "u", RolID: rolID}
	s.byEmail[email] = u
	return u
}

func authParaBorrar(t *testing.T, s *fakeAuthStore, a *archivosFalso) *Auth {
	t.Helper()
	auth, err := NewAuth(context.Background(), s, []byte("secret"), time.Hour, WithArchivos(a))
	if err != nil {
		t.Fatalf("NewAuth() = %v, want nil", err)
	}
	return auth
}

type archivosFalso struct {
	borrados []string
	err      error
}

func (f *archivosFalso) Borrar(_ context.Context, p string) error {
	if f.err != nil {
		return f.err
	}
	f.borrados = append(f.borrados, p)
	return nil
}

func TestAuth_DeleteUser_Ciudadano(t *testing.T) {
	store, archivos := storeParaBorrar(), &archivosFalso{}
	u := sembrarUsuario(store, "a@b.mx", store.defaultRoleID)
	store.multimedia[u.ID] = []string{"reportes/r1/aa.jpg", "reportes/r1/bb.mp4"}

	if err := authParaBorrar(t, store, archivos).DeleteUser(context.Background(), u.ID); err != nil {
		t.Fatalf("DeleteUser() = %v, want nil", err)
	}
	if !slices.Equal(archivos.borrados, []string{"reportes/r1/aa.jpg", "reportes/r1/bb.mp4"}) {
		t.Errorf("archivos borrados = %v, want las dos rutas", archivos.borrados)
	}
	if len(store.archivosPorBorrar) != 0 {
		t.Errorf("archivos pendientes = %v, want cola vacía", store.archivosPorBorrar)
	}
	if store.deleteTxLlamadas != 1 {
		t.Errorf("DeleteUserTx llamadas = %d, want 1", store.deleteTxLlamadas)
	}
	if _, ok := store.byEmail["a@b.mx"]; ok {
		t.Error("el usuario sigue existiendo, want borrado")
	}
	if store.ultimoDeleteTx.ActorID != uuid.Nil {
		t.Errorf("ActorID = %v, want uuid.Nil (autoborrado)", store.ultimoDeleteTx.ActorID)
	}
}

func TestAuth_DeleteUser_AdminNoPermitido(t *testing.T) {
	store, archivos := storeParaBorrar(), &archivosFalso{}
	admin := sembrarUsuario(store, "admin@b.mx", store.defaultRoleID+1)
	store.multimedia[admin.ID] = []string{"reportes/r1/aa.jpg"}

	err := authParaBorrar(t, store, archivos).DeleteUser(context.Background(), admin.ID)
	if !errors.Is(err, ErrBorrarCuentaNoPermitido) {
		t.Fatalf("DeleteUser() = %v, want ErrBorrarCuentaNoPermitido", err)
	}
	if len(archivos.borrados) != 0 {
		t.Errorf("archivos borrados = %d, want 0 (el rol se revisa antes de tocar archivos)", len(archivos.borrados))
	}
	if store.deleteTxLlamadas != 1 {
		t.Errorf("DeleteUserTx llamadas = %d, want 1 (el rol se valida dentro de la transacción)", store.deleteTxLlamadas)
	}
	if _, ok := store.byEmail["admin@b.mx"]; !ok {
		t.Error("el admin desapareció, want intacto")
	}
	if got := store.multimedia[admin.ID]; !slices.Equal(got, []string{"reportes/r1/aa.jpg"}) {
		t.Errorf("multimedia del admin = %v, want intacta", got)
	}
	if len(store.archivosPorBorrar) != 0 {
		t.Errorf("archivos pendientes = %v, want cola vacía", store.archivosPorBorrar)
	}
}

func TestAuth_DeleteUser_MultimediaCaido_QuedaEnColaYSeReintenta(t *testing.T) {
	store := storeParaBorrar()
	archivos := &archivosFalso{err: almacen.ErrNoDisponible}
	u := sembrarUsuario(store, "a@b.mx", store.defaultRoleID)
	path := "reportes/r1/aa.jpg"
	store.multimedia[u.ID] = []string{path}
	a := authParaBorrar(t, store, archivos)

	// La cuenta se elimina aunque el almacenamiento no esté disponible.
	if err := a.DeleteUser(context.Background(), u.ID); err != nil {
		t.Fatalf("DeleteUser() = %v, want nil (el archivo queda pendiente)", err)
	}
	if store.deleteTxLlamadas != 1 {
		t.Errorf("DeleteUserTx llamadas = %d, want 1", store.deleteTxLlamadas)
	}
	if _, ok := store.byEmail["a@b.mx"]; ok {
		t.Error("la cuenta sigue existiendo, want borrada")
	}
	if !slices.Equal(store.archivosPorBorrar, []string{path}) {
		t.Errorf("archivos pendientes = %v, want [%s]", store.archivosPorBorrar, path)
	}
	if len(archivos.borrados) != 0 {
		t.Errorf("archivos borrados = %v, want ninguno mientras multimedia falla", archivos.borrados)
	}

	// El worker puede recuperar la ruta de la cola y borrarla al recuperarse el
	// almacenamiento; solo entonces se elimina también la entrada de la cola.
	archivos.err = nil
	if err := a.LimpiarArchivosPendientes(context.Background()); err != nil {
		t.Fatalf("LimpiarArchivosPendientes() = %v, want nil", err)
	}
	if !slices.Equal(archivos.borrados, []string{path}) {
		t.Errorf("archivos borrados tras el reintento = %v, want [%s]", archivos.borrados, path)
	}
	if len(store.archivosPorBorrar) != 0 {
		t.Errorf("archivos pendientes tras el reintento = %v, want cola vacía", store.archivosPorBorrar)
	}
}

func TestAuth_LimpiarArchivosPendientes_ErrorAlListarCola(t *testing.T) {
	store := storeParaBorrar()
	wantErr := errors.New("base caída")
	store.errListArchivosPorBorrar = wantErr
	a := authParaBorrar(t, store, &archivosFalso{})

	if err := a.LimpiarArchivosPendientes(context.Background()); !errors.Is(err, wantErr) {
		t.Fatalf("LimpiarArchivosPendientes() = %v, want %v", err, wantErr)
	}
}

func TestAuth_LimpiarArchivosPendientes_ErrorAlQuitarDeCola(t *testing.T) {
	store := storeParaBorrar()
	path := "reportes/r1/aa.jpg"
	store.archivosPorBorrar = []string{path}
	store.errDeleteArchivoPorBorrar = errors.New("base caída")
	archivos := &archivosFalso{}
	a := authParaBorrar(t, store, archivos)

	// El archivo físico se borró, pero la entrada permanece para permitir un
	// nuevo intento idempotente si la base falló al actualizar la cola.
	if err := a.LimpiarArchivosPendientes(context.Background()); err != nil {
		t.Fatalf("LimpiarArchivosPendientes() = %v, want nil", err)
	}
	if !slices.Equal(archivos.borrados, []string{path}) {
		t.Errorf("archivos borrados = %v, want [%s]", archivos.borrados, path)
	}
	if !slices.Equal(store.archivosPorBorrar, []string{path}) {
		t.Errorf("archivos pendientes = %v, want [%s]", store.archivosPorBorrar, path)
	}
}

func TestAuth_DeleteUser_NoExiste(t *testing.T) {
	store := storeParaBorrar()
	err := authParaBorrar(t, store, &archivosFalso{}).DeleteUser(context.Background(), uuid.New())
	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("DeleteUser() = %v, want ErrUserNotFound", err)
	}
}

func TestAuth_DeleteUserAs_Ciudadano(t *testing.T) {
	store, archivos := storeParaBorrar(), &archivosFalso{}
	actor := uuid.New()
	u := sembrarUsuario(store, "a@b.mx", store.defaultRoleID)
	store.multimedia[u.ID] = []string{"reportes/r1/aa.jpg"}

	if err := authParaBorrar(t, store, archivos).DeleteUserAs(context.Background(), actor, u.ID, "admin@b.mx"); err != nil {
		t.Fatalf("DeleteUserAs() = %v, want nil", err)
	}
	if store.ultimoDeleteTx.ActorID != actor || store.ultimoDeleteTx.UserID != u.ID {
		t.Errorf("DeleteUserTx recibió %+v, want actor %v y usuario %v", store.ultimoDeleteTx, actor, u.ID)
	}
	if !slices.Equal(archivos.borrados, []string{"reportes/r1/aa.jpg"}) {
		t.Errorf("archivos borrados = %v, want la ruta del usuario", archivos.borrados)
	}
	if _, ok := store.byEmail["a@b.mx"]; ok {
		t.Error("el usuario sigue existiendo, want borrado")
	}
}

func TestAuth_DeleteUserAs_CuentaProtegida(t *testing.T) {
	tests := []struct{ name, adminEmail string }{
		{"mismo correo", "admin@b.mx"},
		{"otra capitalización", "Admin@B.MX"},
		{"con espacios", "  admin@b.mx "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, archivos := storeParaBorrar(), &archivosFalso{}
			// Rol de ciudadano a propósito: solo la regla de la cuenta protegida puede rechazarla.
			u := sembrarUsuario(store, "admin@b.mx", store.defaultRoleID)
			store.multimedia[u.ID] = []string{"reportes/r1/aa.jpg"}

			err := authParaBorrar(t, store, archivos).DeleteUserAs(context.Background(), uuid.New(), u.ID, tt.adminEmail)
			if !errors.Is(err, ErrCuentaProtegida) {
				t.Fatalf("DeleteUserAs() = %v, want ErrCuentaProtegida", err)
			}
			if store.deleteTxLlamadas != 0 {
				t.Errorf("DeleteUserTx llamadas = %d, want 0 (se rechaza antes de la transacción)", store.deleteTxLlamadas)
			}
			if _, ok := store.byEmail["admin@b.mx"]; !ok || len(archivos.borrados) != 0 {
				t.Error("la cuenta protegida se tocó, want intacta")
			}
		})
	}
}

// Con ADMIN_EMAIL vacío nadie está protegido, ni siquiera quien no tiene correo.
func TestAuth_DeleteUserAs_SinAdminConfigurado(t *testing.T) {
	store := storeParaBorrar()
	sinCorreo := sqlc.User{ID: uuid.New(), Username: "u", RolID: store.defaultRoleID}
	store.byEmail["sin-correo"] = sinCorreo // el fake indexa por correo; la clave no importa

	if err := authParaBorrar(t, store, &archivosFalso{}).DeleteUserAs(context.Background(), uuid.New(), sinCorreo.ID, ""); err != nil {
		t.Fatalf("DeleteUserAs() = %v, want nil", err)
	}
	if len(store.byEmail) != 0 {
		t.Error("el usuario sigue existiendo, want borrado")
	}
}

func TestAuth_DeleteUserAs_RolNoPermitido(t *testing.T) {
	store, archivos := storeParaBorrar(), &archivosFalso{}
	mod := sembrarUsuario(store, "mod@b.mx", store.defaultRoleID+1)
	store.multimedia[mod.ID] = []string{"reportes/r1/aa.jpg"}

	err := authParaBorrar(t, store, archivos).DeleteUserAs(context.Background(), uuid.New(), mod.ID, "admin@b.mx")
	if !errors.Is(err, ErrBorrarCuentaNoPermitido) {
		t.Fatalf("DeleteUserAs() = %v, want ErrBorrarCuentaNoPermitido", err)
	}
	if _, ok := store.byEmail["mod@b.mx"]; !ok || len(archivos.borrados) != 0 {
		t.Error("la cuenta de gestión se tocó, want intacta")
	}
}

func TestAuth_DeleteUserAs_NoExiste(t *testing.T) {
	store := storeParaBorrar()
	err := authParaBorrar(t, store, &archivosFalso{}).DeleteUserAs(context.Background(), uuid.New(), uuid.New(), "admin@b.mx")
	if !errors.Is(err, ErrUsuarioNoEncontrado) {
		t.Fatalf("DeleteUserAs() = %v, want ErrUsuarioNoEncontrado", err)
	}
	if store.deleteTxLlamadas != 0 {
		t.Errorf("DeleteUserTx llamadas = %d, want 0", store.deleteTxLlamadas)
	}
}

// Prueba directa de la regla. Cambia el nombre si tu función se llama distinto.
func TestEsCuentaProtegida(t *testing.T) {
	correo := func(s string) *string { return &s }
	tests := []struct {
		name  string
		email *string
		admin string
		want  bool
	}{
		{"mismo correo", correo("admin@b.mx"), "admin@b.mx", true},
		{"mayúsculas y espacios", correo(" Admin@B.mx "), "admin@b.mx", true},
		{"otro correo", correo("otro@b.mx"), "admin@b.mx", false},
		{"sin correo", nil, "admin@b.mx", false},
		{"admin sin configurar, correo vacío", correo(""), "", false},
		{"admin sin configurar, sin correo", nil, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := esCuentaProtegida(tt.email, tt.admin); got != tt.want {
				t.Errorf("esCuentaProtegida() = %v, want %v", got, tt.want)
			}
		})
	}
}
