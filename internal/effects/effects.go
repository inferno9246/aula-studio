// Package effects renders editable, layered RGB compositions independently of USB.
package effects

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

const Version = 1
const MaxLayers = 24
const ReactiveDuration = 3.0
const MaxReactiveDuration = 6.0

type RGB [3]uint8

type Kind string

const (
	Solid          Kind = "solid"
	Gradient       Kind = "gradient"
	Wave           Kind = "wave"
	Aurora         Kind = "aurora"
	Halo           Kind = "halo"
	Trail          Kind = "trail"
	Timeline       Kind = "timeline"
	Breathe        Kind = "breathe"
	Sweep          Kind = "sweep"
	Spectrum       Kind = "spectrum"
	Spiral         Kind = "spiral"
	Ripple         Kind = "ripple"
	Rain           Kind = "rain"
	GradientScroll Kind = "gradient-scroll"
	ColorShift     Kind = "color-shift"
	Reactive       Kind = "reactive"
	ReactiveRipple Kind = "reactive-ripple"
	Fire           Kind = "fire"
	Ocean          Kind = "ocean"
	Stars          Kind = "stars"
	Comet          Kind = "comet"
	Vortex         Kind = "vortex"
	CrossWave      Kind = "cross-wave"
	Mist           Kind = "mist"
	Orbit          Kind = "orbit"
)

var Kinds = []Kind{Solid, Gradient, Wave, Aurora, Breathe, Sweep, Spectrum, Spiral, Ripple, Rain, GradientScroll, ColorShift, Halo, Trail, Reactive, ReactiveRipple, Fire, Ocean, Stars, Comet, Vortex, CrossWave, Mist, Orbit, Timeline}

func (k Kind) Label() string {
	switch k {
	case Fire:
		return "Llamas suaves"
	case Ocean:
		return "Oleaje"
	case Stars:
		return "Constelación"
	case Comet:
		return "Cometa oscilante"
	case Vortex:
		return "Vórtice bicolor"
	case CrossWave:
		return "Ondas cruzadas"
	case Mist:
		return "Niebla cromática"
	case Orbit:
		return "Órbita luminosa"
	case Solid:
		return "Color fijo"
	case Gradient:
		return "Degradado"
	case Wave:
		return "Onda suave"
	case Aurora:
		return "Aurora"
	case Halo:
		return "Halo al pulsar"
	case Trail:
		return "Estela al pulsar"
	case Timeline:
		return "Fotogramas clave"
	case Breathe:
		return "Respiración suave"
	case Sweep:
		return "Barrido luminoso"
	case Spectrum:
		return "Onda espectral"
	case Spiral:
		return "Espiral cromática"
	case Ripple:
		return "Anillos expansivos"
	case Rain:
		return "Lluvia suave"
	case GradientScroll:
		return "Degradado móvil"
	case ColorShift:
		return "Transición cromática"
	case Reactive:
		return "Luz al pulsar"
	case ReactiveRipple:
		return "Ondas al pulsar"
	}
	return string(k)
}

func (k Kind) Reactive() bool { return k == Halo || k == Trail || k == Reactive || k == ReactiveRipple }
func (k Kind) Motion() bool   { return k != Solid && k != Gradient && k != Timeline }
func (k Kind) UsesDirection() bool {
	return slices.Contains([]Kind{Gradient, Wave, Sweep, Spectrum, Rain, GradientScroll, Trail, Aurora, Comet, CrossWave, Ocean}, k)
}
func (k Kind) UsesWidth() bool {
	return slices.Contains([]Kind{Wave, Sweep, Ripple, Rain, Halo, Trail, ReactiveRipple, Comet, Orbit, CrossWave}, k)
}
func (k Kind) UsesDensity() bool {
	return slices.Contains([]Kind{Wave, Spectrum, Spiral, Ripple, Rain, GradientScroll, Stars, Fire, Ocean, Vortex, Mist}, k)
}
func (k Kind) UsesColors() bool { return k != Spectrum && k != Spiral && k != Timeline }

// Transparent procedural layers use their animated intensity as opacity.
func (k Kind) SupportsBackground() bool {
	return k != Solid && k != Gradient && k != Spectrum && !k.Reactive()
}

const ColorRainbow = "rainbow"
const ColorPalette = "palette"

var Directions = []string{"right", "left", "down", "up", "diagonal", "diagonal-reverse"}
var BlendModes = []string{"normal", "add", "screen", "multiply", "max"}
var Easings = []string{"linear", "smooth", "ease-in", "ease-out"}

