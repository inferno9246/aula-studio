package effects

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/inferno9246/aula-studio/internal/keylayout"
)

// Keylux v0.5.2 F75 firmware LED order. Slots after 89 are unused.
// Source: SibteProf/keylux, crates/aula-protocol/src/f75/keymap.rs (MIT/Apache-2.0).
const keyluxSlots = 126

var f75IDs = strings.Fields(`ESC GRAVE TAB CAPSLOCK LSHIFT LCTRL -
1 Q A Z LWIN F1 2 W S X LALT F2 3 E D C - F3 4 R F V -
F4 5 T G B SPACE F5 6 Y H N - F6 7 U J M - F7 8 I K COMMA FN
F8 9 O L DOT RCTRL F9 0 P SEMICOLON SLASH - F10 MINUS LBRACKET QUOTE RSHIFT -
F11 EQUALS RBRACKET - - LEFT F12 BACKSPACE BACKSLASH ENTER UP DOWN - DELETE PAGEUP PAGEDOWN END RIGHT`)

func f75Mapping(keys []keylayout.Key) map[int]uint8 {
	byID := make(map[string]uint8, len(keys))
	for _, key := range keys {
		byID[key.ID] = key.LightIndex
	}
	mapping := make(map[int]uint8)
	for i, id := range f75IDs {
		if index, ok := byID[id]; ok {
			mapping[i] = index
		}
	}
	return mapping
}

type klxFrame struct {
	Time   float64  `json:"t"`
	Colors []string `json:"colors"`
	Ease   string   `json:"ease,omitempty"`
}
type klxContent struct {
	Type        string     `json:"type,omitempty"`
	Name        string     `json:"name,omitempty"`
	Device      string     `json:"device,omitempty"`
	LEDs        int        `json:"leds,omitempty"`
	Duration    float64    `json:"duration,omitempty"`
	Loops       *bool      `json:"loops,omitempty"`
	Interpolate *bool      `json:"interpolate,omitempty"`
	Frames      []klxFrame `json:"keyframes,omitempty"`
	Kind        string     `json:"kind,omitempty"`
	ColorA      string     `json:"color_a,omitempty"`
	ColorB      string     `json:"color_b,omitempty"`
	Direction   string     `json:"direction,omitempty"`
	Width       float64    `json:"width,omitempty"`
	Cycles      float64    `json:"cycles,omitempty"`
}
type klxLayer struct {
	Name    string     `json:"name"`
	Content klxContent `json:"content"`
	Blend   string     `json:"blend"`
	Opacity *float64   `json:"opacity,omitempty"`
	Enabled *bool      `json:"enabled,omitempty"`
	Keys    *[]int     `json:"keys,omitempty"`
}
type klxComposition struct {
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	LEDs        int        `json:"leds"`
	Duration    float64    `json:"duration"`
	Loops       *bool      `json:"loops,omitempty"`
	Layers      []klxLayer `json:"layers"`
}

func klxColor(value string) (RGB, error) {
	var color RGB
	if len(value) != 7 || value[0] != '#' {
		return color, fmt.Errorf("color KLX inválido %q", value)
	}
	_, err := hex.Decode(color[:], []byte(value[1:]))
	return color, err
}

