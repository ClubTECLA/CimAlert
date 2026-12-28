package incidente

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// pngIcono dibuja un cuadro del color dado en el centro de un PNG transparente de lado x lado.
func pngIcono(t *testing.T, lado int, c color.Color) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, lado, lado))
	for y := lado / 4; y < lado*3/4; y++ {
		for x := lado / 4; x < lado*3/4; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestSubirIcono_GuardaLaSiluetaEnBlanco(t *testing.T) {
	store := &fakeIncidenteStore{}
	actor := uuid.New()
	// Datos pegados al final del PNG: no deben guardarse.
	archivo := append(pngIcono(t, LadoIcono, color.NRGBA{R: 200, G: 10, B: 30, A: 255}), "<script>"...)

	icono, err := NewService(store, nil).SubirIcono(context.Background(), actor, "  Bache  ", bytes.NewReader(archivo))
	if err != nil {
		t.Fatalf("SubirIcono() error = %v", err)
	}
	if icono.Nombre != "Bache" || !icono.Subido || icono.Clave != store.iconoArg.Icono.Clave || store.iconoArg.ActorID != actor {
		t.Fatalf("icono = %+v, guardado = %+v", icono, store.iconoArg)
	}
	if bytes.Contains(store.iconoArg.Icono.Imagen, []byte("<script>")) {
		t.Error("se guardaron los datos pegados al PNG")
	}
	img, err := png.Decode(bytes.NewReader(store.iconoArg.Icono.Imagen))
	if err != nil {
		t.Fatal(err)
	}
	if got := color.NRGBAModel.Convert(img.At(LadoIcono/2, LadoIcono/2)); got != (color.NRGBA{255, 255, 255, 255}) {
		t.Errorf("centro = %v, quería blanco", got)
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Errorf("esquina con alfa %d, quería transparente", a)
	}
}

func TestSubirIcono_Invalido(t *testing.T) {
	bueno := pngIcono(t, LadoIcono, color.Black)
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, image.NewRGBA(image.Rect(0, 0, LadoIcono, LadoIcono)), nil); err != nil {
		t.Fatal(err)
	}
	opaco := image.NewGray(image.Rect(0, 0, LadoIcono, LadoIcono))
	var sinFondo bytes.Buffer
	if err := png.Encode(&sinFondo, opaco); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name, nombre string
		archivo      []byte
	}{
		{"sin nombre", "  ", bueno},
		{"nombre largo", strings.Repeat("a", 101), bueno},
		{"nombre con NUL", "a\x00b", bueno},
		{"vacío", "x", nil},
		{"svg", "x", []byte("<svg xmlns='http://www.w3.org/2000/svg'/>")},
		{"jpeg", "x", jpg.Bytes()},
		{"otras medidas", "x", pngIcono(t, 64, color.Black)},
		{"PNG cortado", "x", bueno[:len(bueno)/2]},
		{"muy pesado", "x", append(bytes.Clone(bueno), make([]byte, maxBytesIcono)...)},
		{"todo transparente", "x", pngIcono(t, LadoIcono, color.Transparent)},
		{"sin transparencia", "x", sinFondo.Bytes()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeIncidenteStore{}
			_, err := NewService(store, nil).SubirIcono(context.Background(), uuid.New(), tt.nombre, bytes.NewReader(tt.archivo))
			if !errors.Is(err, ErrIconoInvalido) {
				t.Fatalf("SubirIcono() error = %v, want %v", err, ErrIconoInvalido)
			}
			if store.iconoArg != nil {
				t.Fatal("se guardó un icono inválido")
			}
		})
	}
}