type Keyframe struct {
	At     float64           `json:"at"`
	Colors map[uint8]RGB     `json:"colors"`
	Ease   string            `json:"ease,omitempty"`
	Alpha  map[uint8]float64 `json:"alpha,omitempty"`
}

type Layer struct {
	Name         string     `json:"name"`
	Kind         Kind       `json:"kind"`
	Visible      bool       `json:"visible"`
	All          bool       `json:"all"`
	Keys         []uint8    `json:"keys,omitempty"`
	Primary      RGB        `json:"primary"`
	Secondary    RGB        `json:"secondary"`
	ColorMode    string     `json:"color_mode,omitempty"`
	Palette      []RGB      `json:"palette,omitempty"`
	NoBackground bool       `json:"no_background,omitempty"`
	Speed        float64    `json:"speed"` // cycles/second; reactive layers use duration instead
	Opacity      float64    `json:"opacity"`
	Blend        string     `json:"blend"`
	Direction    string     `json:"direction,omitempty"`
	Width        float64    `json:"width,omitempty"`
	Density      float64    `json:"density,omitempty"`
	Fade         float64    `json:"fade,omitempty"`
	Frames       []Keyframe `json:"frames,omitempty"`
}

type Composition struct {
	Version  int     `json:"version"`
	Name     string  `json:"name"`
	Duration float64 `json:"duration"`
	Layers   []Layer `json:"layers"`
}

type Frame [256]RGB

func NewLayer(kind Kind) Layer {
	layer := Layer{Name: kind.Label(), Kind: kind, Visible: true, All: true, Primary: RGB{32, 155, 224}, Secondary: RGB{127, 72, 213}, Speed: .25, Opacity: 1, Blend: "normal"}
	if kind == Rain {
		layer.Direction = "down"
	}
	if kind == Timeline {
		layer.Frames = []Keyframe{{At: 0, Colors: map[uint8]RGB{}}}
	}
	return layer
}

func New(name string) Composition {
	return Composition{Version: Version, Name: name, Duration: 8, Layers: []Layer{NewLayer(Aurora)}}
}

func (c Composition) Clone() Composition {
	c.Layers = slices.Clone(c.Layers)
	for i := range c.Layers {
		layer := &c.Layers[i]
		layer.Keys = slices.Clone(layer.Keys)
		layer.Palette = slices.Clone(layer.Palette)
		layer.Frames = slices.Clone(layer.Frames)
		for j := range layer.Frames {
			colors := make(map[uint8]RGB, len(layer.Frames[j].Colors))
			for index, value := range layer.Frames[j].Colors {
				colors[index] = value
			}
			layer.Frames[j].Colors = colors
			layer.Frames[j].Alpha = maps.Clone(layer.Frames[j].Alpha)
		}
	}
	return c
}

func (c Composition) Validate(keys []keylayout.Key) error {
	if c.Version != Version {
		return fmt.Errorf("versión de efecto no compatible: %d", c.Version)
	}
	if len(strings.TrimSpace(c.Name)) == 0 || len([]rune(c.Name)) > 64 {
		return fmt.Errorf("el nombre debe tener entre 1 y 64 caracteres")
	}
	if math.IsNaN(c.Duration) || c.Duration < 2 || c.Duration > 30 {
		return fmt.Errorf("la duración debe estar entre 2 y 30 segundos")
	}
	if len(c.Layers) == 0 || len(c.Layers) > MaxLayers {
		return fmt.Errorf("se requieren de 1 a %d capas", MaxLayers)
	}
	known := make(map[uint8]bool, len(keys))
	for _, key := range keys {
		known[key.LightIndex] = true
	}
	for i, l := range c.Layers {
		if !slices.Contains(Kinds, l.Kind) || len(strings.TrimSpace(l.Name)) == 0 || len([]rune(l.Name)) > 64 || math.IsNaN(l.Speed) || l.Speed < .1 || l.Speed > .8 || math.IsNaN(l.Opacity) || l.Opacity < 0 || l.Opacity > 1 || !slices.Contains(BlendModes, l.Blend) || (l.Direction != "" && !slices.Contains(Directions, l.Direction)) || !optionalRange(l.Width, .18, 1) || !optionalRange(l.Density, .5, 3) || !optionalRange(l.Fade, .8, MaxReactiveDuration) {
			return fmt.Errorf("capa %d: parámetros inválidos", i+1)
		}
		if (l.ColorMode != "" && l.ColorMode != ColorRainbow && l.ColorMode != ColorPalette) || len(l.Palette) > 8 || (l.ColorMode == ColorPalette && len(l.Palette) < 2) {
			return fmt.Errorf("capa %d: paleta inválida", i+1)
		}
		for _, index := range l.Keys {
			if !known[index] {
				return fmt.Errorf("capa %d: tecla desconocida %d", i+1, index)
			}
		}
		if l.Kind != Timeline {
			continue
		}
		if len(l.Frames) == 0 || len(l.Frames) > 100 {
			return fmt.Errorf("capa %d: se requieren entre 1 y 100 fotogramas", i+1)
		}
		previous := -1.0
		for _, frame := range l.Frames {
			if math.IsNaN(frame.At) || frame.At < 0 || frame.At >= c.Duration || frame.At-previous < .25-1e-8 || (frame.Ease != "" && !slices.Contains(Easings, frame.Ease)) {
				return fmt.Errorf("capa %d: tiempos de fotogramas inválidos", i+1)
			}
			previous = frame.At
			for index, alpha := range frame.Alpha {
				if _, ok := frame.Colors[index]; !known[index] || !ok || math.IsNaN(alpha) || alpha < 0 || alpha > 1 {
					return fmt.Errorf("capa %d: opacidad de fotograma inválida", i+1)
				}
			}
			for index := range frame.Colors {
				if !known[index] {
					return fmt.Errorf("capa %d: tecla de fotograma desconocida %d", i+1, index)
				}
			}
		}
		if len(l.Frames) > 1 && c.Duration-l.Frames[len(l.Frames)-1].At+l.Frames[0].At < .25-1e-8 {
			return fmt.Errorf("capa %d: los fotogramas deben separarse al menos 0,25 s", i+1)
		}
	}
	return nil
}

