package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/inferno9246/aula-studio/internal/effects"
	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

// Opt-in physical test. Uses volatile RGB streaming and restores effect 1.
func TestHW_ImportedArtworkPlayback(t *testing.T) {
	if os.Getenv("AULA_TEST_ARTWORK") != "1" {
		t.Skip("requires user-approved RGB preview and restoration")
	}
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	palette := color.Palette{color.RGBA{R: 220, G: 45, B: 45, A: 255}, color.RGBA{R: 35, G: 80, B: 225, A: 255}, color.RGBA{R: 35, G: 200, B: 100, A: 255}, color.RGBA{R: 155, G: 65, B: 210, A: 255}}
	makeFrame := func(left, right uint8) *image.Paletted {
		img := image.NewPaletted(image.Rect(0, 0, 160, 48), palette)
		for y := 0; y < 48; y++ {
			for x := 0; x < 160; x++ {
				index := left
				if x >= 80 {
					index = right
				}
				img.SetColorIndex(x, y, index)
			}
		}
		return img
	}
	var pngData, gifData bytes.Buffer
	if err := png.Encode(&pngData, makeFrame(0, 1)); err != nil {
		t.Fatal(err)
	}
	if err := gif.EncodeAll(&gifData, &gif.GIF{Image: []*image.Paletted{makeFrame(0, 1), makeFrame(2, 3)}, Delay: []int{150, 150}}); err != nil {
		t.Fatal(err)
	}
	device, err := aula.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	defer func() {
		if err := device.SetLighting(aula.DefaultLightingConfig()); err != nil {
			t.Errorf("restore effect 1: %v", err)
		} else {
			t.Log("restored effect 1")
		}
	}()
	for _, example := range []struct {
		name     string
		data     []byte
		duration time.Duration
	}{{"prueba.png", pngData.Bytes(), 4 * time.Second}, {"prueba.gif", gifData.Bytes(), 9 * time.Second}} {
		doc, err := effects.ImportArtwork(bytes.NewReader(example.data), example.name, keys)
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		var reopened effects.Composition
		if err := json.Unmarshal(encoded, &reopened); err != nil {
			t.Fatal(err)
		}
		if err := reopened.Validate(keys); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		next := start
		confirmed := 0
		var last effects.Frame
		t.Logf("START %s: %d imported frames", example.name, len(reopened.Layers[0].Frames))
		for time.Since(start) < example.duration {
			at := time.Since(start).Seconds()
			frame := effects.Render(reopened, keys, at, nil)
			if frame != effects.Render(doc, keys, at, nil) {
				t.Fatal("JSON export/import changed rendered RGB")
			}
			if err := device.StreamRGBFrame(frame.KeyColors(keys)); err != nil {
				t.Fatal(err)
			}
			confirmed++
			last = frame
			next = next.Add(95 * time.Millisecond)
			time.Sleep(time.Until(next))
		}
		actual, err := device.ReadPerKeyRGB()
		if err != nil {
			t.Fatal(err)
		}
		matched := 0
		delta := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
		for _, key := range keys {
			want := last[key.LightIndex]
			got := actual[int(key.LightIndex)]
			if delta(want[0], got.R) <= 2 && delta(want[1], got.G) <= 2 && delta(want[2], got.B) <= 2 {
				matched++
			}
		}
		t.Logf("%s: %d ACK, %d/%d RGB matched within 2 units", example.name, confirmed, matched, len(keys))
		if matched < len(keys)-5 {
			t.Fatalf("RGB mismatch for %s", example.name)
		}
	}
}
