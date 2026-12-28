package incidente

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/realtime"
	"github.com/google/uuid"
)

// store es lo que el servicio necesita de Store; los tests lo cumplen con un
// falso en memoria.
type store interface {
	CreateIncidenteConTags(ctx context.Context, arg CreateTxParams) (Detalle, error)
	CreateTags(ctx context.Context, arg CreateTagsTxParams) ([]sqlc.Tag, error)
	GetIncidenteById(ctx context.Context, id int) (sqlc.Incidente, error)
	ListIncidentes(ctx context.Context, incluirInactivos bool) ([]sqlc.Incidente, error)
	UpdateIncidente(ctx context.Context, arg UpdateTxParams) (Detalle, []uuid.UUID, error)
	ListIconos(ctx context.Context) ([]sqlc.ListIconosRow, error)
	CrearIcono(ctx context.Context, arg CrearIconoTxParams) error
	GetImagenIcono(ctx context.Context, clave string) ([]byte, error)
	ListTagsByIncidenteId(ctx context.Context, incidenteID int) ([]sqlc.Tag, error)
	ListTagsByIncidenteIds(ctx context.Context, incidenteIds []int) ([]sqlc.Tag, error)
}

type Service struct {
	store      store
	publicador realtime.Publicador
}

// NewService crea el servicio de incidentes. publicador avisa por SSE a los
// clientes cuando editar el catálogo cambia los tags de reportes; puede ser
// nil para no publicar nada.
func NewService(store store, publicador realtime.Publicador) *Service {
	return &Service{store: store, publicador: publicador}
}

// Valores por defecto de las columnas. Deben coincidir con los DEFAULT de la
// base (001_init_schema y 006_incidentes_color): las consultas mandan todas
// las columnas, así que los DEFAULT de la base nunca aplican.
const (
	colorPorDefecto = "#757575"
	iconoPorDefecto = "generico"
	pesoPorDefecto  = 1
)

// Límites de las columnas (incidentes.nombre VARCHAR(100), tags.nombre
// VARCHAR(50)) y de tags por incidente.
//
// maxTags solo frena que un catálogo crezca: antes POST /tags limitaba 50 por
// petición, no en total, así que puede haber catálogos más grandes. Esos se
// pueden seguir editando con el PUT sin perder tags, siempre que no crezcan
// (ver planearTags); POST /tags ya no les agrega más. maxTagsPorPut es solo
// un tope de seguridad para el tamaño de la petición (maxItems en el
// contrato).
const (
	maxNombreIncidente = 100
	maxNombreTag       = 50
	maxTags            = 50
	maxTagsPorPut      = 1000
)

// maxPeso acota el peso de un tag (también lo exige el CHECK tags_peso_rango).
// El puntaje de un reporte es la suma de peso * count de los tags de su
// incidente, y count es INTEGER: con maxPeso, total_score (BIGINT) aguanta
// catálogos de hasta unos 4 millones de tags (9.2e18 / (1000 * 2^31)), muy
// por encima de lo que permiten maxTags y maxTagsPorPut, así que ni las
// confirmaciones ni el recálculo al cambiar un peso pueden desbordarlo.
const maxPeso = 1000

