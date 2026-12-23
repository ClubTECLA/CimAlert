package denuncia

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

// store es lo que el servicio necesita de Store; los tests lo cumplen con un
// falso en memoria.
type store interface {
	ListarMotivos(ctx context.Context, incluirInactivos bool) ([]sqlc.MotivosDenuncium, error)
	ObtenerMotivo(ctx context.Context, id int) (sqlc.MotivosDenuncium, error)
	CrearMotivoTx(ctx context.Context, actorID uuid.UUID, nombre string, descripcion *string) (sqlc.MotivosDenuncium, error)
	ActualizarMotivoTx(ctx context.Context, actorID uuid.UUID, id int, nombre *string, descripcion *string, estaActivo *bool) (sqlc.MotivosDenuncium, error)
	BorrarMotivo(ctx context.Context, actorID uuid.UUID, id int) error
	ListarMotivosPorIDs(ctx context.Context, motivoIDs []int) ([]sqlc.MotivosDenuncium, error)
	ComentarioPerteneceAReporte(ctx context.Context, comentarioID int, reporteID uuid.UUID) error
	DenunciaComentarioPorUsuario(ctx context.Context, comentarioID int, userID uuid.UUID) (sqlc.ComentarioDenuncia, error)
	CrearDenunciaComentario(ctx context.Context, arg CrearDenunciaComentarioParams) (sqlc.ComentarioDenuncia, error)
	AgregarMotivosDenunciaComentario(ctx context.Context, denunciaID int, motivoIDs []int) error
	ListarMotivosDenunciaComentario(ctx context.Context, denunciaID int) ([]sqlc.MotivosDenuncium, error)
	MultimediaPerteneceAReporte(ctx context.Context, multimediaID int, reporteID uuid.UUID) error
	DenunciaMultimediaPorUsuario(ctx context.Context, multimediaID int, userID uuid.UUID) (sqlc.MultimediaDenuncia, error)
	CrearDenunciaMultimedia(ctx context.Context, arg CrearDenunciaMultimediaParams) (sqlc.MultimediaDenuncia, error)
	AgregarMotivosDenunciaMultimedia(ctx context.Context, denunciaID int, motivoIDs []int) error
	ListarMotivosDenunciaMultimedia(ctx context.Context, denunciaID int) ([]sqlc.MotivosDenuncium, error)
}

// Service implementa las reglas de negocio de motivos y denuncias.
type Service struct {
	store store
}

func NewService(store store) *Service {
	return &Service{store: store}
}

// --- Catálogo de motivos ---------------------------------------------------

func (s *Service) ListarMotivos(ctx context.Context, incluirInactivos bool) ([]sqlc.MotivosDenuncium, error) {
	motivos, err := s.store.ListarMotivos(ctx, incluirInactivos)
	if err != nil {
		return nil, err
	}
	if motivos == nil {
		return []sqlc.MotivosDenuncium{}, nil
	}
	return motivos, nil
}

func (s *Service) ObtenerMotivo(ctx context.Context, id int) (sqlc.MotivosDenuncium, error) {
	m, err := s.store.ObtenerMotivo(ctx, id)
	if err != nil {
		if db.IsNotFound(err) {
			return sqlc.MotivosDenuncium{}, ErrMotivoNotFound
		}
		return sqlc.MotivosDenuncium{}, err
	}
	return m, nil
}

func (s *Service) CrearMotivo(ctx context.Context, actorID uuid.UUID, nuevo NuevoMotivo) (sqlc.MotivosDenuncium, error) {
	nombre := ""
	if nuevo.Nombre != "" {
		nombre = nuevo.Nombre
	}
	nombre = strings.TrimSpace(nombre)
	if nombre == "" || utf8.RuneCountInString(nombre) > maxMotivoNombre {
		return sqlc.MotivosDenuncium{}, fmt.Errorf("%w: nombre debe tener entre 1 y %d caracteres", ErrMotivoInvalido, maxMotivoNombre)
	}

	m, err := s.store.CrearMotivoTx(ctx, actorID, nombre, nuevo.Descripcion)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return sqlc.MotivosDenuncium{}, ErrNombreMotivoTaken
		}
		return sqlc.MotivosDenuncium{}, err
	}
	return m, nil
}

func (s *Service) ActualizarMotivo(ctx context.Context, actorID uuid.UUID, id int, act ActualizarMotivoParams) (sqlc.MotivosDenuncium, error) {
	if act.Nombre != nil {
		n := strings.TrimSpace(*act.Nombre)
		if n == "" || utf8.RuneCountInString(n) > maxMotivoNombre {
			return sqlc.MotivosDenuncium{}, fmt.Errorf("%w: nombre debe tener entre 1 y %d caracteres", ErrMotivoInvalido, maxMotivoNombre)
		}
		act.Nombre = &n
	}

	m, err := s.store.ActualizarMotivoTx(ctx, actorID, id, act.Nombre, act.Descripcion, act.EstaActivo)
	if err != nil {
		if db.IsNotFound(err) {
			return sqlc.MotivosDenuncium{}, ErrMotivoNotFound
		}
		if db.IsUniqueViolation(err) {
			return sqlc.MotivosDenuncium{}, ErrNombreMotivoTaken
		}
		return sqlc.MotivosDenuncium{}, err
	}
	return m, nil
}

