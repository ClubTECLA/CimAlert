package multimedia

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/multimedia/procesamiento"
	"github.com/ClubTECLA/cimalert/backend/internal/reporte"
	"github.com/google/uuid"
)

// tiempoLimpieza es lo que se espera al servicio multimedia o a la base para
// terminar una limpieza o un borrado, aunque el cliente ya haya cancelado la
// petición.
const tiempoLimpieza = 10 * time.Second

// store es lo que el servicio necesita de la base; *Store lo cumple y los
// tests lo cumplen con un falso en memoria.
type store interface {
	EsCreadorDeReporte(ctx context.Context, arg sqlc.EsCreadorDeReporteParams) (bool, error)
	CreateMultimedia(ctx context.Context, arg sqlc.CreateMultimediaParams) (sqlc.Multimedia, error)
	ExisteReporte(ctx context.Context, id uuid.UUID) (bool, error)
	GetMultimediaDeReporte(ctx context.Context, arg sqlc.GetMultimediaDeReporteParams) (sqlc.Multimedia, error)
	EliminarMultimedia(ctx context.Context, arg EliminarTxParams) error
	PuedeEliminarReporte(ctx context.Context, userID uuid.UUID, reporteID uuid.UUID) (bool, error)
}

// Cliente es lo que este servicio necesita del servicio multimedia, que solo
// guarda y borra archivos.
type Cliente interface {
	Subir(ctx context.Context, carpeta, extension string, archivo io.Reader) (string, error)
	Borrar(ctx context.Context, path string) error
}

// OpcionesFoto reúne los límites con los que se valida una foto.
type OpcionesFoto struct {
	MaxBytes   int64 // tamaño máximo del archivo recibido
	MaxPixeles int64 // máximo de píxeles (ancho por alto)
}

// OpcionesVideo reúne los límites con los que se valida un video.
type OpcionesVideo struct {
	MaxBytes    int64         // tamaño máximo del archivo recibido
	MaxDuracion time.Duration // duración máxima
}

type Service struct {
	store      store
	multimedia Cliente
	foto       OpcionesFoto
	video      OpcionesVideo
}

// NewService crea un servicio de multimedia con la store, el cliente de multimedia y los límites de foto y de video dados.
func NewService(store store, multimedia Cliente, foto OpcionesFoto, video OpcionesVideo) *Service {
	return &Service{store: store, multimedia: multimedia, foto: foto, video: video}
}

// Subir valida la foto o el video, le quita los metadatos y lo guarda en
// multimedia a nombre de userID. Puede subirlo quien creó o confirmó el reporte,
// o un rol que gestiona reportes; los demás reciben ErrSinPermiso, exista o no
// el reporte. Si no existe, quien gestiona recibe ErrReporteNotFound. Devuelve
// ErrYaExiste si el usuario ya subió un archivo.
func (s *Service) Subir(ctx context.Context, reporteID, userID uuid.UUID, rol string, archivo io.Reader) (sqlc.Multimedia, error) {
	esCreador, err := s.store.EsCreadorDeReporte(ctx, sqlc.EsCreadorDeReporteParams{
		UserID:    userID,
		ReporteID: reporteID,
	})
	if err != nil {
		return sqlc.Multimedia{}, err
	}
	if !esCreador {
		if !reporte.PuedeGestionar(rol) {
			return sqlc.Multimedia{}, ErrSinPermiso
		}
		existe, err := s.store.ExisteReporte(ctx, reporteID)
		if err != nil {
			return sqlc.Multimedia{}, err
		}
		if !existe {
			return sqlc.Multimedia{}, ErrReporteNotFound
		}
	}

	contenido, tipo, err := s.procesar(archivo)
	if err != nil {
		return sqlc.Multimedia{}, err
	}

	path, err := s.multimedia.Subir(ctx, "reportes/"+reporteID.String(), string(tipo), bytes.NewReader(contenido))
	if err != nil {
		return sqlc.Multimedia{}, err
	}

	m, err := s.store.CreateMultimedia(ctx, sqlc.CreateMultimediaParams{
		ReporteID: reporteID,
		Path:      path,
		UserID:    userID,
	})
	if err != nil {
		s.borrarHuerfano(ctx, path)
		if db.IsUniqueViolation(err) {
			return sqlc.Multimedia{}, ErrYaExiste
		}
		return sqlc.Multimedia{}, err
	}
	return m, nil
}

