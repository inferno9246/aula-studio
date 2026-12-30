package main

import (
	_ "embed"
	"encoding/json"
	"image/color"
	"math"
	"time"

	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

// Captured on a wired F108 Pro at brightness 5, speed 3, direction 0 and
// multicolor. Each frame contains RGB triples indexed by the device's LED map.
//
//go:embed assets/effect-samples.json
var capturedEffectsJSON []byte

type effectSample struct {
	Interval float64  `json:"interval"`
	Frames   [][]byte `json:"frames"`
}

var capturedEffects = func() map[aula.LightingMode]effectSample {
	var samples map[aula.LightingMode]effectSample
	if err := json.Unmarshal(capturedEffectsJSON, &samples); err != nil {
		return nil
	}
	// Both recordings stop partway through a cycle. Complete the fade
	// and the missing red-to-blue transition before looping the preview.
	breath := samples[aula.ModeBreath]
	if len(breath.Frames) == 20 {
		for i := 8; i > 0; i-- {
			breath.Frames = append(breath.Frames, breath.Frames[i])
		}
		samples[aula.ModeBreath] = breath
	}
	spectrum := samples[aula.ModeSpectrum]
	if len(spectrum.Frames) == 24 {
		for _, frame := range spectrum.Frames[:12] {
			next := make([]byte, len(frame))
			for i := 0; i+2 < len(frame); i += 3 {
				next[i], next[i+1], next[i+2] = frame[i+2], frame[i], frame[i+1]
			}
			spectrum.Frames = append(spectrum.Frames, next)
		}
		samples[aula.ModeSpectrum] = spectrum
	}
	return samples
}()

func capturedPreview(keys []keylayout.Key, cfg aula.LightingConfig, seconds float64, tapped keylayout.Key, sinceTap time.Duration) (keyColors, bool) {
	sample, ok := capturedEffects[cfg.Mode]
	var frame keyColors
	if !ok || sample.Interval <= 0 || len(sample.Frames) == 0 {
		return frame, false
	}
	// The single-color version uses the same spatial brightness pattern.
	// Static effects are independent of the clock.
	position := seconds / sample.Interval * (.5 + float64(cfg.Speed)/6)
	if cfg.Direction == 1 && len(directionOptions(cfg.Mode)) > 0 {
		position = -position
	}
	position = fraction(position/float64(len(sample.Frames))) * float64(len(sample.Frames))
	index := int(position) % len(sample.Frames)
	first, second := sample.Frames[index], sample.Frames[(index+1)%len(sample.Frames)]
	weight := int(fraction(position) * 255)
	for _, key := range keys {
		offset := int(key.LightIndex) * 3
		if offset+2 >= len(first) || offset+2 >= len(second) {
			continue
		}
		a := color.NRGBA{R: first[offset], G: first[offset+1], B: first[offset+2], A: 255}
		b := color.NRGBA{R: second[offset], G: second[offset+1], B: second[offset+2], A: 255}
		value := mix(a, b, weight, 255)
		if !cfg.Colorful && !rainbowOnly(cfg.Mode) {
			intensity := min(1, float64(int(value.R)+int(value.G)+int(value.B))/253)
			if cfg.Mode == aula.ModeStatic || cfg.Mode == aula.ModeSingleOff {
				intensity = 1
			}
			value = dim(color.NRGBA{R: cfg.R, G: cfg.G, B: cfg.B, A: 255}, intensity)
		}
		level := float64(cfg.Brightness) / 5
		if cfg.Mode == aula.ModeSingleOff && tapped.LightIndex == key.LightIndex {
			level *= math.Min(1, max(0, sinceTap.Seconds()))
		}
		frame[key.LightIndex] = dim(value, level)
	}
	return frame, true
}
