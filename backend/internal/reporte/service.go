package reporte

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/exportacion"
	"github.com/ClubTECLA/cimalert/backend/internal/geo"
	"github.com/ClubTECLA/cimalert/backend/internal/realtime"
	"github.com/google/uuid"
)

// store es lo que el servicio necesita de Store; los tests lo cumplen con un
// falso en memoria.
type store interface {
	CreateReporte(ctx context.Context, arg CreateTxParams) (Detalle, error)
	GetReporteById(ctx context.Context, id uuid.UUID) (sqlc.GetReporteByIdRow, error)
	GetPuntoOrigenByReporteId(ctx context.Context, reporteID uuid.UUID) (sqlc.GetPuntoOrigenByReporteIdRow, error)
	ListComentariosByReporteId(ctx context.Context, reporteID uuid.UUID) ([]sqlc.ListComentariosByReporteIdRow, error)
	ListMultimediaByReporteId(ctx context.Context, reporteID uuid.UUID) ([]sqlc.Multimedia, error)
	ListLocationsByReporteId(ctx context.Context, reporteID uuid.UUID) ([]sqlc.Location, error)
	ListReportesResumen(ctx context.Context, arg sqlc.ListReportesResumenParams) ([]sqlc.ListReportesResumenRow, error)
	ListTagsByReporteId(ctx context.Context, reporteID uuid.UUID) ([]sqlc.ListTagsByReporteIdRow, error)
	ConfirmarReportePorUsuario(ctx context.Context, arg sqlc.ConfirmarReportePorUsuarioParams) (int64, error)
	ListReportesPorUbicacion(ctx context.Context, arg sqlc.ListReportesPorUbicacionParams) ([]sqlc.ListReportesPorUbicacionRow, error)
	ListReportesByUserId(ctx context.Context, arg sqlc.ListReportesByUserIdParams) ([]sqlc.ListReportesByUserIdRow, error)
	ListReportesEnArea(ctx context.Context, poligono string) ([]sqlc.ListReportesEnAreaRow, error)
	ListReportesExportar(ctx context.Context, arg sqlc.ListReportesExportarParams) ([]sqlc.ListReportesExportarRow, error)
	GetReporteExportarById(ctx context.Context, id uuid.UUID) (sqlc.GetReporteExportarByIdRow, error)
	CambiarEstadoReporte(ctx context.Context, arg CambiarEstadoTxParams) (sqlc.Reporte, error)
	CambiarHistorico(ctx context.Context, arg CambiarHistoricoTxParams) error
	ActualizarTags(ctx context.Context, arg ActualizarTagsTxParams) error
	EliminarReporte(ctx context.Context, rol string, id, actorID uuid.UUID) error

	// Dependencia asignada al reporte. El bool indica si hubo cambio real.
	AsignarDependenciaReporte(ctx context.Context, arg AsignarDependenciaTxParams) (Detalle, bool, error)
}

// Archivos es lo que este servicio necesita del servicio multimedia: borrar
// los archivos de un reporte eliminado. *almacen.Cliente lo cumple.
type Archivos interface {
	Borrar(ctx context.Context, path string) error
}

// tiempoLimpieza es lo que se espera a borrar cada archivo de un reporte
// eliminado.
const tiempoLimpieza = 10 * time.Second

type Service struct {
	store      store
	archivos   Archivos
	zona       geo.Poligono
	publicador realtime.Publicador
	ahora      func() time.Time
}

// NewService crea un servicio de reportes con la store, el cliente de
// archivos, la zona donde se permite crear reportes y un publicador de
// eventos SSE (puede ser nil para no publicar nada).
func NewService(store store, archivos Archivos, zona geo.Poligono, publicador realtime.Publicador) *Service {
	return &Service{store: store, archivos: archivos, zona: zona, publicador: publicador, ahora: time.Now}
}

// publicar envía un evento por SSE si hay un publicador configurado.
func (s *Service) publicar(evt realtime.Evento) {
	if s.publicador != nil {
		s.publicador.Publicar(evt)
	}
}

