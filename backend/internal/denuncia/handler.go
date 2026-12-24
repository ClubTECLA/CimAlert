package denuncia

import (
	"context"
	"unicode/utf8"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/ClubTECLA/cimalert/backend/internal/httperr"
	"github.com/ClubTECLA/cimalert/backend/internal/middleware"
)

// Handler implementa las operaciones de motivos y denuncias del contrato.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func toMotivoDenunciaHTTP(m sqlc.MotivosDenuncium) httpapi.MotivoDenuncia {
	return httpapi.MotivoDenuncia{
		Id:          m.ID,
		Nombre:      m.Nombre,
		Descripcion: m.Descripcion,
		EstaActivo:  m.EstaActivo,
		CreatedAt:   m.CreatedAt,
	}
}

func toMotivosItems(motivos []MotivoItem) []httpapi.MotivoDenunciaItem {
	out := make([]httpapi.MotivoDenunciaItem, 0, len(motivos))
	for _, m := range motivos {
		out = append(out, httpapi.MotivoDenunciaItem{Id: m.ID, Nombre: m.Nombre})
	}
	return out
}

func denunciaComentarioAHTTP(c DenunciaConMotivos) httpapi.DenunciaComentario {
	return httpapi.DenunciaComentario{
		Id:           c.ID,
		ComentarioId: c.ContenidoID,
		ReporteId:    c.ReporteID,
		UserId:       c.UserID,
		Detalle:      c.Detalle,
		CreatedAt:    c.CreatedAt,
		Motivos:      toMotivosItems(c.Motivos),
	}
}

func denunciaMultimediaAHTTP(c DenunciaConMotivos) httpapi.DenunciaMultimedia {
	return httpapi.DenunciaMultimedia{
		Id:           c.ID,
		MultimediaId: c.ContenidoID,
		ReporteId:    c.ReporteID,
		UserId:       c.UserID,
		Detalle:      c.Detalle,
		CreatedAt:    c.CreatedAt,
		Motivos:      toMotivosItems(c.Motivos),
	}
}

// ListarMotivosDenuncia devuelve los motivos disponibles. Autenticado.
func (h *Handler) ListarMotivosDenuncia(ctx context.Context, request httpapi.ListarMotivosDenunciaRequestObject) (httpapi.ListarMotivosDenunciaResponseObject, error) {
	params := request.Params
	incluir := params.IncluirInactivos != nil && *params.IncluirInactivos

	motivos, err := h.svc.ListarMotivos(ctx, incluir)
	if err != nil {
		return nil, err
	}

	out := make(httpapi.ListarMotivosDenuncia200JSONResponse, 0, len(motivos))
	for _, m := range motivos {
		out = append(out, toMotivoDenunciaHTTP(m))
	}
	return out, nil
}

// CrearMotivoDenuncia registra un nuevo motivo. Solo roles de gestión.
func (h *Handler) CrearMotivoDenuncia(ctx context.Context, request httpapi.CrearMotivoDenunciaRequestObject) (httpapi.CrearMotivoDenunciaResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}
	rol, _ := middleware.RolFromContext(ctx)
	if !PuedeGestionar(rol) {
		return nil, ErrNoGestionaMotivos
	}

	b := request.Body
	if b.Nombre == "" || utf8.RuneCountInString(b.Nombre) > maxMotivoNombre {
		return nil, ErrMotivoInvalido
	}

	m, err := h.svc.CrearMotivo(ctx, userID, NuevoMotivo{
		Nombre:      b.Nombre,
		Descripcion: b.Descripcion,
	})
	if err != nil {
		return nil, err
	}
	return httpapi.CrearMotivoDenuncia201JSONResponse(toMotivoDenunciaHTTP(m)), nil
}

// ObtenerMotivoDenuncia devuelve un motivo por ID. Autenticado.
func (h *Handler) ObtenerMotivoDenuncia(ctx context.Context, request httpapi.ObtenerMotivoDenunciaRequestObject) (httpapi.ObtenerMotivoDenunciaResponseObject, error) {
	m, err := h.svc.ObtenerMotivo(ctx, int(request.MotivoId))
	if err != nil {
		return nil, err
	}
	return httpapi.ObtenerMotivoDenuncia200JSONResponse(toMotivoDenunciaHTTP(m)), nil
}

// ActualizarMotivoDenuncia edita un motivo. Solo roles de gestión.
func (h *Handler) ActualizarMotivoDenuncia(ctx context.Context, request httpapi.ActualizarMotivoDenunciaRequestObject) (httpapi.ActualizarMotivoDenunciaResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}
	rol, _ := middleware.RolFromContext(ctx)
	if !PuedeGestionar(rol) {
		return nil, ErrNoGestionaMotivos
	}

	m, err := h.svc.ActualizarMotivo(ctx, userID, int(request.MotivoId), ActualizarMotivoParams{
		Nombre:      request.Body.Nombre,
		Descripcion: request.Body.Descripcion,
		EstaActivo:  request.Body.EstaActivo,
	})
	if err != nil {
		return nil, err
	}
	return httpapi.ActualizarMotivoDenuncia200JSONResponse(toMotivoDenunciaHTTP(m)), nil
}

// BorrarMotivoDenuncia borra un motivo. Solo roles de gestión.
func (h *Handler) BorrarMotivoDenuncia(ctx context.Context, request httpapi.BorrarMotivoDenunciaRequestObject) (httpapi.BorrarMotivoDenunciaResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}
	rol, _ := middleware.RolFromContext(ctx)
	if !PuedeGestionar(rol) {
		return nil, ErrNoGestionaMotivos
	}

	if err := h.svc.BorrarMotivo(ctx, userID, int(request.MotivoId)); err != nil {
		return nil, err
	}
	return httpapi.BorrarMotivoDenuncia204Response{}, nil
}

// DenunciarComentario registra una denuncia de un comentario. Cualquier
// usuario autenticado.
func (h *Handler) DenunciarComentario(ctx context.Context, request httpapi.DenunciarComentarioRequestObject) (httpapi.DenunciarComentarioResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}

	b := request.Body
	d, err := h.svc.CrearDenunciaComentario(ctx, CrearDenunciaParams{
		ContenidoID: int(request.ComentarioId),
		ReporteID:   request.ReporteId,
		UserID:      userID,
		Detalle:     b.Detalle,
		MotivoIDs:   b.MotivoIds,
	})
	if err != nil {
		return nil, err
	}
	return httpapi.DenunciarComentario201JSONResponse(denunciaComentarioAHTTP(d)), nil
}

// DenunciarMultimedia registra una denuncia de un archivo multimedia.
func (h *Handler) DenunciarMultimedia(ctx context.Context, request httpapi.DenunciarMultimediaRequestObject) (httpapi.DenunciarMultimediaResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}

	b := request.Body
	d, err := h.svc.CrearDenunciaMultimedia(ctx, CrearDenunciaParams{
		ContenidoID: int(request.MultimediaId),
		ReporteID:   request.ReporteId,
		UserID:      userID,
		Detalle:     b.Detalle,
		MotivoIDs:   b.MotivoIds,
	})
	if err != nil {
		return nil, err
	}
	return httpapi.DenunciarMultimedia201JSONResponse(denunciaMultimediaAHTTP(d)), nil
}