func optionalRange(value, lower, upper float64) bool {
	return value == 0 || (value >= lower && value <= upper)
}
func (l Layer) DirectionValue() string {
	if l.Direction == "" {
		return "right"
	}
	return l.Direction
}
func (l Layer) WidthValue() float64 {
	if l.Width == 0 {
		return .35
	}
	return l.Width
}
func (l Layer) DensityValue() float64 {
	if l.Density == 0 {
		return 1
	}
	return l.Density
}
func (l Layer) FadeValue() float64 {
	if l.Fade == 0 {
		return ReactiveDuration
	}
	return l.Fade
}

func (l Layer) Contains(index uint8) bool { return l.All || slices.Contains(l.Keys, index) }

func (f Frame) KeyColors(keys []keylayout.Key) []aula.KeyColor {
	result := make([]aula.KeyColor, 0, len(keys))
	for _, key := range keys {
		v := f[key.LightIndex]
		result = append(result, aula.KeyColor{LightIndex: key.LightIndex, R: v[0], G: v[1], B: v[2]})
	}
	return result
}

func (c Composition) Animated() bool {
	for _, l := range c.Layers {
		if l.Visible && l.Opacity > 0 && (l.Kind.Motion() || (l.Kind == Timeline && len(l.Frames) > 1)) {
			return true
		}
	}
	return false
}

// Presses contains the most recent press time of each key in composition seconds.
func Render(c Composition, keys []keylayout.Key, seconds float64, presses map[uint8]float64) Frame {
	var result Frame
	for _, l := range c.Layers {
		if !l.Visible || l.Opacity == 0 {
			continue
		}
		for _, key := range keys {
			if !l.Contains(key.LightIndex) {
				continue
			}
			x, y := position(key)
			value, alpha := layerColor(l, key.LightIndex, x, y, seconds, c.Duration, keys, presses)
			result[key.LightIndex] = blend(result[key.LightIndex], value, l.Opacity*alpha, l.Blend)
		}
	}
	return result
}

func position(key keylayout.Key) (float64, float64) {
	return float64(key.Rect.X+key.Rect.W/2) / 800, float64(key.Rect.Y+key.Rect.H/2-52) / 200
}
func clamp(v float64) float64 { return max(0, min(1, v)) }
func wave(v float64) float64  { return .5 + .5*math.Cos(v*2*math.Pi) }
func lerp(a, b RGB, t float64) RGB {
	t = clamp(t)
	var c RGB
	for i := range c {
		c[i] = uint8(math.Round(float64(a[i])*(1-t) + float64(b[i])*t))
	}
	return c
}
func blend(base, top RGB, alpha float64, mode string) RGB {
	if mode == "normal" {
		return lerp(base, top, alpha)
	}
	var out RGB
	for i := range out {
		a, b := float64(base[i]), float64(top[i])
		weight := clamp(alpha)
		if mode == "add" {
			out[i] = uint8(min(255, int(a)+int(math.Round(b*weight))))
			continue
		}
		combined := b
		switch mode {
		case "screen":
			combined = 255 - (255-a)*(255-b)/255
		case "multiply":
			combined = a * b / 255
		case "max":
			combined = max(a, b)
		}
		out[i] = uint8(math.Round(a*(1-weight) + combined*weight))
	}
	return out
}

