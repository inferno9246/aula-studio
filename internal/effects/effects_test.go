package effects

import (
	"testing"

	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

func TestLayeredCompositionAndReactiveHalo(t *testing.T) {
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	doc := New("Game")
	base := NewLayer(Solid)
	base.Primary = RGB{8, 16, 24}
	top := NewLayer(Solid)
	top.All = false
	top.Keys = []uint8{aula.KeyW}
	top.Primary = RGB{80, 100, 120}
	doc.Layers = []Layer{base, top}
	if err := doc.Validate(keys); err != nil {
		t.Fatal(err)
	}
	frame := Render(doc, keys, 0, nil)
	if frame[aula.KeyW] != top.Primary || frame[aula.KeyA] != base.Primary || doc.Animated() {
		t.Fatal("static layers must respect the selected keys")
	}
	halo := NewLayer(Halo)
	halo.Blend = "add"
	doc.Layers = append(doc.Layers, halo)
	idle := Render(doc, keys, 0, nil)
	pressed := Render(doc, keys, .1, map[uint8]float64{aula.KeyW: 0})
	released := Render(doc, keys, ReactiveDuration+.1, map[uint8]float64{aula.KeyW: 0})
	if pressed[aula.KeyW] == idle[aula.KeyW] || released != idle || !doc.Animated() {
		t.Fatal("reactive pulse must illuminate and return to the underlying composition")
	}
	colors := pressed.KeyColors(keys)
	if len(colors) != len(keys) {
		t.Fatal("every physical key must have an output value")
	}
}

func TestTimelineInterpolatesAndCloneDoesNotShareFrames(t *testing.T) {
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	doc := New("Painted")
	doc.Duration = 4
	l := NewLayer(Timeline)
	l.Frames = []Keyframe{{At: 0, Colors: map[uint8]RGB{aula.KeyEsc: {0, 0, 0}}}, {At: 2, Colors: map[uint8]RGB{aula.KeyEsc: {100, 200, 40}}}}
	doc.Layers = []Layer{l}
	if err := doc.Validate(keys); err != nil {
		t.Fatal(err)
	}
	for _, at := range []float64{1, 3, 5} {
		if frame := Render(doc, keys, at, nil); frame[aula.KeyEsc] != (RGB{50, 100, 20}) {
			t.Fatalf("interpolation at %g: %v", at, frame[aula.KeyEsc])
		}
	}
	clone := doc.Clone()
	clone.Layers[0].Frames[1].Colors[aula.KeyEsc] = RGB{255, 0, 0}
	if doc.Layers[0].Frames[1].Colors[aula.KeyEsc] != (RGB{100, 200, 40}) {
		t.Fatal("profile snapshot shares mutable keyframes")
	}
	clone.Layers[0].Frames[1].At = .1
	if clone.Validate(keys) == nil {
		t.Fatal("unsafe short frame interval was accepted")
	}
}

func TestExpandedMotionLayersAndCompatibility(t *testing.T) {
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range Kinds {
		if !kind.Motion() || kind.Reactive() {
			continue
		}
		t.Run(string(kind), func(t *testing.T) {
			doc := New("motion")
			layer := NewLayer(kind)
			doc.Layers = []Layer{layer}
			if err := doc.Validate(keys); err != nil {
				t.Fatal(err)
			}
			if !doc.Animated() || Render(doc, keys, 0, nil) == Render(doc, keys, 1.12, nil) {
				t.Fatal("motion must generate changing frames")
			}
		})
	}
	doc := New("reactive")
	base := NewLayer(Solid)
	base.Primary = RGB{10, 20, 30}
	for _, kind := range []Kind{Reactive, ReactiveRipple, Halo, Trail} {
		layer := NewLayer(kind)
		layer.Fade = 5
		layer.Blend = "screen"
		doc.Layers = []Layer{base, layer}
		idle := Render(doc, keys, 0, nil)
		if idle == Render(doc, keys, .2, map[uint8]float64{aula.KeyW: 0}) {
			t.Fatalf("%s did not react", kind)
		}
		if idle != Render(doc, keys, 5.1, map[uint8]float64{aula.KeyW: 0}) {
			t.Fatalf("%s did not fade", kind)
		}
	}
}

func TestTimelineEaseAndNewBlendModes(t *testing.T) {
	frames := []Keyframe{{At: 0, Colors: map[uint8]RGB{1: {0, 0, 0}}, Ease: "ease-in"}, {At: 2, Colors: map[uint8]RGB{1: {100, 100, 100}}}}
	if got := timelineColor(frames, 1, 1, 4); got != (RGB{25, 25, 25}) {
		t.Fatalf("easing: %v", got)
	}
	if got := blend(RGB{128, 64, 0}, RGB{128, 64, 0}, 1, "screen"); got != (RGB{192, 112, 0}) {
		t.Fatalf("screen: %v", got)
	}
}

func TestMulticolorLayerVariesHueAndSurvivesClone(t *testing.T) {
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	doc := New("Paleta")
	layer := NewLayer(Wave)
	layer.ColorMode = ColorPalette
	layer.Palette = []RGB{{220, 30, 80}, {30, 220, 90}, {30, 80, 230}}
	layer.Secondary = RGB{10, 10, 20}
	doc.Layers = []Layer{layer}
	if err := doc.Validate(keys); err != nil {
		t.Fatal(err)
	}
	first := Render(doc, keys, 0, nil)
	second := Render(doc, keys, 1.2, nil)
	if first == second {
		t.Fatal("multicolor effect did not move")
	}
	var red, green, blue bool
	for _, key := range keys {
		c := first[key.LightIndex]
		red = red || c[0] > c[1] && c[0] > c[2]
		green = green || c[1] > c[0] && c[1] > c[2]
		blue = blue || c[2] > c[0] && c[2] > c[1]
	}
	if !red || !green || !blue {
		t.Fatalf("custom palette did not render all hue families: %v %v %v", red, green, blue)
	}
	copy := doc.Clone()
	copy.Layers[0].Palette[0] = RGB{1, 2, 3}
	if doc.Layers[0].Palette[0] != (RGB{220, 30, 80}) {
		t.Fatal("cloning aliased the palette")
	}
	copy.Layers[0].ColorMode = ColorRainbow
	if Render(copy, keys, 0, nil) == first {
		t.Fatal("rainbow mode did not change color")
	}
}
