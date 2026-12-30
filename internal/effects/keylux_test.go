package effects

import (
	"encoding/json"
	"github.com/inferno9246/aula-studio/internal/keylayout"
	"testing"
)

func TestKeyluxSharedKeysRoundTrip(t *testing.T) {
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	if len(f75IDs) != 90 || f75IDs[14] != "W" || f75IDs[87] != "PAGEDOWN" {
		t.Fatalf("unexpected F75 mapping: %v", f75IDs)
	}
	doc := New("Compartir")
	base := NewLayer(Solid)
	base.Primary = RGB{5, 40, 200}
	doc.Layers = []Layer{base}
	data, err := ExportKeylux(doc, keys)
	if err != nil {
		t.Fatal(err)
	}
	var out klxComposition
	if err = json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if got := out.Layers[0].Content.Frames[0].Colors[14]; got != "#0528c8" {
		t.Fatalf("W encoded as %s", got)
	}
	imported, err := ImportKeylux(data, keys)
	if err != nil {
		t.Fatal(err)
	}
	f := Render(imported, keys, 0, nil)
	for _, key := range keys {
		if key.ID == "W" && f[key.LightIndex] != base.Primary {
			t.Fatal("W was mis-mapped")
		}
		if key.ID == "KP_7" && f[key.LightIndex] != (RGB{}) {
			t.Fatal("numpad must not be mapped from F75")
		}
	}
}

func TestTransparentLayerPreservesUnderlyingColorsAndBakedAlpha(t *testing.T) {
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	key := keys[0]
	base := NewLayer(Solid)
	base.Primary = RGB{20, 40, 100}
	top := NewLayer(Timeline)
	top.NoBackground = true
	top.Frames = []Keyframe{{At: 0, Colors: map[uint8]RGB{}}, {At: 2, Colors: map[uint8]RGB{key.LightIndex: {200, 0, 0}}}}
	doc := Composition{Version: Version, Name: "Transparente", Duration: 4, Layers: []Layer{base, top}}
	if err := doc.Validate(keys); err != nil {
		t.Fatal(err)
	}
	if got := Render(doc, keys, 0, nil)[key.LightIndex]; got != base.Primary {
		t.Fatalf("background changed: %v", got)
	}
	if got := Render(doc, keys, 1, nil)[key.LightIndex]; got != (RGB{110, 20, 50}) {
		t.Fatalf("half alpha: %v", got)
	}
	top.Frames[0].Colors[key.LightIndex] = RGB{}
	doc.Layers[1] = top
	if got := Render(doc, keys, 0, nil)[key.LightIndex]; got != (RGB{}) {
		t.Fatalf("explicit black should remain opaque: %v", got)
	}
}