func smooth(v float64) float64   { v = clamp(v); return v * v * (3 - 2*v) }
func fraction(v float64) float64 { return v - math.Floor(v) }
func along(x, y float64, direction string) float64 {
	switch direction {
	case "left":
		return 1 - x
	case "down":
		return y
	case "up":
		return 1 - y
	case "diagonal":
		return (x + y) / 2
	case "diagonal-reverse":
		return 1 - (x+y)/2
	default:
		return x
	}
}
func rainbow(h float64) RGB {
	h = fraction(h) * 6
	channel := func(shift float64) uint8 {
		n := math.Mod(h+shift, 6)
		return uint8(math.Round(255 * (.13 + .75*clamp(math.Abs(n-3)-1))))
	}
	return RGB{channel(0), channel(4), channel(2)}
}

// paletteColor interpolates continuously around a cyclic palette.
func paletteColor(l Layer, hue float64) RGB {
	if l.ColorMode != ColorPalette || len(l.Palette) < 2 {
		return rainbow(hue)
	}
	position := fraction(hue) * float64(len(l.Palette))
	index := int(position)
	return lerp(l.Palette[index], l.Palette[(index+1)%len(l.Palette)], fraction(position))
}
func pulse(position, phase, width float64) float64 {
	d := math.Abs(fraction(position-phase+.5) - .5)
	return 1 - smooth(d/max(.09, width*.6))
}

func tone(l Layer, amount float64) (RGB, float64) {
	if l.NoBackground {
		return l.Primary, clamp(amount)
	}
	return lerp(l.Secondary, l.Primary, amount), 1
}

// SampleLayer exposes the uncomposited color and alpha for editable baking.
func SampleLayer(l Layer, key keylayout.Key, seconds, duration float64, keys []keylayout.Key) (RGB, float64) {
	x, y := position(key)
	return layerColor(l, key.LightIndex, x, y, seconds, duration, keys, nil)
}

