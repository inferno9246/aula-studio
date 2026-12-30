package main

import (
	"image/color"
	"math"
	"time"

	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

var effectNames = []string{
	"Apagado", "Fijo", "Encender al pulsar", "Apagar al pulsar", "Destellos",
	"Gotas en caída", "Multicolor", "Respiración", "Ciclo de espectro", "Onda central · hacia los lados", "Barrido por filas",
	"Onda · efecto 1", "Vórtice", "Explosión al pulsar", "Lanzamiento al pulsar", "Ondas al pulsar", "Flujo", "Latido", "Cascada inclinada", "Vaivén",
}

func directionOptions(mode aula.LightingMode) []string {
	switch mode {
	case aula.ModeScrolling:
		return []string{"Hacia abajo", "Hacia arriba"}
	case aula.ModeRolling:
		return []string{"Hacia la derecha", "Hacia la izquierda"}
	case aula.ModeRotating, aula.ModeFlowing, aula.ModeTilt:
		return []string{"Normal", "Invertida"}
	default:
		return nil
	}
}

func rainbowOnly(mode aula.LightingMode) bool {
	return mode == aula.ModeColourful || mode == aula.ModeSpectrum
}

func effectPreview(keys []keylayout.Key, cfg aula.LightingConfig, seconds float64, tapped keylayout.Key, sinceTap time.Duration) keyColors {
	var frame keyColors
	if cfg.Mode == aula.ModeOff || cfg.Brightness == 0 {
		return frame
	}
	if sampled, ok := capturedPreview(keys, cfg, seconds, tapped, sinceTap); ok {
		return sampled
	}
	base := color.NRGBA{R: cfg.R, G: cfg.G, B: cfg.B, A: 255}
	phase := seconds * (.10 + .06*float64(cfg.Speed))
	brightness := float64(cfg.Brightness) / 5
	elapsed := max(0, sinceTap.Seconds())
	if cfg.Mode == aula.ModeStatic || cfg.Mode == aula.ModeSingleOn || cfg.Mode == aula.ModeSingleOff {
		phase = 0
	}
	if cfg.Direction == 1 {
		phase = -phase
	}
	for _, key := range keys {
		x, y := keyPosition(key)
		center := math.Hypot(x-.46, (y-.45)*.55)
		fromTap := math.Hypot(float64(key.Rect.X-tapped.Rect.X), float64(key.Rect.Y-tapped.Rect.Y)) / 800
		spatial, intensity := x, 1.0
		switch cfg.Mode {
		case aula.ModeSingleOn:
			intensity = 0
			if key.LightIndex == tapped.LightIndex {
				intensity = max(0, 1-elapsed)
			}
		case aula.ModeSingleOff:
			if key.LightIndex == tapped.LightIndex {
				intensity = min(1, elapsed)
			}
		case aula.ModeGlittering:
			intensity = .32 + .68*math.Pow(wave(phase+float64(key.LightIndex)*.381), 5)
		case aula.ModeFalling:
			column := math.Round(x * 22)
			drop := fraction(phase*1.35+column*.61803) * 1.55
			spatial = column*.09 + drop*.2
			intensity = .08 + .92*max(0, 1-math.Abs(y-drop)*3.4)
		case aula.ModeColourful:
			spatial = 3.1 * x
		case aula.ModeBreath:
			intensity = .10 + .90*wave(phase*.65)
		case aula.ModeSpectrum:
			spatial = 0
		case aula.ModeOutward:
			spatial = center * 1.8
			intensity = .15 + .85*math.Pow(wave(spatial-phase), 3)
		case aula.ModeScrolling:
			spatial = math.Round(y*5) / 5
			intensity = .60 + .40*wave(spatial-phase)
		case aula.ModeRolling:
			intensity = .63 + .37*wave(x-phase)
		case aula.ModeRotating:
			spatial = math.Atan2((y-.46)*.6, x-.48) / (2 * math.Pi)
			intensity = .2 + .8*wave(spatial-phase)
		case aula.ModeExplode:
			spatial = fromTap
			intensity = 0
			if tapped.LightIndex != 0 {
				intensity = sustain(elapsed, 1) * max(0, 1-fromTap/max(.035, elapsed*.8))
			}
		case aula.ModeLaunch:
			intensity = 0
			if tapped.LightIndex != 0 {
				tapX, tapY := keyPosition(tapped)
				spatial = x
				travel := elapsed * (.30 + float64(cfg.Speed)*.12)
				intensity = sustain(elapsed, 1.6) * max(0, 1-math.Abs(math.Abs(x-tapX)-travel)*11) * max(0, 1-math.Abs(y-tapY)*6)
			}
		case aula.ModeRipples:
			spatial = fromTap
			intensity = 0
			if tapped.LightIndex != 0 {
				radius := elapsed * (.25 + float64(cfg.Speed)*.14)
				intensity = sustain(elapsed, 1.5) * max(0, 1-math.Abs(fromTap-radius)*14)
			}
		case aula.ModeFlowing:
			spatial = x*.7 + y*.32 + .1*wave(y-phase)
			intensity = .48 + .52*wave(spatial-phase)
		case aula.ModePulsating:
			spatial = 2.4*x - .65*y + .25*wave(y)
			intensity = .08 + .92*math.Pow(wave(spatial-phase), 3)
		case aula.ModeTilt:
			spatial = 3.5*x - .95*y
			intensity = .07 + .93*math.Pow(wave(spatial-phase), 6)
		case aula.ModeShuttle:
			position := wave(phase * .7)
			intensity = .05 + .95*max(0, 1-math.Abs(x-position)*9)
		}
		value := base
		if cfg.Colorful || rainbowOnly(cfg.Mode) {
			value = rainbow(spatial - phase)
		}
		frame[key.LightIndex] = dim(value, brightness*intensity)
	}
	return frame
}

func keyPosition(key keylayout.Key) (x, y float64) {
	x = (float64(key.Rect.X+key.Rect.W/2) - 25) / 745
	y = (float64(key.Rect.Y) - 52) / 193
	return x, y
}

func sustain(elapsed, duration float64) float64 { return max(0, 1-elapsed/duration) }
func fraction(v float64) float64                { return v - math.Floor(v) }
func wave(phase float64) float64                { return (1 + math.Cos(phase*2*math.Pi)) / 2 }

func dim(c color.NRGBA, level float64) color.NRGBA {
	level = max(0, min(1, level))
	return color.NRGBA{R: uint8(float64(c.R) * level), G: uint8(float64(c.G) * level), B: uint8(float64(c.B) * level), A: 255}
}

func rainbow(hue float64) color.NRGBA {
	h := fraction(hue) * 6
	channel := func(shift float64) uint8 {
		v := math.Mod(h+shift, 6)
		return uint8(255 * max(0, min(1, math.Abs(v-3)-1)))
	}
	return color.NRGBA{R: channel(0), G: channel(4), B: channel(2), A: 255}
}

type lightingPalette struct {
	name   string
	stops  [3]color.NRGBA
	radial bool
}

var lightingPalettes = []lightingPalette{
	{"Aurora boreal", [3]color.NRGBA{rgb(0x164c96), rgb(0x18b8a0), rgb(0x8570ee)}, false},
	{"Cobre y azul", [3]color.NRGBA{rgb(0xe08032), rgb(0xf2c18b), rgb(0x235e90)}, false},
	{"Océano profundo", [3]color.NRGBA{rgb(0x08304c), rgb(0x1983a8), rgb(0x7be6e2)}, false},
	{"Bosque nocturno", [3]color.NRGBA{rgb(0x12402e), rgb(0x279d69), rgb(0xc1c965)}, true},
	{"Nebulosa", [3]color.NRGBA{rgb(0x272d7d), rgb(0x9169d0), rgb(0xe590ac)}, true},
	{"Atardecer", [3]color.NRGBA{rgb(0x613eae), rgb(0xd65775), rgb(0xffb365)}, false},
	{"Glaciar", [3]color.NRGBA{rgb(0x1d58a3), rgb(0x83caed), rgb(0xc9e8ff)}, false},
	{"Ámbar cinematográfico", [3]color.NRGBA{rgb(0x573324), rgb(0xda8b3b), rgb(0xffdb9a)}, true},
}

func applyPalette(colors map[uint8]color.NRGBA, keys []keylayout.Key, palette lightingPalette) {
	for _, key := range keys {
		x, y := keyPosition(key)
		t := x
		if palette.radial {
			t = math.Hypot((x-.5)*1.4, (y-.5)*.6)
		}
		t = max(0, min(1, t))
		segment := min(int(t*2), 1)
		colors[key.LightIndex] = mix(palette.stops[segment], palette.stops[segment+1], int((t*2-float64(segment))*255), 255)
	}
}