var colorHex = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// Crear da de alta un tipo de incidente junto con los tags de su catálogo.
// Los opcionales que lleguen en nil toman su valor por defecto.
//
// Valida aquí lo que el contrato declara (el servidor generado no lo hace),
// para responder 400 en vez de que la base rechace el INSERT con un 500.
// Los tags repetidos también se rechazan aquí: así un UNIQUE roto en la base
// solo puede ser el nombre del incidente.
func (s *Service) Crear(ctx context.Context, nuevo Nuevo, userID uuid.UUID) (Detalle, error) {
	nombre := strings.TrimSpace(nuevo.Nombre)
	if nombre == "" || utf8.RuneCountInString(nombre) > maxNombreIncidente {
		return Detalle{}, fmt.Errorf("%w: nombre debe tener entre 1 y %d caracteres", ErrInvalido, maxNombreIncidente)
	}
	if t := nuevo.TiempoLimite; t != nil && (*t < 0 || *t > math.MaxInt16) {
		return Detalle{}, fmt.Errorf("%w: tiempo_limite debe estar entre 0 y %d", ErrInvalido, math.MaxInt16)
	}
	if nuevo.Radio != nil && *nuevo.Radio < 0 {
		return Detalle{}, fmt.Errorf("%w: radio no puede ser negativo", ErrInvalido)
	}
	// Sin etiqueta se muestra el nombre, para que el título del reporte nunca quede vacío.
	etiqueta := nombre
	if nuevo.Etiqueta != nil {
		etiqueta = strings.TrimSpace(*nuevo.Etiqueta)
		if etiqueta == "" || utf8.RuneCountInString(etiqueta) > maxNombreIncidente {
			return Detalle{}, fmt.Errorf("%w: etiqueta debe tener entre 1 y %d caracteres", ErrInvalido, maxNombreIncidente)
		}
	}

	params := sqlc.CreateIncidenteParams{
		Nombre:       nombre,
		Etiqueta:     etiqueta,
		TiempoLimite: nuevo.TiempoLimite,
		Radio:        nuevo.Radio,
		Color:        colorPorDefecto,
		EstaActivo:   true,
		Icono:        iconoPorDefecto,
	}
	if nuevo.Icono != nil {
		params.Icono = *nuevo.Icono
	}
	if nuevo.Color != nil {
		if !colorHex.MatchString(*nuevo.Color) {
			return Detalle{}, fmt.Errorf("%w: color debe tener formato #RRGGBB", ErrInvalido)
		}
		params.Color = *nuevo.Color
	}
	if nuevo.EstaActivo != nil {
		params.EstaActivo = *nuevo.EstaActivo
	}

	tags, err := validarTags(nuevo.Tags)
	if err != nil {
		return Detalle{}, err
	}

	detalle, err := s.store.CreateIncidenteConTags(ctx, CreateTxParams{
		Incidente: params,
		Tags:      tags,
		ActorID:   userID,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return Detalle{}, ErrNameTaken
		}
		if db.IsForeignKeyViolation(err, fkIcono) {
			return Detalle{}, errIconoInexistente
		}
		return Detalle{}, err
	}
	return detalle, nil
}

// validarTags normaliza los tags y los convierte en parámetros del INSERT.
// Rechaza nombres vacíos o demasiado largos, pesos menores a 1 y nombres
// repetidos sin importar mayúsculas ("Luz" y "luz").
func validarTags(nuevos []NuevoTag) ([]sqlc.CreateTagParams, error) {
	if len(nuevos) > maxTags {
		return nil, fmt.Errorf("%w: no se pueden crear más de %d tags a la vez", ErrInvalido, maxTags)
	}

	tags := make([]sqlc.CreateTagParams, 0, len(nuevos))
	vistos := make(map[string]bool, len(nuevos))
	for _, t := range nuevos {
		nombre := strings.TrimSpace(t.Nombre)
		if nombre == "" || utf8.RuneCountInString(nombre) > maxNombreTag {
			return nil, fmt.Errorf("%w: cada tag debe tener entre 1 y %d caracteres", ErrInvalido, maxNombreTag)
		}

		clave := strings.ToLower(nombre)
		if vistos[clave] {
			return nil, fmt.Errorf("%w: tag %q repetido", ErrInvalido, nombre)
		}
		vistos[clave] = true

		peso := pesoPorDefecto
		if t.Peso != nil {
			if *t.Peso < 1 || *t.Peso > maxPeso {
				return nil, fmt.Errorf("%w: el peso de %q debe estar entre 1 y %d", ErrInvalido, nombre, maxPeso)
			}
			peso = *t.Peso
		}

		tags = append(tags, sqlc.CreateTagParams{Nombre: nombre, Peso: peso})
	}
	return tags, nil
}