func (s *Service) BorrarMotivo(ctx context.Context, actorID uuid.UUID, id int) error {
	return s.store.BorrarMotivo(ctx, actorID, id)
}

// validarMotivosIDs comprueba que todos los IDs enviados existan y estén
// activos, devolviéndolos sin repetidos y en el orden recibido.
func (s *Service) validarMotivosIDs(ctx context.Context, motivoIDs []int) ([]int, error) {
	if len(motivoIDs) == 0 {
		return nil, ErrMotivosVacios
	}

	motivos, err := s.store.ListarMotivosPorIDs(ctx, motivoIDs)
	if err != nil {
		return nil, err
	}

	encontrados := map[int]sqlc.MotivosDenuncium{}
	for _, m := range motivos {
		encontrados[m.ID] = m
	}

	vistos := map[int]bool{}
	var unicos []int
	for _, id := range motivoIDs {
		if vistos[id] {
			continue
		}
		vistos[id] = true
		m, ok := encontrados[id]
		if !ok || !m.EstaActivo {
			return nil, ErrMotivoInvalido
		}
		unicos = append(unicos, id)
	}
	return unicos, nil
}

// --- Denuncias de comentarios ---------------------------------------------

func (s *Service) CrearDenunciaComentario(ctx context.Context, reporteID uuid.UUID, comentarioID int, userID uuid.UUID, motivoIDs []int, detalle *string) (DenunciaConMotivos, error) {
	motivoIDs, err := s.validarMotivosIDs(ctx, motivoIDs)
	if err != nil {
		return DenunciaConMotivos{}, err
	}
	if detalle != nil && utf8.RuneCountInString(*detalle) > maxDetalle {
		return DenunciaConMotivos{}, ErrDetalleMuyLargo
	}

	if err := s.store.ComentarioPerteneceAReporte(ctx, comentarioID, reporteID); err != nil {
		if db.IsNotFound(err) {
			return DenunciaConMotivos{}, ErrComentarioNotFound
		}
		return DenunciaConMotivos{}, err
	}

	existente, err := s.store.DenunciaComentarioPorUsuario(ctx, comentarioID, userID)
	if err != nil && !db.IsNotFound(err) {
		return DenunciaConMotivos{}, err
	}

	if err == nil {
		// Ya existe una denuncia de este usuario para este comentario:
		// solo se agregan los motivos que aún no tiene.
		ya, err := s.store.ListarMotivosDenunciaComentario(ctx, existente.ID)
		if err != nil {
			return DenunciaConMotivos{}, err
		}
		yaMap := map[int]bool{}
		for _, m := range ya {
			yaMap[m.ID] = true
		}
		var nuevos []int
		for _, id := range motivoIDs {
			if !yaMap[id] {
				nuevos = append(nuevos, id)
			}
		}
		if len(nuevos) == 0 {
			return DenunciaConMotivos{}, ErrDenunciaDuplicada
		}
		if err := s.store.AgregarMotivosDenunciaComentario(ctx, existente.ID, nuevos); err != nil {
			if db.IsUniqueViolation(err) {
				return DenunciaConMotivos{}, ErrDenunciaDuplicada
			}
			if db.IsForeignKeyViolation(err, "comentario_denuncia_motivos_motivo_id_fkey") {
				return DenunciaConMotivos{}, ErrMotivoInvalido
			}
			return DenunciaConMotivos{}, err
		}
		motivos, err := s.store.ListarMotivosDenunciaComentario(ctx, existente.ID)
		if err != nil {
			return DenunciaConMotivos{}, err
		}
		return denunciaComentarioADominio(existente, motivos), nil
	}

	d, err := s.store.CrearDenunciaComentario(ctx, CrearDenunciaComentarioParams{
		ComentarioID: comentarioID,
		ReporteID:    reporteID,
		UserID:       userID,
		Detalle:      detalle,
		MotivoIDs:    motivoIDs,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return DenunciaConMotivos{}, ErrDenunciaDuplicada
		}
		if db.IsForeignKeyViolation(err, "comentario_denuncia_motivos_motivo_id_fkey") {
			return DenunciaConMotivos{}, ErrMotivoInvalido
		}
		if db.IsForeignKeyViolation(err, "comentario_denuncias_comentario_id_fkey") ||
			db.IsForeignKeyViolation(err, "comentario_denuncias_reporte_id_fkey") {
			return DenunciaConMotivos{}, ErrComentarioNotFound
		}
		return DenunciaConMotivos{}, err
	}
	motivos, err := s.store.ListarMotivosDenunciaComentario(ctx, d.ID)
	if err != nil {
		return DenunciaConMotivos{}, err
	}
	return denunciaComentarioADominio(d, motivos), nil
}