// ImportKeylux adapts shared F75 keys by name, including sparse LED slots.
// Unmapped F108 keys remain unselected. Fast or discontinuous keyframes are
// sampled at a conservative cadence and interpolated smoothly.
func ImportKeylux(data []byte, keys []keylayout.Key) (Composition, error) {
	var src klxComposition
	if err := json.Unmarshal(data, &src); err != nil {
		return Composition{}, err
	}
	if len(src.Layers) == 0 {
		var anim klxContent
		if err := json.Unmarshal(data, &anim); err != nil {
			return Composition{}, err
		}
		if len(anim.Frames) == 0 {
			return Composition{}, fmt.Errorf("archivo KLX sin capas ni fotogramas")
		}
		anim.Type = "keyframes"
		src.Layers = []klxLayer{{Name: anim.Name, Content: anim, Blend: "normal"}}
	}
	if src.LEDs != keyluxSlots && src.LEDs != len(f75IDs) {
		return Composition{}, fmt.Errorf("KLX de %d ranuras: se admite la distribución AULA F75 (126 o 90 ranuras)", src.LEDs)
	}
	if src.Duration < 2 || src.Duration > 30 || (src.Loops != nil && !*src.Loops) || len(src.Layers) > MaxLayers {
		return Composition{}, fmt.Errorf("KLX requiere un bucle de 2–30 s y hasta %d capas", MaxLayers)
	}
	mapping := f75Mapping(keys)
	doc := Composition{Version: Version, Name: src.Name, Duration: src.Duration}
	for _, item := range src.Layers {
		l := NewLayer(Timeline)
		l.Name = item.Name
		l.All = false
		if item.Blend == "" {
			l.Blend = "add"
		} else {
			l.Blend = item.Blend
		}
		if item.Enabled != nil {
			l.Visible = *item.Enabled
		}
		if item.Opacity != nil {
			l.Opacity = *item.Opacity
		}
		for slot, index := range mapping {
			if item.Keys == nil || slices.Contains(*item.Keys, slot) {
				l.Keys = append(l.Keys, index)
			}
		}
		slices.Sort(l.Keys)
		content := item.Content
		switch content.Type {
		case "generator":
			kind, ok := map[string]Kind{"sweep": Sweep, "wave": Wave, "gradient-scroll": GradientScroll, "ripple": Ripple, "rainbow": Spectrum}[content.Kind]
			if !ok {
				return Composition{}, fmt.Errorf("generador KLX desconocido: %s", content.Kind)
			}
			l.Kind, l.Frames = kind, nil
			var err error
			l.Primary, err = klxColor(content.ColorA)
			if err != nil {
				return Composition{}, err
			}
			l.Secondary, err = klxColor(content.ColorB)
			if err != nil {
				return Composition{}, err
			}
			l.Direction = map[string]string{"left-to-right": "right", "right-to-left": "left", "top-to-bottom": "down", "bottom-to-top": "up"}[content.Direction]
			l.Width = max(.18, min(1, content.Width))
			l.Speed = max(.1, min(.8, content.Cycles/src.Duration))
		case "keyframes":
			if content.Device != "" && content.Device != "aula-f75" {
				return Composition{}, fmt.Errorf("dispositivo KLX no compatible: %s", content.Device)
			}
			if content.LEDs == 0 {
				content.LEDs = src.LEDs
			}
			if content.LEDs != src.LEDs || len(content.Frames) == 0 || len(content.Frames) > 2000 {
				return Composition{}, fmt.Errorf("fotogramas KLX inválidos")
			}
			if content.Duration == 0 {
				content.Duration = src.Duration
			}
			if content.Duration <= 0 || content.Duration > 30 {
				return Composition{}, fmt.Errorf("duración de capa KLX inválida")
			}
			frames := make([]Keyframe, 0, len(content.Frames))
			for _, frame := range content.Frames {
				if frame.Time < 0 || frame.Time > content.Duration || len(frame.Colors) != content.LEDs {
					return Composition{}, fmt.Errorf("fotograma KLX fuera de rango")
				}
				f := Keyframe{At: frame.Time, Colors: make(map[uint8]RGB), Ease: map[string]string{"ease-in": "ease-in", "ease-out": "ease-out", "ease-in-out": "smooth"}[frame.Ease]}
				for i, value := range frame.Colors {
					c, err := klxColor(value)
					if err != nil {
						return Composition{}, err
					}
					if index, ok := mapping[i]; ok {
						f.Colors[index] = c
					}
				}
				frames = append(frames, f)
			}
			slices.SortFunc(frames, func(a, b Keyframe) int {
				if a.At < b.At {
					return -1
				}
				if a.At > b.At {
					return 1
				}
				return 0
			})
			// Keep the original authored keyframes when the timing fits our editor.
			l.Frames = frames
			candidate := Composition{Version: Version, Name: src.Name, Duration: src.Duration, Layers: []Layer{l}}
			if content.Duration == src.Duration && (content.Loops == nil || *content.Loops) && (content.Interpolate == nil || *content.Interpolate) && candidate.Validate(keys) == nil {
				doc.Layers = append(doc.Layers, l)
				continue
			}
			// A final frame at duration is a loop boundary. The conservative sampler
			// below ensures the resulting animation always has legal frame spacing.
			count := min(100, max(1, int(math.Floor(src.Duration*4+1e-8))))
			if len(frames) == 1 {
				count = 1
			}
			l.Frames = make([]Keyframe, count)
			for i := range l.Frames {
				at := float64(i) * src.Duration / float64(count)
				colors := make(map[uint8]RGB, len(l.Keys))
				for _, index := range l.Keys {
					colors[index] = timelineColor(frames, index, at, content.Duration)
				}
				l.Frames[i] = Keyframe{At: at, Colors: colors}
			}
		default:
			return Composition{}, fmt.Errorf("tipo de capa KLX no compatible: %s", content.Type)
		}
		doc.Layers = append(doc.Layers, l)
	}
	return doc, doc.Validate(keys)
}

// ExportKeylux renders the visible composition into portable F75 keyframes.
// Reactive layers need live input and must remain in the native format.
func ExportKeylux(doc Composition, keys []keylayout.Key) ([]byte, error) {
	if err := doc.Validate(keys); err != nil {
		return nil, err
	}
	for _, layer := range doc.Layers {
		if layer.Visible && layer.Kind.Reactive() {
			return nil, fmt.Errorf("los efectos interactivos requieren el formato JSON de F108")
		}
	}
	mapping := f75Mapping(keys)
	count := 1
	if doc.Animated() {
		count = min(100, max(2, int(math.Floor(doc.Duration*4))))
	}
	frames := make([]klxFrame, count)
	for i := range frames {
		at := float64(i) * doc.Duration / float64(count)
		frame := Render(doc, keys, at, nil)
		colors := make([]string, keyluxSlots)
		for slot := range colors {
			colors[slot] = "#000000"
		}
		for slot, index := range mapping {
			value := frame[index]
			colors[slot] = "#" + hex.EncodeToString(value[:])
		}
		frames[i] = klxFrame{Time: at, Colors: colors}
	}
	return json.MarshalIndent(klxComposition{Name: doc.Name, Description: "F108 Pro: composición renderizada, adaptada al AULA F75", LEDs: keyluxSlots, Duration: doc.Duration, Layers: []klxLayer{{Name: doc.Name, Blend: "normal", Content: klxContent{Type: "keyframes", Name: doc.Name, Device: "aula-f75", LEDs: keyluxSlots, Duration: doc.Duration, Frames: frames}}}}, "", "  ")
}
