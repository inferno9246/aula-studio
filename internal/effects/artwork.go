package effects

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"path/filepath"
	"strings"

	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/internal/lcdimage"
)

// ImportArtwork maps images onto the physical key layout. GIF frames are
// composited before sampling; animation timings are resampled to a smooth loop.
// The result is an ordinary painted composition, editable entirely in Create.
func ImportArtwork(input io.Reader, name string, keys []keylayout.Key) (Composition, error) {
	const maxBytes = 16 << 20
	data, err := io.ReadAll(io.LimitReader(input, maxBytes+1))
	if err != nil {
		return Composition{}, err
	}
	if len(data) > maxBytes {
		return Composition{}, fmt.Errorf("la imagen supera 16 MB")
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return Composition{}, fmt.Errorf("imagen inválida: %w", err)
	}
	if config.Width < 1 || config.Height < 1 || int64(config.Width)*int64(config.Height) > 4<<20 {
		return Composition{}, fmt.Errorf("imagen demasiado grande")
	}
	name = strings.TrimSpace(strings.TrimSuffix(filepath.Base(name), filepath.Ext(name)))
	if len([]rune(name)) > 64 {
		name = string([]rune(name)[:64])
	}
	if name == "" {
		name = "Imagen importada"
	}
	doc := New(name)
	layer := NewLayer(Timeline)
	layer.Name = "Imagen importada"
	if format != "gif" {
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return Composition{}, err
		}
		layer.Frames = []Keyframe{{At: 0, Colors: sampleArtwork(img, keys)}}
		doc.Layers = []Layer{layer}
		return doc, doc.Validate(keys)
	}
	if int64(config.Width)*int64(config.Height) > 512*512 {
		return Composition{}, fmt.Errorf("las animaciones de iluminación admiten hasta 262144 píxeles por fotograma")
	}
	if err := lcdimage.CheckGIFFrameLimit(data, 141); err != nil {
		return Composition{}, err
	}
	file, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return Composition{}, err
	}
	if len(file.Image) == 0 || len(file.Delay) != len(file.Image) {
		return Composition{}, fmt.Errorf("GIF sin fotogramas válidos")
	}
	var sampled []map[uint8]RGB
	var starts []float64
	var elapsed float64
	bounds := image.Rect(0, 0, config.Width, config.Height)
	background := image.NewUniform(color.Black)
	composite := image.NewRGBA(bounds)
	draw.Draw(composite, bounds, background, image.Point{}, draw.Src)
	for i, frame := range file.Image {
		if frame == nil || !frame.Bounds().In(bounds) {
			return Composition{}, fmt.Errorf("fotograma GIF fuera de sus límites")
		}
		dispose := byte(0)
		if i < len(file.Disposal) {
			dispose = file.Disposal[i]
		}
		var previous *image.RGBA
		if dispose == gif.DisposalPrevious {
			previous = image.NewRGBA(bounds)
			copy(previous.Pix, composite.Pix)
		}
		draw.Draw(composite, frame.Bounds(), frame, frame.Bounds().Min, draw.Over)
		starts = append(starts, elapsed)
		sampled = append(sampled, sampleArtwork(composite, keys))
		elapsed += max(.03, float64(file.Delay[i])/100)
		switch dispose {
		case gif.DisposalPrevious:
			composite = previous
		case gif.DisposalBackground:
			draw.Draw(composite, frame.Bounds(), background, image.Point{}, draw.Src)
		}
	}
	doc.Duration = max(2, min(30, elapsed))
	// At least half a second between imported frames, with smooth interpolation,
	// avoids reproducing rapid cut-to-black transitions from an animation.
	count := min(len(sampled), max(1, int(doc.Duration/.5)))
	layer.Frames = nil
	source := 0
	for i := 0; i < count; i++ {
		at := float64(i) * doc.Duration / float64(count)
		sourceTime := float64(i) * elapsed / float64(count)
		for source+1 < len(starts) && starts[source+1] <= sourceTime {
			source++
		}
		layer.Frames = append(layer.Frames, Keyframe{At: at, Colors: sampled[source], Ease: "smooth"})
	}
	doc.Layers = []Layer{layer}
	return doc, doc.Validate(keys)
}

func sampleArtwork(img image.Image, keys []keylayout.Key) map[uint8]RGB {
	bounds := img.Bounds()
	colors := make(map[uint8]RGB, len(keys))
	for _, key := range keys {
		var sums [3]uint64
		// Average 16 samples within each physical key, rather than treating a
		// single source pixel as the key colour.
		for row := 0; row < 4; row++ {
			for col := 0; col < 4; col++ {
				x := clamp(float64(key.Rect.X-5+key.Rect.W*(float32(col)+.5)/4) / 792)
				y := clamp(float64(key.Rect.Y-32+key.Rect.H*(float32(row)+.5)/4) / 240)
				ix := bounds.Min.X + min(bounds.Dx()-1, int(math.Floor(x*float64(bounds.Dx()))))
				iy := bounds.Min.Y + min(bounds.Dy()-1, int(math.Floor(y*float64(bounds.Dy()))))
				r, g, b, _ := img.At(ix, iy).RGBA()
				sums[0] += uint64(r)
				sums[1] += uint64(g)
				sums[2] += uint64(b)
			}
		}
		colors[key.LightIndex] = RGB{uint8(sums[0] / 16 >> 8), uint8(sums[1] / 16 >> 8), uint8(sums[2] / 16 >> 8)}
	}
	return colors
}