func layerColor(l Layer, index uint8, x, y, seconds, duration float64, keys []keylayout.Key, presses map[uint8]float64) (RGB, float64) {
	phase := seconds * l.Speed
	axis := along(x, y, l.DirectionValue())
	width, density := l.WidthValue(), l.DensityValue()
	if l.ColorMode != "" && l.Kind != Timeline {
		if l.Kind == Solid || l.Kind == Gradient {
			return paletteColor(l, axis), 1
		}
		l.Primary = paletteColor(l, axis*density+y*.15-phase*.4)
	}
	switch l.Kind {
	case Gradient:
		return lerp(l.Primary, l.Secondary, axis), 1
	case Wave:
		a := wave(axis*density - phase)
		if l.Width != 0 {
			a = math.Pow(a, 1/max(.45, width*2.7))
		}
		return tone(l, 1-a)
	case Aurora:
		return tone(l, 1-wave(axis*.8+y*.28+wave(y*.4+phase*.3)*.22-phase))
	case Breathe:
		return tone(l, .24+.76*wave(phase))
	case ColorShift:
		return tone(l, 1-wave(phase))
	case Sweep:
		return tone(l, pulse(axis, phase, width))
	case Spectrum:
		return paletteColor(l, axis*density-phase), 1
	case GradientScroll:
		return tone(l, 1-smooth(1-math.Abs(2*fraction(axis*density+phase)-1)))
	case Spiral:
		angle := math.Atan2((y-.5)*.42, x-.5) / (2 * math.Pi)
		value := .4 + .6*wave(angle*density-phase+math.Hypot(x-.5, (y-.5)*.42))
		if l.NoBackground {
			return paletteColor(l, angle+phase*.45), value
		}
		return lerp(RGB{}, paletteColor(l, angle+phase*.45), value), 1
	case Ripple:
		d := math.Hypot((x-.5)*1.4, (y-.5)*.7)
		return tone(l, pulse(d*density, phase, width))
	case Rain:
		column := math.Floor(x * 22)
		seed := fraction(column * .61803398875)
		return tone(l, pulse(axis*density, phase+seed, width))
	case Fire:
		height := .55 + .33*wave(x*3*density-phase*.7) + .12*wave(x*7*density+phase*.4)
		return tone(l, smooth((height-(1-y)+.25)*1.6))
	case Ocean:
		swell := .55*wave(axis*density-phase) + .45*wave(y*.7+axis*.5+phase*.6)
		return tone(l, smooth(swell))
	case Stars:
		seed := fraction(float64(index) * .61803398875)
		return tone(l, math.Pow(wave(phase*(.65+.35*seed)+seed), 1.5+density*.8))
	case Comet:
		center := wave(phase)
		return tone(l, 1-smooth(math.Abs(axis-center)/width))
	case Vortex:
		dx, dy := x-.5, (y-.5)*.5
		angle := math.Atan2(dy, dx) / (2 * math.Pi)
		return tone(l, wave(angle*2+math.Hypot(dx, dy)*density*2-phase))
	case CrossWave:
		return tone(l, math.Pow(wave(axis*1.3-phase)*wave(y*.8+phase*.7), 1/max(.5, width*2)))
	case Mist:
		return tone(l, .5*wave(x*density+wave(y*.45+phase*.16)*.5-phase*.4)+.5*wave(y*density*.5+phase*.25+x*.5))
	case Orbit:
		cx, cy := .5+.38*math.Cos(phase*2*math.Pi), .5+.32*math.Sin(phase*2*math.Pi)
		return tone(l, 1-smooth(math.Hypot(x-cx, (y-cy)*.6)/width))
	case Halo, Trail, Reactive, ReactiveRipple:
		strength := 0.0
		fadeDuration := l.FadeValue()
		for _, pressed := range keys {
			at, ok := presses[pressed.LightIndex]
			if !ok {
				continue
			}
			age := seconds - at
			if age < 0 || age > fadeDuration {
				continue
			}
			px, py := position(pressed)
			dx, dy := x-px, (y-py)*.42
			distance := math.Hypot(dx, dy)
			reach := (.12 + age*l.Speed*.18) * (width / .35)
			if l.Kind == Trail {
				distance = math.Abs(along(x, y, l.DirectionValue())-along(px, py, l.DirectionValue())-age*l.Speed*.5) + math.Abs(dy)*1.6
			}
			if l.Kind == ReactiveRipple {
				distance = math.Abs(distance - age*l.Speed*.48)
				reach = .07 + width*.22
			}
			if l.Kind == Reactive && pressed.LightIndex != index {
				continue
			}
			fade := smooth(min(1, age/.13)) * (1 - smooth(max(0, age-.23)/max(.2, fadeDuration-.23)))
			strength = max(strength, (1-smooth(distance/max(.05, reach)))*fade)
		}
		return lerp(l.Primary, l.Secondary, 1-strength), strength
	case Timeline:
		return timelineSample(l.Frames, index, seconds, duration, l.NoBackground)
	default:
		return l.Primary, 1
	}
}

func timelineColor(frames []Keyframe, index uint8, seconds, duration float64) RGB {
	value, _ := timelineSample(frames, index, seconds, duration, false)
	return value
}
func timelineSample(frames []Keyframe, index uint8, seconds, duration float64, transparent bool) (RGB, float64) {
	sample := func(frame Keyframe) (RGB, float64) {
		value, present := frame.Colors[index]
		if !transparent {
			return value, 1
		}
		if !present {
			return RGB{}, 0
		}
		if alpha, ok := frame.Alpha[index]; ok {
			return value, alpha
		}
		return value, 1
	}
	if len(frames) == 0 || duration <= 0 {
		return RGB{}, 0
	}
	if len(frames) == 1 {
		return sample(frames[0])
	}
	t := math.Mod(max(0, seconds), duration)
	for i := range frames {
		a, b := frames[i], frames[(i+1)%len(frames)]
		start, end := a.At, b.At
		if i == len(frames)-1 {
			end += duration
			if t < start {
				t += duration
			}
		}
		if t >= start && t <= end && end > start {
			progress := (t - start) / (end - start)
			switch a.Ease {
			case "smooth":
				progress = smooth(progress)
			case "ease-in":
				progress *= progress
			case "ease-out":
				progress = 1 - (1-progress)*(1-progress)
			}
			av, aa := sample(a)
			bv, ba := sample(b)
			alpha := aa*(1-progress) + ba*progress
			if alpha == 0 {
				return RGB{}, 0
			}
			return lerp(av, bv, ba*progress/alpha), alpha
		}
	}
	return sample(frames[0])
}
