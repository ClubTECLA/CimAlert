package usuario

import (
	"errors"
	"net/http"

	"github.com/ClubTECLA/cimalert/backend/internal/httperr"
)

var (
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
	// ErrCodigoInvalido cubre todo fallo de verificación, para no revelar
	// si la cuenta existe ni el estado del PIN.
	ErrCodigoInvalido = errors.New("invalid or expired recovery code")

	// Inicio de sesión con Google.
	ErrTokenGoogleInvalido     = errors.New("google token invalid")
	ErrEmailGoogleNoVerificado = errors.New("google email not verified")
	// ErrGoogleEmailNoAdmitido: Google no es la autoridad del email (no es
	// @gmail.com ni trae hd), así que no prueba que el usuario lo controle.
	ErrGoogleEmailNoAdmitido    = errors.New("google email not authoritative")
	ErrUsuarioSuspendido        = errors.New("user suspended")
	ErrGoogleCuentaDistinta     = errors.New("google account mismatch")
	ErrGoogleVinculoNoPermitido = errors.New("google link not allowed")
	ErrGoogleNoConfigurado      = errors.New("google login not configured")
	ErrGoogleNoDisponible       = errors.New("google keys unavailable")

	// ErrSesionInvalida cubre todo rechazo del refresh token, sin decir por qué.
	ErrSesionInvalida = errors.New("invalid or expired session")

	// Búsqueda de usuario por correo (admin). No se reusa ErrUserNotFound,
	// que significa "no autenticado" (401).
	ErrEmailInvalido       = errors.New("invalid email")
	ErrUsuarioNoEncontrado = errors.New("user not found by email")
	ErrRolInexistente      = errors.New("rol inexistente")
	ErrRolIncorrecto       = errors.New("rol incorrecto")
	ErrNombreRolDuplicado  = errors.New("ya existe un rol con ese nombre")
	ErrRolEnUso            = errors.New("no se puede eliminar un rol asignado a usuarios")
	ErrNombreRolInvalido   = errors.New("nombre de rol inválido")
	ErrRolProtegido        = errors.New("no se puede eliminar/actualizar un rol protegido")

	ErrUltimoAdmin           = errors.New("no se puede dejar el sistema sin administradores")
	ErrCambiarRolPropio      = errors.New("no puedes cambiar tu propio rol")
	ErrCambiarRolNoPermitido = errors.New("solo un administrador puede cambiar roles")
	// ErrCambiarRolAdminPrincipal: el admin de ADMIN_EMAIL conserva su rol.
	ErrCambiarRolAdminPrincipal = errors.New("no se puede cambiar el rol del administrador principal")
	ErrSuspenderPropio          = errors.New("no puedes suspender tu propia cuenta")
	// ErrSuspenderAdminPrincipal: el admin de ADMIN_EMAIL es inamovible.
	ErrSuspenderAdminPrincipal = errors.New("no se puede suspender al administrador principal")
	ErrSuspenderAdmin          = errors.New("no se puede suspender a un administrador")
	ErrUltimoDeDependencia     = errors.New("no se puede suspender al último usuario activo de su dependencia")
	ErrSuspenderNoPermitido    = errors.New("solo un administrador puede suspender o reactivar usuarios")
	ErrTerminosNoAceptados     = errors.New("no se aceptaron los términos y condiciones")
	ErrTerminosRequeridos      = errors.New("no se aceptaron los términos y condiciones")

	ErrBorrarCuentaNoPermitido = errors.New("no se puede eliminar una cuenta que no sea ciudadano")
	ErrBorrarPropiaCuenta      = errors.New("no se puede eliminar la cuenta de uno mismo")
	ErrCuentaProtegida         = errors.New("no se puede eliminar la cuenta del super administrador")
)