// Listar devuelve los incidentes con sus tags, ordenados por nombre. Los
// inactivos solo se incluyen si incluirInactivos es true.
//
// Los tags de todos los incidentes se piden en una sola consulta y se
// reparten aquí, en vez de hacer una consulta por incidente.
func (s *Service) Listar(ctx context.Context, incluirInactivos bool) ([]Detalle, error) {
	incidentes, err := s.store.ListIncidentes(ctx, incluirInactivos)
	if err != nil {
		return nil, err
	}
	if len(incidentes) == 0 {
		return []Detalle{}, nil
	}

	ids := make([]int, 0, len(incidentes))
	for _, i := range incidentes {
		ids = append(ids, i.ID)
	}
	tags, err := s.store.ListTagsByIncidenteIds(ctx, ids)
	if err != nil {
		return nil, err
	}

	porIncidente := make(map[int][]sqlc.Tag, len(incidentes))
	for _, t := range tags {
		porIncidente[t.IncidenteID] = append(porIncidente[t.IncidenteID], t)
	}

	detalles := make([]Detalle, 0, len(incidentes))
	for _, i := range incidentes {
		detalles = append(detalles, Detalle{Incidente: i, Tags: porIncidente[i.ID]})
	}
	return detalles, nil
}

// Obtener devuelve el incidente con sus tags, esté activo o no.
func (s *Service) Obtener(ctx context.Context, id int) (Detalle, error) {
	incidente, err := s.store.GetIncidenteById(ctx, id)
	if err != nil {
		if db.IsNotFound(err) {
			return Detalle{}, ErrNotFound
		}
		return Detalle{}, err
	}

	tags, err := s.store.ListTagsByIncidenteId(ctx, id)
	if err != nil {
		return Detalle{}, err
	}
	return Detalle{Incidente: incidente, Tags: tags}, nil
}

