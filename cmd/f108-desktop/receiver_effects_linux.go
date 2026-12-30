package main

import (
	"math"

	"github.com/inferno9246/aula-studio/internal/effects"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

// receiverAlternative suggests a full-board firmware animation for a project.
// The picker shows the replacement before applying it. Keep unsupported
// timelines and static paintings intact, and never change the project itself.
func receiverAlternative(doc effects.Composition) (aula.LightingConfig, bool) {
	// Foreground layers are composited last. Prefer their movement to an
	// ambient backdrop; static accents carry no firmware animation.
	for i := len(doc.Layers) - 1; i >= 0; i-- {
		layer := &doc.Layers[i]
		if !layer.Visible || layer.Opacity == 0 || !layer.Kind.Motion() {
			continue
		}
		return nativeMotion(layer)
	}
	return aula.LightingConfig{}, false
}

func nativeMotion(layer *effects.Layer) (aula.LightingConfig, bool) {
	cfg := aula.DefaultLightingConfig()
	switch layer.Kind {
	case effects.Sweep, effects.Comet:
		cfg.Mode = aula.ModeShuttle
	case effects.Spiral, effects.Vortex, effects.Orbit:
		cfg.Mode = aula.ModeRotating
	case effects.Wave, effects.Spectrum, effects.GradientScroll, effects.Ocean:
		cfg.Mode = aula.ModeRolling
	case effects.Aurora, effects.Mist, effects.Fire:
		cfg.Mode = aula.ModeFlowing
	case effects.Stars:
		cfg.Mode = aula.ModeGlittering
	case effects.CrossWave:
		cfg.Mode = aula.ModeTilt
	case effects.Halo:
		cfg.Mode = aula.ModeExplode
	case effects.Trail:
		cfg.Mode = aula.ModeLaunch
	case effects.Breathe:
		cfg.Mode = aula.ModeBreath
	case effects.ColorShift:
		cfg.Mode = aula.ModeSpectrum
	case effects.Rain:
		cfg.Mode = aula.ModeFalling
	case effects.Ripple:
		cfg.Mode = aula.ModeOutward
	case effects.ReactiveRipple:
		cfg.Mode = aula.ModeRipples
	case effects.Reactive:
		cfg.Mode = aula.ModeSingleOn
	default:
		return aula.LightingConfig{}, false
	}
	cfg.Speed = uint8(max(1, min(5, math.Round(layer.Speed*9))))
	cfg.Brightness = uint8(max(1, min(5, math.Round(layer.Opacity*5))))
	cfg.R, cfg.G, cfg.B = layer.Primary[0], layer.Primary[1], layer.Primary[2]
	cfg.Colorful = layer.ColorMode == effects.ColorRainbow || layer.ColorMode == effects.ColorPalette || layer.Kind == effects.Spectrum || rainbowOnly(cfg.Mode)
	if cfg.R == 0 && cfg.G == 0 && cfg.B == 0 && !cfg.Colorful {
		cfg.Colorful = true
	}
	if layer.Direction == "left" && len(directionOptions(cfg.Mode)) > 0 {
		cfg.Direction = 1
	}
	return cfg, true
}

func (s *lightingStudio) playReceiverAlternative(cfg aula.LightingConfig) {
	if !s.hasConfigTransport() || s.busy {
		return
	}
	p := newProfile(effectNames[cfg.Mode])
	p.Kind, p.Native = profileNative, cfg
	s.activateProfile(p)
}