// ReglasHTTP dice con qué status y mensaje responde la API cada error de
// arriba. Al agregar un Err…, agrégale aquí su regla.
var ReglasHTTP = []httperr.Regla{
	{Err: ErrEmailTaken, Status: http.StatusConflict, Message: "el email ya está registrado"},
	{Err: ErrInvalidCredentials, Status: http.StatusUnauthorized, Message: "credenciales invalidas"},
	{Err: ErrUserNotFound, Status: http.StatusUnauthorized, Message: "no autenticado"},
	{Err: ErrCodigoInvalido, Status: http.StatusBadRequest, Message: "código inválido o expirado"},
	// Los mensajes de Google son parte del contrato: los clientes los muestran.
	{Err: ErrTokenGoogleInvalido, Status: http.StatusUnauthorized, Message: "token de Google inválido"},
	{Err: ErrEmailGoogleNoVerificado, Status: http.StatusUnauthorized, Message: "email de Google no verificado"},
	{Err: ErrGoogleEmailNoAdmitido, Status: http.StatusForbidden, Message: "este email de Google no se puede usar aquí; regístrate o inicia sesión con email y contraseña"},
	{Err: ErrUsuarioSuspendido, Status: http.StatusForbidden, Message: "usuario suspendido"},
	{Err: ErrGoogleCuentaDistinta, Status: http.StatusConflict, Message: "la cuenta ya está vinculada a otra cuenta de Google"},
	{Err: ErrGoogleVinculoNoPermitido, Status: http.StatusConflict, Message: "esta cuenta no puede vincularse con Google; inicia sesión con tu contraseña"},
	{Err: ErrGoogleNoConfigurado, Status: http.StatusServiceUnavailable, Message: "login con Google no configurado"},
	{Err: ErrGoogleNoDisponible, Status: http.StatusServiceUnavailable, Message: "login con Google no disponible"},
	{Err: ErrSesionInvalida, Status: http.StatusUnauthorized, Message: "sesión inválida o expirada"},
	{Err: ErrEmailInvalido, Status: http.StatusBadRequest, Message: "email inválido"},
	{Err: ErrUsuarioNoEncontrado, Status: http.StatusNotFound, Message: "usuario no encontrado"},
	{Err: ErrRolInexistente, Status: http.StatusNotFound, Message: "el rol indicado no existe"},
	{Err: ErrRolIncorrecto, Status: http.StatusBadRequest, Message: "el rol indicado es incorrecto"},
	{Err: ErrNombreRolDuplicado, Status: http.StatusConflict, Message: "ya existe un rol con ese nombre"},
	{Err: ErrRolEnUso, Status: http.StatusConflict, Message: "no se puede eliminar un rol asignado a usuarios"},
	{Err: ErrNombreRolInvalido, Status: http.StatusBadRequest, Message: "nombre de rol inválido"},
	{Err: ErrRolProtegido, Status: http.StatusConflict, Message: "no se puede eliminar/actualizar un rol protegido"},
	{Err: ErrUltimoAdmin, Status: http.StatusConflict, Message: "no se puede dejar el sistema sin administradores"},
	{Err: ErrCambiarRolPropio, Status: http.StatusForbidden, Message: "no puedes cambiar tu propio rol"},
	{Err: ErrCambiarRolNoPermitido, Status: http.StatusForbidden, Message: "solo un administrador puede cambiar roles"},
	{Err: ErrCambiarRolAdminPrincipal, Status: http.StatusForbidden, Message: "no se puede cambiar el rol del administrador principal"},
	{Err: ErrSuspenderPropio, Status: http.StatusForbidden, Message: "no puedes suspender tu propia cuenta"},
	{Err: ErrSuspenderAdminPrincipal, Status: http.StatusForbidden, Message: "no se puede suspender al administrador principal"},
	{Err: ErrSuspenderAdmin, Status: http.StatusForbidden, Message: "no se puede suspender a un administrador"},
	{Err: ErrUltimoDeDependencia, Status: http.StatusConflict, Message: "no se puede suspender al último usuario activo de su dependencia"},
	{Err: ErrSuspenderNoPermitido, Status: http.StatusForbidden, Message: "solo un administrador puede suspender o reactivar usuarios"},
	{Err: ErrTerminosNoAceptados, Status: http.StatusBadRequest, Message: "no se aceptaron los términos y condiciones"},
	{Err: ErrTerminosRequeridos, Status: http.StatusPreconditionRequired, Message: "no se aceptaron los términos y condiciones"},
	{Err: ErrBorrarCuentaNoPermitido, Status: http.StatusForbidden, Message: "no se puede eliminar una cuenta que no es de ciudadano"},
	{Err: ErrBorrarPropiaCuenta, Status: http.StatusForbidden, Message: "no se puede eliminar la cuenta de uno mismo"},
	{Err: ErrCuentaProtegida, Status: http.StatusForbidden, Message: "no se puede eliminar la cuenta del super administrador"},
}
