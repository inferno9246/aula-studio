package main

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/inferno9246/aula-studio/internal/effects"
	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

func TestHW_NewTemplatePlayback(t *testing.T) {
	if os.Getenv("AULA_TEST_NEW_TEMPLATES") != "1" {
		t.Skip("physical preview with confirmed rollback")
	}
	keys, err := keylayout.Keys()
	if err != nil {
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
			t.Log("effect 1 multicolor, brightness 5, speed 3 restored")
		}
	}()
	for _, name := range []string{"Visor turquesa", "Lluvia de neón"} {
		doc := effectPreset(name, keys)
		if err := doc.Validate(keys); err != nil {
			t.Fatal(err)
		}
		t.Logf("START %s", name)
		start := time.Now()
		next := start
		success, missed := 0, 0
		var last effects.Frame
		for time.Since(start) < 2*time.Second {
			frame := effects.Render(doc, keys, time.Since(start).Seconds(), nil)
			err := device.StreamRGBFrame(frame.KeyColors(keys))
			if err != nil {
				if !errors.Is(err, aula.ErrNoACK) {
					t.Fatal(err)
				}
				missed++
				if missed >= 3 {
					t.Fatal(err)
				}
			} else {
				success++
				last = frame
				missed = 0
			}
			next = next.Add(90 * time.Millisecond)
			time.Sleep(time.Until(next))
		}
		if success < 12 {
			t.Fatalf("only %d confirmed frames", success)
		}
		colors, err := device.ReadPerKeyRGB()
		if err != nil {
			t.Fatal(err)
		}
		matches := 0
		for _, key := range keys {
			want := last[key.LightIndex]
			got := colors[int(key.LightIndex)]
			delta := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
			if delta(want[0], got.R) <= 2 && delta(want[1], got.G) <= 2 && delta(want[2], got.B) <= 2 {
				matches++
			}
		}
		if matches < len(keys)-5 {
			t.Fatalf("%s: only %d/%d key colors matched", name, matches, len(keys))
		}
		t.Logf("%s: %d confirmed frames; %d/%d key RGB values matched within 2 units", name, success, matches, len(keys))
	}
}
