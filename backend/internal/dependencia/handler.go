package dependencia

import (
	"context"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/ClubTECLA/cimalert/backend/internal/httperr"
	"github.com/ClubTECLA/cimalert/backend/internal/middleware"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/google/uuid"
)

// Handler implementa las operaciones de dependencias del contrato; el
// servidor lo embebe junto con los de las demás funcionalidades.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func toDependenciaRespuesta(d Dependencia) httpapi.Dependencia {
	return httpapi.Dependencia{
		Id:         d.ID,
		Nombre:     d.Nombre,
		EstaActiva: d.EstaActiva,
		// CreatedAt se deja nil: sqlc no lo trae de la tabla dependencias.
	}
}

// ListarDependencias devuelve las dependencias disponibles. Es pública,
// no requiere autenticación.
func (h *Handler) ListarDependencias(ctx context.Context, request httpapi.ListarDependenciasRequestObject) (httpapi.ListarDependenciasResponseObject, error) {
	incluir := request.Params.IncluirInactivas != nil && *request.Params.IncluirInactivas

	dependencias, err := h.svc.ListarDependencias(ctx, incluir)
	if err != nil {
		return nil, err
	}

	out := make(httpapi.ListarDependencias200JSONResponse, 0, len(dependencias))
	for _, d := range dependencias {
		out = append(out, toDependenciaRespuesta(d))
	}
	return out, nil
}

// CrearDependencia da de alta una dependencia nueva. Solo administradores.
func (h *Handler) CrearDependencia(ctx context.Context, request httpapi.CrearDependenciaRequestObject) (httpapi.CrearDependenciaResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}

	d, err := h.svc.CrearDependencia(ctx, userID, request.Body.Nombre)
	if err != nil {
		return nil, err
	}
	return httpapi.CrearDependencia201JSONResponse(toDependenciaRespuesta(d)), nil
}

// ObtenerDependencia devuelve una dependencia por su ID. Es pública.
func (h *Handler) ObtenerDependencia(ctx context.Context, request httpapi.ObtenerDependenciaRequestObject) (httpapi.ObtenerDependenciaResponseObject, error) {
	d, err := h.svc.ObtenerDependencia(ctx, request.DependenciaId)
	if err != nil {
		return nil, err
	}
	return httpapi.ObtenerDependencia200JSONResponse(toDependenciaRespuesta(d)), nil
}

// ActualizarDependencia actualiza una dependencia existente. Solo administradores.
func (h *Handler) ActualizarDependencia(ctx context.Context, request httpapi.ActualizarDependenciaRequestObject) (httpapi.ActualizarDependenciaResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}

	d, err := h.svc.ActualizarDependencia(ctx, userID, request.DependenciaId, request.Body.Nombre, request.Body.EstaActiva)
	if err != nil {
		return nil, err
	}
	return httpapi.ActualizarDependencia200JSONResponse(toDependenciaRespuesta(d)), nil
}

// BorrarDependencia borra una dependencia. Solo administradores. No se puede
// borrar si tiene reportes asignados.
func (h *Handler) BorrarDependencia(ctx context.Context, request httpapi.BorrarDependenciaRequestObject) (httpapi.BorrarDependenciaResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}

	if err := h.svc.BorrarDependencia(ctx, userID, request.DependenciaId); err != nil {
		return nil, err
	}
	return httpapi.BorrarDependencia204Response{}, nil
}

// toUsuarioRespuesta convierte una fila de sqlc.User en el tipo de respuesta
// HTTP, incluyendo dependencia_id para que la respuesta sirva como read-back
// de la membresía asignada.
func toUsuarioRespuesta(u sqlc.User) httpapi.Usuario {
	var email openapi_types.Email
	if u.Email != nil {
		email = openapi_types.Email(*u.Email)
	}
	return httpapi.Usuario{
		Id:             u.ID,
		Email:          email,
		RolId:          u.RolID,
		Username:       u.Username,
		CreatedAt:      u.CreatedAt,
		TerminosVersion: u.TerminosVersion,
		DependenciaId:  u.DependenciaID,
	}
}

// AsignarDependenciaUsuario asigna (o desasigna, con dependencia_id nulo) una
// dependencia a un usuario. Solo administradores.
func (h *Handler) AsignarDependenciaUsuario(ctx context.Context, request httpapi.AsignarDependenciaUsuarioRequestObject) (httpapi.AsignarDependenciaUsuarioResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}

	var dependenciaID *uuid.UUID
	if request.Body != nil {
		dependenciaID = request.Body.DependenciaId
	}

	u, err := h.svc.AsignarDependenciaUsuario(ctx, userID, request.UserId, dependenciaID)
	if err != nil {
		return nil, err
	}

	return httpapi.AsignarDependenciaUsuario200JSONResponse(toUsuarioRespuesta(u)), nil
}

// DesasignarDependenciaUsuario quita la dependencia de un usuario. Solo
// administradores.
func (h *Handler) DesasignarDependenciaUsuario(ctx context.Context, request httpapi.DesasignarDependenciaUsuarioRequestObject) (httpapi.DesasignarDependenciaUsuarioResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}

	u, err := h.svc.DesasignarDependenciaUsuario(ctx, userID, request.UserId)
	if err != nil {
		return nil, err
	}

	return httpapi.DesasignarDependenciaUsuario200JSONResponse(toUsuarioRespuesta(u)), nil
}
