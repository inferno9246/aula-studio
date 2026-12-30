package main

import (
	"testing"
	"time"

	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

func TestSingleKeyEffectsAffectOnlyThePressedKey(t *testing.T) {
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	var pressed, neighbor keylayout.Key
	for _, key := range keys {
		switch key.LightIndex {
		case aula.KeyW:
			pressed = key
		case aula.KeyA:
			neighbor = key
		}
	}
	cfg := aula.LightingConfig{Mode: aula.ModeSingleOff, Brightness: 5, Speed: 3, Colorful: true}
	before := effectPreview(keys, cfg, 1, keylayout.Key{}, 0)
	later := effectPreview(keys, cfg, 5, pressed, 0)
	if later[pressed.LightIndex].R|later[pressed.LightIndex].G|later[pressed.LightIndex].B != 0 ||
		later[neighbor.LightIndex] != before[neighbor.LightIndex] {
		t.Fatal("SingleOff must darken the selected key without animating other keys")
	}

	cfg.Mode = aula.ModeSingleOn
	idle := effectPreview(keys, cfg, 0, keylayout.Key{}, 0)
	on := effectPreview(keys, cfg, 1, pressed, 0)
	released := effectPreview(keys, cfg, 2, pressed, 2*time.Second)
	if idle[pressed.LightIndex] != released[pressed.LightIndex] ||
		on[pressed.LightIndex] == idle[pressed.LightIndex] ||
		on[neighbor.LightIndex] != idle[neighbor.LightIndex] {
		t.Fatal("SingleOn must light only the selected key and fade back to idle")
	}
}

func TestPreviewLoopKeepsTheBreathingAndSpectrumTransitionsSmooth(t *testing.T) {
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []aula.LightingMode{aula.ModeBreath, aula.ModeSpectrum} {
		cfg := aula.DefaultLightingConfig()
		cfg.Mode = mode
		sample := capturedEffects[mode]
		if len(sample.Frames) == 0 {
			t.Fatal("missing hardware sample")
		}
		previous := effectPreview(keys, cfg, 0, keylayout.Key{}, 0)
		for i := 1; i <= len(sample.Frames); i++ {
			frame := effectPreview(keys, cfg, float64(i)*sample.Interval, keylayout.Key{}, 0)
			for _, key := range keys {
				a, b := previous[key.LightIndex], frame[key.LightIndex]
				for _, delta := range []int{int(a.R) - int(b.R), int(a.G) - int(b.G), int(a.B) - int(b.B)} {
					if delta < -90 || delta > 90 {
						t.Fatalf("mode %v frame %d jumps from %v to %v", mode, i, a, b)
					}
				}
			}
			previous = frame
		}
	}
}