// Crear crea un reporte del incidente dado, con la ubicación inicial del
// usuario. La foto o el video se suben después con multimedia.Service.Subir.
//
// EsOficial solo lo puede pedir un rol que gestiona reportes
// (PuedeGestionar).
func (s *Service) Crear(ctx context.Context, nuevo Nuevo) (Detalle, error) {
	if nuevo.EsOficial && !PuedeGestionar(nuevo.Rol) {
		return Detalle{}, ErrOficialNoPermitido
	}
	if nuevo.DependenciaID != nil && !PuedeGestionar(nuevo.Rol) {
		return Detalle{}, ErrAsignarDependenciaNoPermitido
	}
	if !s.zona.Contiene(nuevo.Latitude, nuevo.Longitude) {
		return Detalle{}, ErrCoordenadaInvalida
	}

	// Una dirección vacía o solo con espacios se guarda como NULL, para que el
	// título derivado no quede como "<incidente> en ".
	var direccion *string
	if nuevo.Direccion != nil {
		if d := strings.TrimSpace(*nuevo.Direccion); d != "" {
			direccion = &d
		}
	}

	detalle, err := s.store.CreateReporte(ctx, CreateTxParams{
		Reporte: sqlc.CreateReporteParams{
			IncidenteID:   nuevo.IncidenteID,
			EsOficial:     nuevo.EsOficial,
			Direccion:     direccion,
			DependenciaID: nuevo.DependenciaID,
		},
		UserID:    nuevo.UserID,
		Latitude:  nuevo.Latitude,
		Longitude: nuevo.Longitude,
	})
	if db.IsForeignKeyViolation(err, "reporte_incidente_id_fkey") {
		return Detalle{}, ErrIncidenteNotFound
	}
	if db.IsForeignKeyViolation(err, "reporte_dependencia_id_fkey") {
		return Detalle{}, ErrDependenciaNotFound
	}
	if errors.Is(err, ErrDependenciaInactiva) || errors.Is(err, ErrDependenciaNotFound) {
		return Detalle{}, err
	}
	if err != nil {
		return Detalle{}, err
	}

	s.publicar(realtime.Evento{
		Tipo:      realtime.EventoReporteCreado,
		ReporteID: detalle.Reporte.ID.String(),
		UserID:    nuevo.UserID.String(),
		Fecha:     realtime.AhoraMicro(),
	})

	return detalle, nil
}

// Obtener devuelve el reporte con el id dado
func (s *Service) Obtener(ctx context.Context, id uuid.UUID) (Detalle, error) {
	r, err := s.store.GetReporteById(ctx, id)
	if db.IsNotFound(err) {
		return Detalle{}, ErrNotFound
	}
	if err != nil {
		return Detalle{}, err
	}

	punto, err := s.store.GetPuntoOrigenByReporteId(ctx, id)
	if err != nil {
		return Detalle{}, err
	}

	rows, err := s.store.ListComentariosByReporteId(ctx, id)
	if err != nil {
		return Detalle{}, err
	}
	comentarios := make([]Comentario, 0, len(rows))
	for _, c := range rows {
		comentarios = append(comentarios, Comentario{
			ID:         c.ID,
			ReporteID:  c.ReporteID,
			UserID:     c.UserID,
			Comentario: c.Comentario,
			CreatedAt:  c.CreatedAt,
			Username:   c.Username,
			RolName:    c.RolName,
		})
	}

	multimedia, err := s.store.ListMultimediaByReporteId(ctx, id)
	if err != nil {
		return Detalle{}, err
	}

	tagRows, err := s.store.ListTagsByReporteId(ctx, id)
	if err != nil {
		return Detalle{}, err
	}
	tags := make([]TagConteo, 0, len(tagRows))
	for _, t := range tagRows {
		tags = append(tags, TagConteo{ID: t.ID, Nombre: t.Nombre, Count: t.Count})
	}

	locations, err := s.store.ListLocationsByReporteId(ctx, id)
	if err != nil {
		return Detalle{}, err
	}

	return Detalle{
		Reporte:     r.Reporte,
		Titulo:      Titulo(r.IncidenteEtiqueta, r.Reporte.Direccion),
		Latitude:    punto.Latitude,
		Longitude:   punto.Longitude,
		Comentarios: comentarios,
		Multimedia:  multimedia,
		Tags:        tags,
		Locations:   locations}, nil
}

