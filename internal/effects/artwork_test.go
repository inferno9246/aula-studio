package effects

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"testing"

	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

func TestImportArtworkMapsImageAndGIF(t *testing.T) {
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 200, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 200; x++ {
			c := color.RGBA{R: 220, A: 255}
			if x >= 100 {
				c = color.RGBA{B: 210, A: 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	doc, err := ImportArtwork(&buf, "dos mitades.png", keys)
	if err != nil {
		t.Fatal(err)
	}
	frame := Render(doc, keys, 0, nil)
	if frame[aula.KeyEsc] != (RGB{220, 0, 0}) || frame[aula.KeyNum0] != (RGB{0, 0, 210}) || doc.Animated() {
		t.Fatalf("unexpected sample: %v %v", frame[aula.KeyEsc], frame[aula.KeyNum0])
	}
	palette := color.Palette{color.Black, color.RGBA{R: 200, A: 255}, color.RGBA{B: 200, A: 255}}
	a, b := image.NewPaletted(image.Rect(0, 0, 10, 10), palette), image.NewPaletted(image.Rect(0, 0, 10, 10), palette)
	for i := range a.Pix {
		a.Pix[i] = 1
		b.Pix[i] = 2
	}
	buf.Reset()
	if err := gif.EncodeAll(&buf, &gif.GIF{Image: []*image.Paletted{a, b}, Delay: []int{10, 10}}); err != nil {
		t.Fatal(err)
	}
	doc, err = ImportArtwork(&buf, "animated.gif", keys)
	if err != nil {
		t.Fatal(err)
	}
	if !doc.Animated() || len(doc.Layers[0].Frames) != 2 || Render(doc, keys, 0, nil)[aula.KeyW] != (RGB{200, 0, 0}) || Render(doc, keys, 1, nil)[aula.KeyW] != (RGB{0, 0, 200}) {
		t.Fatal("GIF frames failed")
	}
}