// --- Denuncias de multimedia ----------------------------------------------

func (s *Service) CrearDenunciaMultimedia(ctx context.Context, reporteID uuid.UUID, multimediaID int, userID uuid.UUID, motivoIDs []int, detalle *string) (DenunciaConMotivos, error) {
	motivoIDs, err := s.validarMotivosIDs(ctx, motivoIDs)
	if err != nil {
		return DenunciaConMotivos{}, err
	}
	if detalle != nil && utf8.RuneCountInString(*detalle) > maxDetalle {
		return DenunciaConMotivos{}, ErrDetalleMuyLargo
	}

	if err := s.store.MultimediaPerteneceAReporte(ctx, multimediaID, reporteID); err != nil {
		if db.IsNotFound(err) {
			return DenunciaConMotivos{}, ErrMultimediaNotFound
		}
		return DenunciaConMotivos{}, err
	}

	existente, err := s.store.DenunciaMultimediaPorUsuario(ctx, multimediaID, userID)
	if err != nil && !db.IsNotFound(err) {
		return DenunciaConMotivos{}, err
	}

	if err == nil {
		ya, err := s.store.ListarMotivosDenunciaMultimedia(ctx, existente.ID)
		if err != nil {
			return DenunciaConMotivos{}, err
		}
		yaMap := map[int]bool{}
		for _, m := range ya {
			yaMap[m.ID] = true
		}
		var nuevos []int
		for _, id := range motivoIDs {
			if !yaMap[id] {
				nuevos = append(nuevos, id)
			}
		}
		if len(nuevos) == 0 {
			return DenunciaConMotivos{}, ErrDenunciaDuplicada
		}
		if err := s.store.AgregarMotivosDenunciaMultimedia(ctx, existente.ID, nuevos); err != nil {
			if db.IsUniqueViolation(err) {
				return DenunciaConMotivos{}, ErrDenunciaDuplicada
			}
			if db.IsForeignKeyViolation(err, "multimedia_denuncia_motivos_motivo_id_fkey") {
				return DenunciaConMotivos{}, ErrMotivoInvalido
			}
			return DenunciaConMotivos{}, err
		}
		motivos, err := s.store.ListarMotivosDenunciaMultimedia(ctx, existente.ID)
		if err != nil {
			return DenunciaConMotivos{}, err
		}
		return denunciaMultimediaADominio(existente, motivos), nil
	}

	d, err := s.store.CrearDenunciaMultimedia(ctx, CrearDenunciaMultimediaParams{
		MultimediaID: multimediaID,
		ReporteID:    reporteID,
		UserID:       userID,
		Detalle:      detalle,
		MotivoIDs:    motivoIDs,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return DenunciaConMotivos{}, ErrDenunciaDuplicada
		}
		if db.IsForeignKeyViolation(err, "multimedia_denuncia_motivos_motivo_id_fkey") {
			return DenunciaConMotivos{}, ErrMotivoInvalido
		}
		if db.IsForeignKeyViolation(err, "multimedia_denuncias_multimedia_id_fkey") ||
			db.IsForeignKeyViolation(err, "multimedia_denuncias_reporte_id_fkey") {
			return DenunciaConMotivos{}, ErrMultimediaNotFound
		}
		return DenunciaConMotivos{}, err
	}
	motivos, err := s.store.ListarMotivosDenunciaMultimedia(ctx, d.ID)
	if err != nil {
		return DenunciaConMotivos{}, err
	}
	return denunciaMultimediaADominio(d, motivos), nil
}

// --- Helpers de conversión -------------------------------------------------

func denunciaComentarioADominio(d sqlc.ComentarioDenuncia, motivos []sqlc.MotivosDenuncium) DenunciaConMotivos {
	out := DenunciaConMotivos{
		ID:          d.ID,
		ContenidoID: d.ComentarioID,
		ReporteID:   d.ReporteID,
		UserID:      d.UserID,
		Detalle:     d.Detalle,
		CreatedAt:   d.CreatedAt,
	}
	for _, m := range motivos {
		out.Motivos = append(out.Motivos, toMotivoItem(m))
	}
	return out
}

func denunciaMultimediaADominio(d sqlc.MultimediaDenuncia, motivos []sqlc.MotivosDenuncium) DenunciaConMotivos {
	out := DenunciaConMotivos{
		ID:          d.ID,
		ContenidoID: d.MultimediaID,
		ReporteID:   d.ReporteID,
		UserID:      d.UserID,
		Detalle:     d.Detalle,
		CreatedAt:   d.CreatedAt,
	}
	for _, m := range motivos {
		out.Motivos = append(out.Motivos, toMotivoItem(m))
	}
	return out
}