// Borrar borra para siempre el archivo multimediaID del reporte reporteID:
// primero lo borra del servicio multimedia y después borra su fila y registra
// el borrado en el historial. Devuelve ErrBorrarNoPermitido si el usuario no
// tiene permiso sobre la dependencia del reporte, ErrNotFound si el archivo no
// existe o no es de ese reporte, y almacen.ErrNoDisponible si el servicio
// multimedia no responde.
func (s *Service) Borrar(ctx context.Context, reporteID uuid.UUID, multimediaID int, userID uuid.UUID, rol string) error {
	// Un usuario de la dependencia B no puede borrar multimedia de un reporte
	// de la dependencia A. Sí puede borrar de su propia dependencia o de
	// reportes sin dependencia asignada.
	puede, err := s.store.PuedeEliminarReporte(ctx, userID, reporteID)
	if err != nil {
		return err
	}
	if !puede {
		return ErrBorrarNoPermitido
	}

	m, err := s.store.GetMultimediaDeReporte(ctx, sqlc.GetMultimediaDeReporteParams{
		ID:        multimediaID,
		ReporteID: reporteID,
	})
	if db.IsNotFound(err) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	// Si el servicio multimedia falla, la fila se queda para poder reintentar.
	if err := s.borrarArchivo(ctx, m.Path); err != nil {
		return err
	}

	err = s.eliminarFila(ctx, EliminarTxParams{
		ID:        multimediaID,
		ReporteID: reporteID,
		ActorID:   userID,
		Rol:       rol,
	})
	if db.IsNotFound(err) {
		return ErrNotFound // otra petición la borró primero
	}
	if err != nil {
		slog.ErrorContext(ctx, "multimedia file deleted but its row and historial event were not saved",
			"multimedia_id", m.ID, "reporte_id", m.ReporteID, "path", m.Path,
			"uploader_id", m.UserID, "deleted_by", userID, "rol", rol, "error", err)
		return err
	}
	return nil
}

// borrarArchivo borra path del servicio multimedia con un contexto propio,
// para que termine aunque el cliente haya cancelado la petición.
func (s *Service) borrarArchivo(ctx context.Context, path string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), tiempoLimpieza)
	defer cancel()
	return s.multimedia.Borrar(ctx, path)
}

// eliminarFila borra la fila del archivo y registra el borrado en el
// historial con un contexto propio, por la misma razón que borrarArchivo.
func (s *Service) eliminarFila(ctx context.Context, arg EliminarTxParams) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), tiempoLimpieza)
	defer cancel()
	return s.store.EliminarMultimedia(ctx, arg)
}

// procesar lee el archivo, detecta si es una foto (JPEG) o un video (MP4), lo valida
// con los límites de su tipo y devuelve su versión sin metadatos.
func (s *Service) procesar(archivo io.Reader) ([]byte, procesamiento.Tipo, error) {
	maxGeneral := max(s.foto.MaxBytes, s.video.MaxBytes)
	original, err := io.ReadAll(io.LimitReader(archivo, maxGeneral+1))
	if err != nil {
		return nil, "", fmt.Errorf("leer archivo: %w", err)
	}
	if int64(len(original)) > maxGeneral {
		return nil, "", ErrArchivoMuyGrande
	}

	tipo, err := procesamiento.DetectarTipo(original)
	if err != nil {
		// Lo que no es video se mide con el límite de la foto, como antes de aceptar videos.
		if int64(len(original)) > s.foto.MaxBytes {
			return nil, "", ErrArchivoMuyGrande
		}
		return nil, "", errorDeProcesamiento(err)
	}

	var limpio []byte
	switch tipo {
	case procesamiento.TipoVideo:
		limpio, err = s.procesarVideo(original)
	default:
		limpio, err = s.procesarFoto(original)
	}
	if err != nil {
		return nil, "", err
	}
	return limpio, tipo, nil
}

// procesarFoto comprueba que original sea un JPEG permitido y devuelve su versión sin metadatos.
func (s *Service) procesarFoto(original []byte) ([]byte, error) {
	if int64(len(original)) > s.foto.MaxBytes {
		return nil, ErrArchivoMuyGrande
	}
	if err := procesamiento.ValidarImagen(bytes.NewReader(original), s.foto.MaxPixeles); err != nil {
		return nil, errorDeProcesamiento(err)
	}
	limpia, err := procesamiento.QuitarMetadatos(original)
	if err != nil {
		return nil, errorDeProcesamiento(err)
	}
	return limpia, nil
}

// procesarVideo comprueba que original sea un MP4 permitido y devuelve su versión sin metadatos.
func (s *Service) procesarVideo(original []byte) ([]byte, error) {
	if int64(len(original)) > s.video.MaxBytes {
		return nil, ErrArchivoMuyGrande
	}
	limpio, err := procesamiento.ProcesarVideo(original, s.video.MaxDuracion)
	if err != nil {
		return nil, errorDeProcesamiento(err)
	}
	return limpio, nil
}

// errorDeProcesamiento traduce los errores de la imagen o del video a errores de dominio.
// Cualquier otro se devuelve tal cual.
func errorDeProcesamiento(err error) error {
	switch {
	case errors.Is(err, procesamiento.ErrFormatoNoSoportado):
		return fmt.Errorf("%w: formato no soportado (solo JPEG o MP4): %v", ErrArchivoInvalido, err)
	case errors.Is(err, procesamiento.ErrImagenMuyGrande):
		return ErrImagenMuyGrande
	case errors.Is(err, procesamiento.ErrVideoMuyLargo):
		return ErrVideoMuyLargo
	default:
		return err
	}
}

// borrarHuerfano borra de multimedia un archivo que no llegó a registrarse en la
// base. Usa un contexto propio para que se borre aunque el cliente haya
// cancelado la petición; si falla solo lo registra.
func (s *Service) borrarHuerfano(ctx context.Context, path string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), tiempoLimpieza)
	defer cancel()

	if err := s.multimedia.Borrar(ctx, path); err != nil {
		slog.WarnContext(ctx, "couldn't delete an orphan file", "path", path, "error", err)
	}
}
