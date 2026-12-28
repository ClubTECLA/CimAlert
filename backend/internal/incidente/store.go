package incidente

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/historial"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store expone las consultas que sqlc genera y añade las operaciones de
// incidentes que necesitan más de una sentencia dentro de una transacción.
type Store struct {
	*sqlc.Queries
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{Queries: sqlc.New(pool), pool: pool}
}

// CreateIncidenteConTags inserta el incidente y sus tags en la misma
// transacción: si un tag falla (p. ej. nombre repetido), no queda un
// incidente a medias.
func (s *Store) CreateIncidenteConTags(ctx context.Context, arg CreateTxParams) (Detalle, error) {
	detalle := Detalle{Tags: make([]sqlc.Tag, 0, len(arg.Tags))}

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var err error
		if detalle.Incidente, err = q.CreateIncidente(ctx, arg.Incidente); err != nil {
			return err
		}

		for _, t := range arg.Tags {
			t.IncidenteID = detalle.Incidente.ID
			tag, err := q.CreateTag(ctx, t)
			if err != nil {
				return err
			}
			detalle.Tags = append(detalle.Tags, tag)
		}

		return historial.Registrar(ctx, q, arg.ActorID, "incidente.crear", "incidente", strconv.Itoa(detalle.Incidente.ID),
			map[string]any{"nombre": detalle.Incidente.Nombre, "tags": nombresDeTags(detalle.Tags)})
	})
	if err != nil {
		return Detalle{}, err
	}

	return detalle, nil
}

// CreateTags inserta varios tags del catálogo de un incidente en la misma
// transacción: o se crean todos o ninguno. El IncidenteID de cada tag se
// toma de arg.IncidenteID.
//
// Bloquea el incidente (como UpdateIncidente) y, ya con el bloqueo, vuelve a
// revisar el límite de tags y los nombres repetidos sin importar mayúsculas:
// el servicio los revisó antes, pero otra petición pudo cambiar el catálogo
// entre medio. Devuelve pgx.ErrNoRows si el incidente no existe.
func (s *Store) CreateTags(ctx context.Context, arg CreateTagsTxParams) ([]sqlc.Tag, error) {
	tags := make([]sqlc.Tag, 0, len(arg.Tags))

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if _, err := q.GetIncidenteByIdForUpdate(ctx, arg.IncidenteID); err != nil {
			return err
		}
		existentes, err := q.ListTagsByIncidenteId(ctx, arg.IncidenteID)
		if err != nil {
			return err
		}
		if len(existentes)+len(arg.Tags) > maxTags {
			return fmt.Errorf("%w: un incidente no puede tener más de %d tags", ErrInvalido, maxTags)
		}
		usados := make(map[string]bool, len(existentes))
		for _, t := range existentes {
			usados[strings.ToLower(t.Nombre)] = true
		}
		for _, t := range arg.Tags {
			if usados[strings.ToLower(t.Nombre)] {
				return fmt.Errorf("%w: %q", ErrTagNameTaken, t.Nombre)
			}
		}

		for _, t := range arg.Tags {
			t.IncidenteID = arg.IncidenteID
			tag, err := q.CreateTag(ctx, t)
			if err != nil {
				return err
			}
			tags = append(tags, tag)
		}
		if _, err := q.IncrementarVersionTags(ctx, arg.IncidenteID); err != nil {
			return err
		}

		return historial.Registrar(ctx, q, arg.ActorID, "incidente.agregar_tags", "incidente", strconv.Itoa(arg.IncidenteID),
			map[string]any{"tags": nombresDeTags(tags)})
	})
	if err != nil {
		return nil, err
	}

	return tags, nil
}

// nombresDeTags devuelve los nombres de los tags, para los datos del historial.
func nombresDeTags(tags []sqlc.Tag) []string {
	nombres := make([]string, 0, len(tags))
	for _, t := range tags {
		nombres = append(nombres, t.Nombre)
	}
	return nombres
}