// toResumen convierte una fila de resumen en el modelo que devuelve el
// servicio. Las consultas de resumen devuelven las mismas columnas, así que
// sqlc genera structs idénticos y cualquiera se convierte a este.
func toResumen(r sqlc.ListReportesResumenRow) Resumen {
	return Resumen{
		ID:            r.ID,
		IncidenteID:   r.IncidenteID,
		Titulo:        Titulo(r.IncidenteEtiqueta, r.Direccion),
		Direccion:     r.Direccion,
		CreatedAt:     r.CreatedAt,
		EstadoActual:  r.EstadoActual,
		Avistamientos: r.Avistamientos,
		EsOficial:     r.EsOficial,
		DependenciaID: r.DependenciaID,
		Latitude:      r.Latitude,
		Longitude:     r.Longitude,
	}
}

func (s *Service) Listar(ctx context.Context, minLat, maxLat, minLng, maxLng *float64) ([]Resumen, error) {
	n := 0
	for _, v := range []*float64{minLat, maxLat, minLng, maxLng} {
		if v != nil {
			n++
		}
	}

	if n != 0 && n != 4 {
		return nil, ErrAreaIncompleta
	}
	if n == 4 && (*minLat > *maxLat || *minLng > *maxLng) {
		return nil, ErrAreaInvalida
	}

	rows, err := s.store.ListReportesResumen(ctx, sqlc.ListReportesResumenParams{
		MinLat: minLat,
		MaxLat: maxLat,
		MinLng: minLng,
		MaxLng: maxLng,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Resumen, 0, len(rows))
	for _, r := range rows {
		out = append(out, toResumen(r))
	}
	return out, nil
}

func (s *Service) ListarCercanos(ctx context.Context, lng, lat, radio float64, incidenteIds []int, estados []sqlc.Estado, desde *time.Time, limite int) ([]Cercano, error) {
	// La consulta recibe los estados como text[] (ver reporte.sql). Se deja
	// nil si no hay estados, porque nil es "sin filtro".
	var estadosTexto []string
	for _, e := range estados {
		estadosTexto = append(estadosTexto, string(e))
	}
	rows, err := s.store.ListReportesPorUbicacion(ctx, sqlc.ListReportesPorUbicacionParams{
		Lng:          lng,
		Lat:          lat,
		Radio:        radio,
		IncidenteIds: incidenteIds,
		Estados:      estadosTexto,
		Desde:        desde,
		Limite:       limite,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Cercano, 0, len(rows))
	for _, r := range rows {
		out = append(out, Cercano{
			Resumen: toResumen(sqlc.ListReportesResumenRow{
				ID:                r.ID,
				IncidenteID:       r.IncidenteID,
				EstadoActual:      r.EstadoActual,
				Avistamientos:     r.Avistamientos,
				EsOficial:         r.EsOficial,
				DependenciaID:     r.DependenciaID,
				Latitude:          r.Latitude,
				Longitude:         r.Longitude,
				Direccion:         r.Direccion,
				IncidenteEtiqueta: r.IncidenteEtiqueta,
				CreatedAt:         r.CreatedAt,
			}),
			DistanciaM: r.DistanciaM,
		})
	}
	return out, nil
}

// ListarPorUsuario devuelve los reportes que creó el usuario, del más reciente
// al más antiguo, incluidos los históricos.
func (s *Service) ListarPorUsuario(ctx context.Context, userID uuid.UUID, limite int) ([]Resumen, error) {
	rows, err := s.store.ListReportesByUserId(ctx, sqlc.ListReportesByUserIdParams{
		UserID: userID,
		Limite: limite,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Resumen, 0, len(rows))
	for _, r := range rows {
		out = append(out, toResumen(sqlc.ListReportesResumenRow(r)))
	}
	return out, nil
}

// confirmar une a userID al reporte y suma un avistamiento si es la primera vez
// que lo hace; cada persona cuenta una sola vez. Devuelve si sumó.
func (s *Service) confirmar(ctx context.Context, userID, id uuid.UUID) (bool, error) {
	sumados, err := s.store.ConfirmarReportePorUsuario(ctx, sqlc.ConfirmarReportePorUsuarioParams{
		UserID:    userID,
		ReporteID: id,
	})
	if db.IsForeignKeyViolation(err, "users_reports_reporte_id_fkey") {
		return false, ErrNotFound
	}
	if err != nil {
		return false, err
	}
	if sumados == 0 {
		return false, nil
	}

	s.publicar(realtime.Evento{
		Tipo:      realtime.EventoReporteActualizado,
		ReporteID: id.String(),
		Fecha:     realtime.AhoraMicro(),
	})
	return true, nil
}

// AgregarAvistamiento confirma el reporte a nombre de userID y lo devuelve ya
// actualizado. Si userID lo creó o ya lo había confirmado, lo devuelve igual.
func (s *Service) AgregarAvistamiento(ctx context.Context, userID, id uuid.UUID) (Detalle, error) {
	if _, err := s.confirmar(ctx, userID, id); err != nil {
		return Detalle{}, err
	}
	return s.Obtener(ctx, id)
}

// ConfirmarReporteDuplicado confirma el reporte a nombre de userID. Devuelve
// ErrReporteYaConfirmado si lo creó o ya lo había confirmado.
func (s *Service) ConfirmarReporteDuplicado(ctx context.Context, userID, id uuid.UUID) error {
	sumado, err := s.confirmar(ctx, userID, id)
	if err != nil {
		return err
	}
	if !sumado {
		return ErrReporteYaConfirmado
	}
	return nil
}

// CambiarEstado cambia el estado del reporte y lo registra en el historial a
// nombre de userID. Solo lo puede hacer un rol que gestiona reportes
// (PuedeGestionar), y solo hacia un estado al que el reporte puede
// pasar desde el actual (ValidarTransicion, que la store aplica con
// la fila bloqueada).
func (s *Service) CambiarEstado(ctx context.Context, rol string, userID, id uuid.UUID, estado sqlc.Estado) (Detalle, error) {
	if !PuedeGestionar(rol) {
		return Detalle{}, ErrEstadoNoPermitido
	}
	if !EstadoValido(estado) {
		return Detalle{}, ErrEstadoInvalido
	}

	_, err := s.store.CambiarEstadoReporte(ctx, CambiarEstadoTxParams{
		ID:      id,
		Estado:  estado,
		Rol:     rol,
		ActorID: userID,
	})

	if db.IsNotFound(err) {
		return Detalle{}, ErrNotFound
	}
	if err != nil {
		return Detalle{}, err
	}

	s.publicar(realtime.Evento{
		Tipo:      realtime.EventoReporteEstado,
		ReporteID: id.String(),
		UserID:    userID.String(),
		Fecha:     realtime.AhoraMicro(),
	})

	return s.Obtener(ctx, id)
}

// CambiarHistorico marca (true) o desmarca (false) el reporte como
// histórico. Solo los roles distintos de ciudadano pueden hacerlo. Un
// reporte histórico sale de Incidentes y cuenta para el riesgo.
func (s *Service) CambiarHistorico(ctx context.Context, rol string, userID, id uuid.UUID, esHistorico bool) (Detalle, error) {
	if !PuedeGestionar(rol) {
		return Detalle{}, ErrHistoricoNoPermitido
	}

	err := s.store.CambiarHistorico(ctx, CambiarHistoricoTxParams{
		ID:          id,
		EsHistorico: esHistorico,
		Rol:         rol,
		ActorID:     userID,
	})
	if db.IsNotFound(err) {
		return Detalle{}, ErrNotFound
	}
	if err != nil {
		return Detalle{}, err
	}

	s.publicar(realtime.Evento{
		Tipo:      realtime.EventoReporteActualizado,
		ReporteID: id.String(),
		UserID:    userID.String(),
		Fecha:     realtime.AhoraMicro(),
	})

	return s.Obtener(ctx, id)
}

// AsignarDependencia asigna (o desasigna, con dependenciaID nil) la
// dependencia de un reporte. Solo los roles distintos de ciudadano pueden
// hacerlo. La dependencia debe existir y estar activa.
func (s *Service) AsignarDependencia(ctx context.Context, rol string, userID, id uuid.UUID, dependenciaID, dependenciaIDEsperada *uuid.UUID, updatedAtEsperado *time.Time) (Detalle, error) {
	if !PuedeGestionar(rol) {
		return Detalle{}, ErrAsignarDependenciaNoPermitido
	}

	detalle, cambio, err := s.store.AsignarDependenciaReporte(ctx, AsignarDependenciaTxParams{
		ReporteID:             id,
		DependenciaID:         dependenciaID,
		DependenciaIDEsperada: dependenciaIDEsperada,
		UpdatedAtEsperado:     updatedAtEsperado,
		Rol:                   rol,
		ActorID:               userID,
	})
	if db.IsNotFound(err) {
		return Detalle{}, ErrNotFound
	}
	if err != nil {
		return Detalle{}, err
	}

	if cambio {
		s.publicar(realtime.Evento{
			Tipo:      realtime.EventoReporteActualizado,
			ReporteID: id.String(),
			UserID:    userID.String(),
			Fecha:     realtime.AhoraMicro(),
		})
	}

	return detalle, nil
}

// ActualizarTags reemplaza los tags que userID confirmó en el reporte por
// tagIDs y devuelve el reporte con los conteos ya recalculados. Los repetidos
// cuentan una vez; una lista vacía quita todos los del usuario. El router no
// valida el body contra el contrato, así que el límite de
// MaxTagsPorPeticion se aplica aquí.
func (s *Service) ActualizarTags(ctx context.Context, rol string, userID, id uuid.UUID, tagIDs []int) (Detalle, error) {
	return s.guardarTags(ctx, rol, userID, id, tagIDs, false)
}

// SumarTags agrega tagIDs a los que userID ya confirmó en el reporte, sin
// quitar ninguno. Lo usa quien confirma que su reporte es el mismo incidente:
// no sabe qué tags había confirmado antes, y reemplazarlos los borraría.
// Valida igual que ActualizarTags; repetir la petición no suma dos veces.
func (s *Service) SumarTags(ctx context.Context, rol string, userID, id uuid.UUID, tagIDs []int) (Detalle, error) {
	return s.guardarTags(ctx, rol, userID, id, tagIDs, true)
}

func (s *Service) guardarTags(ctx context.Context, rol string, userID, id uuid.UUID, tagIDs []int, sumar bool) (Detalle, error) {
	unicos := make([]int, 0, len(tagIDs))
	for _, t := range tagIDs {
		// tags.id es integer (int4): un id fuera de rango no puede existir, y
		// pgx no lo sabría codificar (sería un 500 en vez de un 400).
		if t < math.MinInt32 || t > math.MaxInt32 {
			return Detalle{}, ErrTagInvalido
		}
		if !slices.Contains(unicos, t) {
			unicos = append(unicos, t)
			if len(unicos) > MaxTagsPorPeticion {
				return Detalle{}, ErrDemasiadosTags
			}
		}
	}

	err := s.store.ActualizarTags(ctx, ActualizarTagsTxParams{
		ReporteID: id, UserID: userID, Rol: rol, TagIDs: unicos, Sumar: sumar,
	})
	if db.IsNotFound(err) {
		return Detalle{}, ErrNotFound
	}
	if err != nil {
		return Detalle{}, err
	}

	s.publicar(realtime.Evento{
		Tipo:      realtime.EventoReporteActualizado,
		ReporteID: id.String(),
		UserID:    userID.String(),
		Fecha:     realtime.AhoraMicro(),
	})

	return s.Obtener(ctx, id)
}

// Eliminar borra el reporte y todo lo que depende de él a nombre de userID.
// Solo lo puede hacer un rol que gestiona reportes (PuedeGestionar), sea o no
// quien lo creó; cualquier otro recibe ErrEliminarNoPermitido. Los archivos
// del servicio multimedia se borran después del commit: si alguno falla solo
// se registra, porque el reporte ya no existe y reintentar daría 404.
func (s *Service) Eliminar(ctx context.Context, rol string, userID, id uuid.UUID) error {
	if !PuedeGestionar(rol) {
		return ErrEliminarNoPermitido
	}

	// Las rutas se leen antes de borrar: después la cascada ya se las llevó.
	// Si el reporte no existe la lista sale vacía y el DELETE da ErrNotFound.
	multimedia, err := s.store.ListMultimediaByReporteId(ctx, id)
	if err != nil {
		return err
	}

	err = s.store.EliminarReporte(ctx, rol, id, userID)
	if db.IsNotFound(err) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	for _, m := range multimedia {
		s.borrarArchivo(ctx, m.Path)
	}

	s.publicar(realtime.Evento{
		Tipo:      realtime.EventoReporteEliminado,
		ReporteID: id.String(),
		UserID:    userID.String(),
		Fecha:     realtime.AhoraMicro(),
	})

	return nil
}

// borrarArchivo borra de multimedia un archivo de un reporte ya eliminado.
// Usa un contexto propio para que se borre aunque el cliente haya cancelado
// la petición; si falla solo lo registra.
func (s *Service) borrarArchivo(ctx context.Context, path string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), tiempoLimpieza)
	defer cancel()

	if err := s.archivos.Borrar(ctx, path); err != nil {
		slog.WarnContext(ctx, "couldn't delete a deleted report's file", "path", path, "error", err)
	}
}

// Exportar arma el archivo con los reportes que cumplen el filtro, del más
// reciente al más antiguo. Solo lo puede hacer un rol que gestiona reportes
// (PuedeGestionar). Si hay más de LimiteExportar devuelve
// ErrDemasiadosReportes, nunca un archivo incompleto.
func (s *Service) Exportar(ctx context.Context, rol string, filtro FiltroExportar, formato exportacion.Formato) (exportacion.Archivo, error) {
	if !PuedeGestionar(rol) {
		return exportacion.Archivo{}, ErrExportarNoPermitido
	}
	if filtro.Desde != nil && filtro.Hasta != nil && filtro.Desde.After(*filtro.Hasta) {
		return exportacion.Archivo{}, ErrPeriodoInvalido
	}
	for _, id := range slices.Concat(filtro.IncidenteIDs, filtro.ExcluirIncidenteIDs) {
		// incidentes.id es integer (int4): un id fuera de rango no puede
		// existir, y pgx no lo sabría codificar (sería un 500 en vez de un 400).
		if id < math.MinInt32 || id > math.MaxInt32 {
			return exportacion.Archivo{}, ErrIncidenteInvalido
		}
	}

	// En la consulta nil es "sin filtro"; un arreglo vacío no dejaría pasar nada.
	var incidenteIDs, excluirIDs []int
	if len(filtro.IncidenteIDs) > 0 {
		incidenteIDs = filtro.IncidenteIDs
	}
	if len(filtro.ExcluirIncidenteIDs) > 0 {
		excluirIDs = filtro.ExcluirIncidenteIDs
	}
	var estados []string
	for _, e := range filtro.Estados {
		estados = append(estados, string(e))
	}

	filas, err := s.store.ListReportesExportar(ctx, sqlc.ListReportesExportarParams{
		IncluirHistoricos:   filtro.IncluirHistoricos,
		SoloOficiales:       filtro.SoloOficiales,
		IncidenteIds:        incidenteIDs,
		ExcluirIncidenteIds: excluirIDs,
		Estados:             estados,
		Desde:               filtro.Desde,
		Hasta:               filtro.Hasta,
		// Uno de más, para saber si el límite se pasó.
		Limite: LimiteExportar + 1,
	})
	if err != nil {
		return exportacion.Archivo{}, err
	}
	if len(filas) > LimiteExportar {
		return exportacion.Archivo{}, ErrDemasiadosReportes
	}

	escribir, contentType := escribirCSV, exportacion.ContentTypeCSV
	if formato == exportacion.FormatoXLSX {
		escribir, contentType = escribirXLSX, exportacion.ContentTypeXLSX
	} else {
		formato = exportacion.FormatoCSV
	}
	contenido, err := escribir(filas)
	if err != nil {
		return exportacion.Archivo{}, err
	}
	fecha := s.ahora().In(exportacion.ZonaTijuana).Format("2006-01-02")
	return exportacion.Archivo{
		Nombre:      fmt.Sprintf("reportes-%s.%s", fecha, formato),
		ContentType: contentType,
		Contenido:   contenido,
	}, nil
}

// ExportarReporte arma el archivo de exportación de un solo reporte. Solo lo
// puede hacer un rol que gestiona reportes (PuedeGestionar). Solo lectura: no
// registra nada en el historial.
func (s *Service) ExportarReporte(ctx context.Context, id uuid.UUID, rol string, formato exportacion.Formato) (exportacion.Archivo, error) {
	if !PuedeGestionar(rol) {
		return exportacion.Archivo{}, ErrExportarNoPermitido
	}
	r, err := s.store.GetReporteExportarById(ctx, id)
	if db.IsNotFound(err) {
		return exportacion.Archivo{}, ErrNotFound
	}
	if err != nil {
		return exportacion.Archivo{}, err
	}

	// Misma forma de filas que la exportación masiva, para reusar escribirCSV
	// y escribirXLSX.
	filas := []sqlc.ListReportesExportarRow{
		{
			ID:            r.ID,
			CreatedAt:     r.CreatedAt,
			Categoria:     r.Categoria,
			EstadoActual:  r.EstadoActual,
			Direccion:     r.Direccion,
			Latitude:      r.Latitude,
			Longitude:     r.Longitude,
			Avistamientos: r.Avistamientos,
			EsOficial:     r.EsOficial,
			EsHistorico:   r.EsHistorico,
		},
	}

	escribir, contentType := escribirCSV, exportacion.ContentTypeCSV
	if formato == exportacion.FormatoXLSX {
		escribir, contentType = escribirXLSX, exportacion.ContentTypeXLSX
	}
	contenido, err := escribir(filas)
	if err != nil {
		return exportacion.Archivo{}, err
	}
	fecha := s.ahora().In(exportacion.ZonaTijuana).Format("2006-01-02")
	return exportacion.Archivo{
		Nombre:      fmt.Sprintf("reporte-%s-%s.%s", id, fecha, formato),
		ContentType: contentType,
		Contenido:   contenido,
	}, nil
}

// ListarEnArea devuelve los reportes cuyo punto cae dentro del polígono
// (GeoJSON en texto).
func (s *Service) ListarEnArea(ctx context.Context, p geo.Poligono) ([]Resumen, error) {
	rows, err := s.store.ListReportesEnArea(ctx, p.GeoJSON())
	if err != nil {
		return nil, err
	}
	out := make([]Resumen, 0, len(rows))
	for _, r := range rows {
		out = append(out, toResumen(sqlc.ListReportesResumenRow(r)))
	}
	return out, nil
}
