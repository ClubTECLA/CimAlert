package usuario

import (
	"context"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/ClubTECLA/cimalert/backend/internal/httperr"
	"github.com/ClubTECLA/cimalert/backend/internal/middleware"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// Handler implementa las operaciones de autenticación y de usuarios del
// contrato; el servidor lo embebe junto con los de las demás funcionalidades.
type Handler struct {
	auth   *Auth
	svc    *Service
	rec    *Recuperacion
	cookie CookieConfig
}

// CookieConfig es dónde y cómo se pone la cookie del refresh token del web.
type CookieConfig struct {
	// Path es la ruta que ve el navegador (con el /api que nginx quita).
	Path   string
	Secure bool
}

// cookieRefresh es el nombre de la cookie; el contrato la declara igual.
const cookieRefresh = "refresh_token"

func NewHandler(auth *Auth, svc *Service, rec *Recuperacion, cookie CookieConfig) *Handler {
	return &Handler{auth: auth, svc: svc, rec: rec, cookie: cookie}
}

// toUsuarioResumen converts a stored user summary to the API representation,
// leaving the email nil (serialized as null) when the user has none.
func toUsuarioResumen(u sqlc.ListAllUsersRow) httpapi.UsuarioResumen {
	var email *openapi_types.Email
	if u.Email != nil {
		e := openapi_types.Email(*u.Email)
		email = &e
	}

	return httpapi.UsuarioResumen{
		Id:            u.ID,
		Username:      u.Username,
		Email:         email,
		RolName:       u.RolName,
		ReportesCount: u.ReportesCount,
		Suspendido:    u.Suspendido,
	}
}

// ListarUsuarios returns a 200 response containing user summaries, using an
// empty array when the service returns no users. Service errors are propagated
// unchanged with a nil response.
func (h *Handler) ListarUsuarios(ctx context.Context, request httpapi.ListarUsuariosRequestObject) (httpapi.ListarUsuariosResponseObject, error) {
	usuarios, err := h.svc.ListarUsuarios(ctx)
	if err != nil {
		return nil, err
	}

	usuarioResumenes := make([]httpapi.UsuarioResumen, len(usuarios))
	for i, u := range usuarios {
		usuarioResumenes[i] = toUsuarioResumen(u)
	}
	return httpapi.ListarUsuarios200JSONResponse(usuarioResumenes), nil
}

// toUsuarioCorreo convierte el usuario encontrado por correo. u.Email no es
// nil: WHERE email = $1 nunca coincide con un email NULL.
func toUsuarioCorreo(u sqlc.User) httpapi.UsuarioCorreo {
	return httpapi.UsuarioCorreo{
		Id:       u.ID,
		Username: u.Username,
		Email:    openapi_types.Email(*u.Email),
	}
}

// BuscarUsuarioPorCorreo responde id, username y email del usuario con ese
// correo. Los errores van a ReglasHTTP: email inválido 400, sin usuario 404.
func (h *Handler) BuscarUsuarioPorCorreo(ctx context.Context, request httpapi.BuscarUsuarioPorCorreoRequestObject) (httpapi.BuscarUsuarioPorCorreoResponseObject, error) {
	u, err := h.svc.BuscarUsuarioPorCorreo(ctx, string(request.Params.Email))
	if err != nil {
		return nil, err
	}
	return httpapi.BuscarUsuarioPorCorreo200JSONResponse(toUsuarioCorreo(u)), nil
}

// ListarRoles obtiene el catálogo de roles para administradores.
func (h *Handler) ListarRoles(ctx context.Context, request httpapi.ListarRolesRequestObject) (httpapi.ListarRolesResponseObject, error) {
	roles, err := h.svc.ListarRoles(ctx)
	if err != nil {
		return nil, err
	}

	respuesta := make([]httpapi.Rol, len(roles))
	for i, rol := range roles {
		respuesta[i] = httpapi.Rol{Id: rol.ID, Nombre: rol.Nombre}
	}
	return httpapi.ListarRoles200JSONResponse(respuesta), nil
}

func toRol(d sqlc.Role) httpapi.Rol {
	return httpapi.Rol{
		Id:     d.ID,
		Nombre: d.Nombre,
	}
}

func (h *Handler) CrearRol(ctx context.Context, request httpapi.CrearRolRequestObject) (httpapi.CrearRolResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}

	d, err := h.svc.CrearRol(ctx, userID, request.Body.Nombre)
	if err != nil {
		return nil, err
	}

	return httpapi.CrearRol201JSONResponse(toRol(d)), nil
}

func (h *Handler) ActualizarRol(ctx context.Context, request httpapi.ActualizarRolRequestObject) (httpapi.ActualizarRolResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}

	d, err := h.svc.ActualizarRol(ctx, userID, request.RolId, request.Body.Nombre)
	if err != nil {
		return nil, err
	}

	return httpapi.ActualizarRol200JSONResponse(toRol(d)), nil
}

func (h *Handler) BorrarRol(ctx context.Context, request httpapi.BorrarRolRequestObject) (httpapi.BorrarRolResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}

	err := h.svc.EliminarRol(ctx, userID, request.RolId)
	if err != nil {
		return nil, err
	}

	return httpapi.BorrarRol204Response{}, nil
}

// CambiarRolUsuario cambia el rol de un usuario. Que quien llama sea admin lo
// exige el middleware (security: bearerAuth: [admin]); el servicio impide que
// cambie su propio rol.
func (h *Handler) CambiarRolUsuario(ctx context.Context, request httpapi.CambiarRolUsuarioRequestObject) (httpapi.CambiarRolUsuarioResponseObject, error) {
	actorID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}

	u, err := h.svc.CambiarRol(ctx, actorID, request.UserId, request.Body.Rol)
	if err != nil {
		return nil, err
	}

	return httpapi.CambiarRolUsuario200JSONResponse(toUsuarioRol(u)), nil
}

// SuspenderUsuario suspende una cuenta. Que quien llama sea admin lo exige el
// middleware; las demás reglas, el servicio.
func (h *Handler) SuspenderUsuario(ctx context.Context, request httpapi.SuspenderUsuarioRequestObject) (httpapi.SuspenderUsuarioResponseObject, error) {
	actorID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}
	if err := h.svc.Suspender(ctx, actorID, request.UserId); err != nil {
		return nil, err
	}
	return httpapi.SuspenderUsuario204Response{}, nil
}

// ReactivarUsuario levanta la suspensión de una cuenta.
func (h *Handler) ReactivarUsuario(ctx context.Context, request httpapi.ReactivarUsuarioRequestObject) (httpapi.ReactivarUsuarioResponseObject, error) {
	actorID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}
	if err := h.svc.Reactivar(ctx, actorID, request.UserId); err != nil {
		return nil, err
	}
	return httpapi.ReactivarUsuario204Response{}, nil
}

func toUsuarioRol(u UsuarioConRol) httpapi.UsuarioRol {
	var email *openapi_types.Email
	if u.Email != nil {
		e := openapi_types.Email(*u.Email)
		email = &e
	}

	return httpapi.UsuarioRol{
		Id:            u.ID,
		Username:      u.Username,
		Email:         email,
		RolName:       u.RolNombre,
		DependenciaId: u.DependenciaID,
	}
}
