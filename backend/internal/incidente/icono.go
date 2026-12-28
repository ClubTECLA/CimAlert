package incidente

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"strings"
	"unicode/utf8"

	"github.com/ClubTECLA/cimalert/backend/internal/db"
	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/historial"
	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/ClubTECLA/cimalert/backend/internal/httperr"
	"github.com/ClubTECLA/cimalert/backend/internal/middleware"
	"github.com/google/uuid"
)

// Un icono subido se guarda en la base y no en multimedia: pesa unos pocos KB,
// necesita transparencia (multimedia solo guarda JPEG y MP4) y así entra en la
// misma transacción que su registro en el historial.
const (
	// LadoIcono es el ancho y alto de un icono subido: el tamaño de los iconos
	// que la app dibuja en el mapa.
	LadoIcono = 104
	// maxBytesIcono es más de lo que ocupa un PNG de LadoIcono sin comprimir.
	maxBytesIcono  = 128 << 10
	maxNombreIcono = 100
	// fkIcono es la llave foránea de incidentes.icono.
	fkIcono = "incidentes_icono_fkey"
	// cacheIcono: la imagen de una clave nunca cambia.
	cacheIcono = "public, max-age=31536000, immutable"
)

var errIconoInexistente = fmt.Errorf("%w: el icono no existe", ErrInvalido)

// CrearIconoTxParams es el icono ya validado y quién lo sube, para el historial.
type CrearIconoTxParams struct {
	Icono   sqlc.CreateIconoParams
	ActorID uuid.UUID
}

// CrearIcono guarda el icono y deja constancia en el historial en la misma transacción.
func (s *Store) CrearIcono(ctx context.Context, arg CrearIconoTxParams) error {
	return db.ExecTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := q.CreateIcono(ctx, arg.Icono); err != nil {
			return err
		}
		return historial.Registrar(ctx, q, arg.ActorID, "icono.subir", "icono", arg.Icono.Clave,
			map[string]any{"nombre": arg.Icono.Nombre})
	})
}

// ListarIconos devuelve los iconos que puede usar un incidente: primero los del
// sistema y luego los subidos, del más antiguo al más reciente.
func (s *Service) ListarIconos(ctx context.Context) ([]sqlc.ListIconosRow, error) {
	return s.store.ListIconos(ctx)
}

// SubirIcono guarda un icono nuevo y lo devuelve con la clave que le tocó.
func (s *Service) SubirIcono(ctx context.Context, userID uuid.UUID, nombre string, archivo io.Reader) (sqlc.ListIconosRow, error) {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" || utf8.RuneCountInString(nombre) > maxNombreIcono || !utf8.ValidString(nombre) || strings.ContainsRune(nombre, 0) {
		return sqlc.ListIconosRow{}, fmt.Errorf("%w: el nombre debe tener entre 1 y %d caracteres", ErrIconoInvalido, maxNombreIcono)
	}
	imagen, err := prepararIcono(archivo)
	if err != nil {
		return sqlc.ListIconosRow{}, err
	}

	clave := uuid.NewString()
	if err := s.store.CrearIcono(ctx, CrearIconoTxParams{
		Icono:   sqlc.CreateIconoParams{Clave: clave, Nombre: nombre, Imagen: imagen},
		ActorID: userID,
	}); err != nil {
		return sqlc.ListIconosRow{}, err
	}
	return sqlc.ListIconosRow{Clave: clave, Nombre: nombre, Subido: true}, nil
}

// ImagenIcono devuelve el PNG de un icono subido. Los del sistema no tienen
// imagen: los dibuja cada cliente.
func (s *Service) ImagenIcono(ctx context.Context, clave string) ([]byte, error) {
	imagen, err := s.store.GetImagenIcono(ctx, clave)
	if db.IsNotFound(err) {
		return nil, ErrIconoNotFound
	}
	return imagen, err
}