// AgregarTags agrega tags al catálogo de un incidente existente, todos o
// ninguno.
//
// El UNIQUE (incidente_id, nombre) de la base distingue mayúsculas, así que
// aquí se compara contra los tags que ya tiene el incidente sin
// distinguirlas, igual que validarTags dentro de la misma petición.
func (s *Service) AgregarTags(ctx context.Context, incidenteID int, userID uuid.UUID, nuevos []NuevoTag) ([]sqlc.Tag, error) {
	if len(nuevos) == 0 {
		return nil, fmt.Errorf("%w: hay que mandar al menos un tag", ErrInvalido)
	}
	tags, err := validarTags(nuevos)
	if err != nil {
		return nil, err
	}

	if _, err := s.store.GetIncidenteById(ctx, incidenteID); err != nil {
		if db.IsNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	existentes, err := s.store.ListTagsByIncidenteId(ctx, incidenteID)
	if err != nil {
		return nil, err
	}
	if len(existentes)+len(tags) > maxTags {
		return nil, fmt.Errorf("%w: un incidente no puede tener más de %d tags", ErrInvalido, maxTags)
	}
	usados := make(map[string]bool, len(existentes))
	for _, t := range existentes {
		usados[strings.ToLower(t.Nombre)] = true
	}
	for i := range tags {
		if usados[strings.ToLower(tags[i].Nombre)] {
			return nil, fmt.Errorf("%w: %q", ErrTagNameTaken, tags[i].Nombre)
		}
	}

	creados, err := s.store.CreateTags(ctx, CreateTagsTxParams{
		IncidenteID: incidenteID,
		Tags:        tags,
		ActorID:     userID,
	})
	if err != nil {
		// Las comprobaciones de arriba pueden quedar viejas si otra petición
		// cambia el catálogo entre medio: el store las repite dentro de la
		// transacción, con el incidente bloqueado.
		if db.IsNotFound(err) {
			return nil, ErrNotFound
		}
		if db.IsUniqueViolation(err) {
			return nil, ErrTagNameTaken
		}
		if db.IsForeignKeyViolation(err, "tags_incidente_id_fkey") {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return creados, nil
}

// Actualizar reemplaza los datos de un incidente existente y deja constancia
// en el historial, todo en una transacción. Devuelve el incidente con sus tags.
// Valida igual que Crear para responder 400 antes de tocar la base.
//
// Si actual.Tags no es nil, también deja el catálogo de tags como viene (ver
// planearTags): crea, edita y elimina en la misma transacción. Eliminar un tag
// lo quita de los reportes que lo tenían, y cambiar su peso recalcula el
// puntaje de esos reportes.
func (s *Service) Actualizar(ctx context.Context, id int, actual Actualizar, userID uuid.UUID) (Detalle, error) {
	nombre := strings.TrimSpace(actual.Nombre)
	if nombre == "" || utf8.RuneCountInString(nombre) > maxNombreIncidente {
		return Detalle{}, fmt.Errorf("%w: nombre debe tener entre 1 y %d caracteres", ErrInvalido, maxNombreIncidente)
	}

	etiqueta := strings.TrimSpace(actual.Etiqueta)
	if etiqueta == "" || utf8.RuneCountInString(etiqueta) > maxNombreIncidente {
		return Detalle{}, fmt.Errorf("%w: etiqueta debe tener entre 1 y %d caracteres", ErrInvalido, maxNombreIncidente)
	}

	if t := actual.TiempoLimite; t != nil && (*t < 0 || *t > math.MaxInt16) {
		return Detalle{}, fmt.Errorf("%w: tiempo_limite debe estar entre 0 y %d", ErrInvalido, math.MaxInt16)
	}
	if actual.Radio != nil && *actual.Radio < 0 {
		return Detalle{}, fmt.Errorf("%w: radio no puede ser negativo", ErrInvalido)
	}
	if !colorHex.MatchString(actual.Color) {
		return Detalle{}, fmt.Errorf("%w: color debe tener formato #RRGGBB", ErrInvalido)
	}

	var tags *[]TagEditado
	if actual.Tags != nil {
		if actual.VersionTags == nil {
			return Detalle{}, fmt.Errorf("%w: version_tags es obligatoria al mandar tags", ErrInvalido)
		}
		validados, err := validarTagsEditados(*actual.Tags)
		if err != nil {
			return Detalle{}, err
		}
		tags = &validados
	}

	icono := ""
	if actual.Icono != nil {
		if *actual.Icono == "" {
			return Detalle{}, errIconoInexistente
		}
		icono = *actual.Icono
	}

	detalle, reportes, err := s.store.UpdateIncidente(ctx, UpdateTxParams{
		Nombre: nombre,
		Incidente: sqlc.UpdateIncidenteParams{
			ID:           id,
			Icono:        icono,
			Etiqueta:     etiqueta,
			TiempoLimite: actual.TiempoLimite,
			Radio:        actual.Radio,
			EstaActivo:   actual.EstaActivo,
			Color:        actual.Color,
		},
		Tags:        tags,
		VersionTags: actual.VersionTags,
		ActorID:     userID,
	})
	if err != nil {
		if db.IsNotFound(err) {
			return Detalle{}, ErrNotFound
		}
		// Los nombres pedidos ya se validaron sin repetir, así que un UNIQUE
		// roto en tags solo puede venir de una carrera con otra petición.
		if db.IsUniqueViolationOn(err, "tags_incidente_id_nombre_key") {
			return Detalle{}, ErrTagNameTaken
		}
		if db.IsForeignKeyViolation(err, fkIcono) {
			return Detalle{}, errIconoInexistente
		}
		return Detalle{}, err
	}

	// Ya confirmado: los reportes que perdieron un tag o cuyo tag cambió de
	// nombre se ven distintos, igual que tras ActualizarTags del reporte.
	// Sin user_id: el stream lo recibe cualquier usuario con sesión y no debe
	// saber qué administrador cambió el catálogo (queda en el historial).
	if s.publicador != nil {
		for _, r := range reportes {
			s.publicador.Publicar(realtime.Evento{
				Tipo:      realtime.EventoReporteActualizado,
				ReporteID: r.String(),
				Fecha:     realtime.AhoraMicro(),
			})
		}
	}
	return detalle, nil
}

// validarTagsEditados normaliza los tags pedidos al actualizar un incidente.
// Rechaza lo mismo que validarTags (nombres vacíos, largos o repetidos sin
// importar mayúsculas, pesos menores a 1) y además ids repetidos o no
// positivos. Que cada id sea de este incidente lo comprueba planearTags,
// dentro de la transacción.
func validarTagsEditados(pedidos []TagEditado) ([]TagEditado, error) {
	if len(pedidos) > maxTagsPorPut {
		return nil, fmt.Errorf("%w: no se pueden mandar más de %d tags", ErrInvalido, maxTagsPorPut)
	}

	out := make([]TagEditado, 0, len(pedidos))
	nombres := make(map[string]bool, len(pedidos))
	ids := make(map[int]bool, len(pedidos))
	for _, t := range pedidos {
		nombre := strings.TrimSpace(t.Nombre)
		if nombre == "" || utf8.RuneCountInString(nombre) > maxNombreTag {
			return nil, fmt.Errorf("%w: cada tag debe tener entre 1 y %d caracteres", ErrInvalido, maxNombreTag)
		}

		clave := strings.ToLower(nombre)
		if nombres[clave] {
			return nil, fmt.Errorf("%w: tag %q repetido", ErrInvalido, nombre)
		}
		nombres[clave] = true

		if t.Peso < 1 || t.Peso > maxPeso {
			return nil, fmt.Errorf("%w: el peso de %q debe estar entre 1 y %d", ErrInvalido, nombre, maxPeso)
		}

		if t.ID != nil {
			if *t.ID < 1 {
				return nil, fmt.Errorf("%w: id de tag %d inválido", ErrInvalido, *t.ID)
			}
			if ids[*t.ID] {
				return nil, fmt.Errorf("%w: el tag %d viene repetido", ErrInvalido, *t.ID)
			}
			ids[*t.ID] = true
		}

		out = append(out, TagEditado{ID: t.ID, Nombre: nombre, Peso: t.Peso})
	}
	return out, nil
}

// planearTags compara los tags que ya tiene el incidente con los pedidos
// (ya validados) y decide qué hacer: los que traen ID y cambian de nombre o
// de peso se modifican, los que no traen ID se crean, y los existentes que no
// vienen se eliminan. Un ID que no es de este incidente es ErrInvalido.
//
// Un pedido sin ID cuyo nombre (sin importar mayúsculas) es el de un tag
// existente que no viene por ID se toma como ese mismo tag, no como uno
// nuevo. Así reintentar un PUT que ya se aplicó (el cliente aún no tiene el
// id del tag creado) no elimina ese tag ni las confirmaciones que ya tenga.
func planearTags(existentes []sqlc.Tag, pedidos []TagEditado) (planTags, error) {
	// Hasta maxTags siempre; un catálogo que ya tenía más puede quedarse igual
	// o bajar, pero no crecer.
	if len(pedidos) > maxTags && len(pedidos) > len(existentes) {
		return planTags{}, fmt.Errorf("%w: un incidente no puede tener más de %d tags (o más de los que ya tenía, si ya pasaba de %d)",
			ErrInvalido, maxTags, maxTags)
	}

	porID := make(map[int]sqlc.Tag, len(existentes))
	for _, t := range existentes {
		porID[t.ID] = t
	}

	referenciados := make(map[int]bool, len(pedidos))
	for _, p := range pedidos {
		if p.ID == nil {
			continue
		}
		if _, ok := porID[*p.ID]; !ok {
			return planTags{}, fmt.Errorf("%w: el tag %d no es de este incidente", ErrInvalido, *p.ID)
		}
		referenciados[*p.ID] = true
	}

	porNombre := make(map[string]sqlc.Tag, len(existentes))
	for _, t := range existentes {
		clave := strings.ToLower(t.Nombre)
		if _, repetido := porNombre[clave]; !referenciados[t.ID] && !repetido {
			porNombre[clave] = t
		}
	}

	var plan planTags
	conservados := make(map[int]bool, len(pedidos))
	for _, p := range pedidos {
		var antes sqlc.Tag
		var ok bool
		if p.ID != nil {
			antes, ok = porID[*p.ID]
		} else {
			antes, ok = porNombre[strings.ToLower(p.Nombre)]
		}
		if !ok {
			plan.Crear = append(plan.Crear, sqlc.CreateTagParams{Nombre: p.Nombre, Peso: p.Peso})
			continue
		}

		conservados[antes.ID] = true
		if antes.Nombre != p.Nombre || antes.Peso != p.Peso {
			plan.Modificar = append(plan.Modificar, tagModificado{Antes: antes, Nombre: p.Nombre, Peso: p.Peso})
		}
	}

	for _, t := range existentes {
		if !conservados[t.ID] {
			plan.Borrar = append(plan.Borrar, t)
		}
	}
	return plan, nil
}