// UpdateIncidente actualiza el incidente y, si arg.Tags no es nil, deja su
// catálogo de tags como viene (ver aplicarTags), todo en una transacción junto
// con el historial. Devuelve también los reportes que cambiaron por los tags
// (sin repetir), para avisarles por SSE.
func (s *Store) UpdateIncidente(ctx context.Context, arg UpdateTxParams) (Detalle, []uuid.UUID, error) {
	var detalle Detalle
	var reportes []uuid.UUID

	err := db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		// Se lee el estado anterior dentro de la transacción, para compararlo
		// con el nuevo y guardar en el historial solo los campos que cambiaron.
		anterior, err := q.GetIncidenteByIdForUpdate(ctx, arg.Incidente.ID)
		if err != nil {
			return err
		}
		if arg.Nombre != anterior.Nombre {
			return ErrNombreFijo
		}
		if arg.Incidente.Icono == "" {
			arg.Incidente.Icono = anterior.Icono
		}
		// Con el incidente bloqueado, ningún otro cambio al catálogo puede
		// colarse entre esta comparación y aplicarTags.
		if arg.Tags != nil && (arg.VersionTags == nil || *arg.VersionTags != anterior.VersionTags) {
			return ErrCatalogoCambio
		}

		if detalle.Incidente, err = q.UpdateIncidente(ctx, arg.Incidente); err != nil {
			return err
		}

		datos := map[string]any{}
		if arg.Tags != nil {
			var cambios map[string]any
			cambios, reportes, err = aplicarTags(ctx, q, detalle.Incidente.ID, *arg.Tags)
			if err != nil {
				return err
			}
			if len(cambios) > 0 {
				datos["tags"] = cambios
				if detalle.Incidente.VersionTags, err = q.IncrementarVersionTags(ctx, detalle.Incidente.ID); err != nil {
					return err
				}
			}
		}

		if detalle.Tags, err = q.ListTagsByIncidenteId(ctx, detalle.Incidente.ID); err != nil {
			return err
		}
		if detalle.Tags == nil {
			detalle.Tags = []sqlc.Tag{}
		}

		if anterior.Etiqueta != detalle.Incidente.Etiqueta {
			datos["etiqueta"] = map[string]any{"antes": anterior.Etiqueta, "despues": detalle.Incidente.Etiqueta}
		}
		if anterior.Color != detalle.Incidente.Color {
			datos["color"] = map[string]any{"antes": anterior.Color, "despues": detalle.Incidente.Color}
		}
		if anterior.Icono != detalle.Incidente.Icono {
			datos["icono"] = map[string]any{"antes": anterior.Icono, "despues": detalle.Incidente.Icono}
		}
		if anterior.EstaActivo != detalle.Incidente.EstaActivo {
			datos["esta_activo"] = map[string]any{"antes": anterior.EstaActivo, "despues": detalle.Incidente.EstaActivo}
		}
		if !ptrIntEqual(anterior.TiempoLimite, detalle.Incidente.TiempoLimite) {
			datos["tiempo_limite"] = map[string]any{"antes": anterior.TiempoLimite, "despues": detalle.Incidente.TiempoLimite}
		}
		if !ptrFloat64Equal(anterior.Radio, detalle.Incidente.Radio) {
			datos["radio"] = map[string]any{"antes": anterior.Radio, "despues": detalle.Incidente.Radio}
		}

		var historialDatos any
		if len(datos) > 0 {
			historialDatos = datos
		}
		return historial.Registrar(ctx, q, arg.ActorID, "incidente.actualizar", "incidente", strconv.Itoa(detalle.Incidente.ID), historialDatos)
	})

	if err != nil {
		return Detalle{}, nil, err
	}
	return detalle, reportes, nil
}