// prepararIcono comprueba que archivo sea un PNG de LadoIcono por lado con
// fondo transparente y devuelve su silueta en blanco. Así se ve igual que los
// iconos del sistema sobre el color de cualquier categoría. Volver a codificarlo
// también descarta metadatos y cualquier dato pegado al archivo.
func prepararIcono(archivo io.Reader) ([]byte, error) {
	datos, err := io.ReadAll(io.LimitReader(archivo, maxBytesIcono+1))
	if err != nil {
		return nil, fmt.Errorf("%w: no se pudo leer el archivo", ErrIconoInvalido)
	}
	if len(datos) > maxBytesIcono {
		return nil, fmt.Errorf("%w: el icono no puede pesar más de %d KB", ErrIconoInvalido, maxBytesIcono>>10)
	}

	// Las medidas se revisan antes de decodificar, que es lo que gasta memoria.
	cfg, err := png.DecodeConfig(bytes.NewReader(datos))
	if err != nil {
		return nil, fmt.Errorf("%w: el icono debe ser un PNG", ErrIconoInvalido)
	}
	if cfg.Width != LadoIcono || cfg.Height != LadoIcono {
		return nil, fmt.Errorf("%w: el icono debe medir %d x %d píxeles", ErrIconoInvalido, LadoIcono, LadoIcono)
	}
	original, err := png.Decode(bytes.NewReader(datos))
	if err != nil {
		return nil, fmt.Errorf("%w: el PNG está dañado", ErrIconoInvalido)
	}

	limites := original.Bounds()
	silueta := image.NewNRGBA(image.Rect(0, 0, LadoIcono, LadoIcono))
	var visibles, transparentes int
	for y := range LadoIcono {
		for x := range LadoIcono {
			_, _, _, a := original.At(limites.Min.X+x, limites.Min.Y+y).RGBA()
			silueta.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: uint8(a >> 8)})
			if a >= 0x8000 {
				visibles++
			} else {
				transparentes++
			}
		}
	}
	if visibles == 0 || transparentes == 0 {
		return nil, fmt.Errorf("%w: el icono debe tener un dibujo sobre fondo transparente", ErrIconoInvalido)
	}

	var salida bytes.Buffer
	if err := png.Encode(&salida, silueta); err != nil {
		return nil, fmt.Errorf("codificar icono: %w", err)
	}
	return salida.Bytes(), nil
}

func toIcono(i sqlc.ListIconosRow) httpapi.Icono {
	return httpapi.Icono{Clave: i.Clave, Nombre: i.Nombre, Subido: i.Subido}
}

// ListarIconos devuelve el catálogo de iconos.
func (h *Handler) ListarIconos(ctx context.Context, _ httpapi.ListarIconosRequestObject) (httpapi.ListarIconosResponseObject, error) {
	iconos, err := h.svc.ListarIconos(ctx)
	if err != nil {
		return nil, err
	}
	out := make(httpapi.ListarIconos200JSONResponse, 0, len(iconos))
	for _, i := range iconos {
		out = append(out, toIcono(i))
	}
	return out, nil
}

// SubirIcono agrega un icono al catálogo. Solo admins, igual que CrearIncidente.
func (h *Handler) SubirIcono(ctx context.Context, request httpapi.SubirIconoRequestObject) (httpapi.SubirIconoResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, httperr.ErrNoAutenticado
	}

	nombre, archivo, err := leerFormularioIcono(request.Body)
	if err != nil {
		return nil, err
	}
	icono, err := h.svc.SubirIcono(ctx, userID, nombre, bytes.NewReader(archivo))
	if err != nil {
		return nil, err
	}
	return httpapi.SubirIcono201JSONResponse(toIcono(icono)), nil
}

// leerFormularioIcono saca del multipart los campos nombre y file, en cualquier
// orden. Lee como máximo un byte más de lo permitido: prepararIcono rechaza el exceso.
func leerFormularioIcono(r *multipart.Reader) (nombre string, archivo []byte, err error) {
	for {
		parte, err := r.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", nil, fmt.Errorf("%w: petición multipart inválida", ErrIconoInvalido)
		}
		contenido, err := io.ReadAll(io.LimitReader(parte, maxBytesIcono+1))
		if err != nil {
			return "", nil, fmt.Errorf("%w: petición multipart inválida", ErrIconoInvalido)
		}
		switch parte.FormName() {
		case "nombre":
			nombre = string(contenido)
		case "file":
			archivo = contenido
		}
	}
	if archivo == nil {
		return "", nil, fmt.Errorf("%w: falta el archivo", ErrIconoInvalido)
	}
	return nombre, archivo, nil
}

// ObtenerImagenIcono sirve el PNG de un icono subido. Es pública porque el mapa
// y las etiquetas de imagen no mandan el token.
func (h *Handler) ObtenerImagenIcono(ctx context.Context, request httpapi.ObtenerImagenIconoRequestObject) (httpapi.ObtenerImagenIconoResponseObject, error) {
	imagen, err := h.svc.ImagenIcono(ctx, request.Clave)
	if err != nil {
		return nil, err
	}
	cache := cacheIcono
	return httpapi.ObtenerImagenIcono200ImagepngResponse{
		Body:          bytes.NewReader(imagen),
		ContentLength: int64(len(imagen)),
		Headers:       httpapi.ObtenerImagenIcono200ResponseHeaders{CacheControl: &cache},
	}, nil
}