// aplicarTags deja el catálogo de tags del incidente como piden los tags
// (ya validados por el servicio), dentro de la transacción de q. Devuelve lo
// que cambió, para el historial (vacío si no cambió nada), y los reportes que
// perdieron un tag o tienen uno renombrado.
//
// Primero bloquea los tags del incidente (ListTagsByIncidenteIdForUpdate):
// las confirmaciones en reportes esperan a que termine, así que lo que se
// borra, se cuenta y se recalcula es todo lo confirmado hasta ese momento.
//
// El orden importa:
//  1. Eliminar: primero las confirmaciones de esos tags en los reportes
//     (incidente_tags) y después los tags. Así el trigger trg_update_tag_counts
//     todavía encuentra el peso del tag y descuenta bien el conteo y el
//     puntaje de cada reporte, que se queda sin ese tag.
//  2. Modificar: si se renombran dos o más, primero se les pone un nombre
//     temporal, para que intercambiar nombres ("a"↔"b") no rompa el UNIQUE
//     (incidente_id, nombre) a medio camino.
//  3. Crear los nuevos (después de eliminar, para poder reusar un nombre).
//  4. Si cambió algún peso, recalcular el puntaje de los reportes que tienen
//     esos tags: el trigger suma y resta con el peso del momento.
func aplicarTags(ctx context.Context, q *sqlc.Queries, incidenteID int, pedidos []TagEditado) (map[string]any, []uuid.UUID, error) {
	existentes, err := q.ListTagsByIncidenteIdForUpdate(ctx, incidenteID)
	if err != nil {
		return nil, nil, err
	}
	plan, err := planearTags(existentes, pedidos)
	if err != nil {
		return nil, nil, err
	}

	cambios := map[string]any{}
	afectados := map[uuid.UUID]bool{}

	if len(plan.Borrar) > 0 {
		ids := make([]int, 0, len(plan.Borrar))
		for _, t := range plan.Borrar {
			ids = append(ids, t.ID)
		}
		reportes, err := q.DeleteIncidenteTagsByTagIds(ctx, ids)
		if err != nil {
			return nil, nil, err
		}
		if err := q.DeleteTags(ctx, sqlc.DeleteTagsParams{IncidenteID: incidenteID, TagIds: ids}); err != nil {
			return nil, nil, err
		}
		cambios["eliminados"] = nombresDeTags(plan.Borrar)
		// Un reporte puede tener varias filas (un usuario y un tag por fila).
		sinTag := make(map[uuid.UUID]bool, len(reportes))
		for _, r := range reportes {
			sinTag[r] = true
			afectados[r] = true
		}
		cambios["reportes_afectados"] = len(sinTag)
	}

	var renombrados []tagModificado
	for _, m := range plan.Modificar {
		if m.Nombre != m.Antes.Nombre {
			renombrados = append(renombrados, m)
		}
	}
	if len(renombrados) > 0 {
		ids := make([]int, 0, len(renombrados))
		for _, m := range renombrados {
			ids = append(ids, m.Antes.ID)
		}
		reportes, err := q.ListReportesByTagIds(ctx, ids)
		if err != nil {
			return nil, nil, err
		}
		for _, r := range reportes {
			afectados[r] = true
		}
	}
	if len(renombrados) > 1 {
		for _, m := range renombrados {
			if _, err := q.UpdateTag(ctx, sqlc.UpdateTagParams{
				ID: m.Antes.ID, IncidenteID: incidenteID, Nombre: nombreTemporal(), Peso: m.Antes.Peso,
			}); err != nil {
				return nil, nil, err
			}
		}
	}

	var pesosCambiados []int
	if len(plan.Modificar) > 0 {
		modificados := make([]map[string]any, 0, len(plan.Modificar))
		for _, m := range plan.Modificar {
			if _, err := q.UpdateTag(ctx, sqlc.UpdateTagParams{
				ID: m.Antes.ID, IncidenteID: incidenteID, Nombre: m.Nombre, Peso: m.Peso,
			}); err != nil {
				return nil, nil, err
			}
			if m.Peso != m.Antes.Peso {
				pesosCambiados = append(pesosCambiados, m.Antes.ID)
			}
			modificados = append(modificados, map[string]any{
				"id":      m.Antes.ID,
				"antes":   map[string]any{"nombre": m.Antes.Nombre, "peso": m.Antes.Peso},
				"despues": map[string]any{"nombre": m.Nombre, "peso": m.Peso},
			})
		}
		cambios["modificados"] = modificados
	}

	if len(plan.Crear) > 0 {
		creados := make([]sqlc.Tag, 0, len(plan.Crear))
		for _, t := range plan.Crear {
			t.IncidenteID = incidenteID
			tag, err := q.CreateTag(ctx, t)
			if err != nil {
				return nil, nil, err
			}
			creados = append(creados, tag)
		}
		cambios["creados"] = nombresDeTags(creados)
	}

	if len(pesosCambiados) > 0 {
		n, err := q.RecalcularScoresPorTags(ctx, pesosCambiados)
		if err != nil {
			return nil, nil, err
		}
		cambios["puntajes_recalculados"] = n
	}

	reportes := make([]uuid.UUID, 0, len(afectados))
	for r := range afectados {
		reportes = append(reportes, r)
	}
	return cambios, reportes, nil
}

// nombreTemporal da un nombre de tag que no choca con ninguno real (cabe en
// los 50 caracteres de tags.nombre), para el paso intermedio de los
// renombres.
func nombreTemporal() string {
	return "~" + uuid.NewString()
}

// ptrIntEqual compara dos punteros a int, considerando nil iguales solo entre sí.
func ptrIntEqual(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// ptrFloat64Equal compara dos punteros a float64, considerando nil iguales solo entre sí.
func ptrFloat64Equal(a, b *float64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
