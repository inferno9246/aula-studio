package main

import (
	"context"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/inferno9246/aula-studio/internal/effects"
	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

func TestReceiverAlternativeUsesVisibleMotionAndRespectsProject(t *testing.T) {
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	doc := effectPreset("Visor turquesa", keys)
	cfg, ok := receiverAlternative(doc)
	if !ok || cfg.Mode != aula.ModeShuttle || cfg.Colorful || cfg.G != 220 {
		t.Fatalf("invalid native choice %+v", cfg)
	}
	doc.Layers[0].All = false
	doc.Layers[0].Keys = []uint8{aula.KeyW}
	doc.Layers = append(doc.Layers, effects.NewLayer(effects.Wave))
	if alt, ok := receiverAlternative(doc); !ok || alt.Mode != aula.ModeRolling {
		t.Fatal("missing full board alternative")
	}
	doc.Layers[1].Visible = false
	if alt, ok := receiverAlternative(doc); !ok || alt.Mode != aula.ModeShuttle || doc.Layers[0].All || len(doc.Layers[0].Keys) != 1 {
		t.Fatal("changed the key mask or ignored visibility")
	}
	doc.Layers = []effects.Layer{effects.NewLayer(effects.Timeline)}
	if _, ok := receiverAlternative(doc); ok {
		t.Fatal("timeline replacement")
	}
}

func TestEveryLibraryTemplateHasReceiverPlayback(t *testing.T) {
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	var firmware, bandOnly, static int
	for _, tpl := range effectTemplates {
		doc := effectPreset(tpl.name, keys)
		if err := doc.Validate(keys); err != nil {
			t.Fatalf("%s: %v", tpl.name, err)
		}
		if !doc.Animated() {
			static++
			continue
		}
		if _, ok := receiverAlternative(doc); ok {
			firmware++
		} else {
			bandOnly++
		}
	}
	t.Logf("Firmware: %d. Bandas sin variante nativa: %d. Fijos: %d.", firmware, bandOnly, static)
	if firmware != len(effectTemplates) || bandOnly != 0 {
		t.Fatal("each bundled effect should offer an alternative without music bands")
	}
}

func TestLibrarySavesExactlyTheSelectedNativeCenterWave(t *testing.T) {
	t.Run("2.4 GHz", func(t *testing.T) {
		checkCenterWave(t, aula.Connections{Wireless: true})
	})
	t.Run("USB", func(t *testing.T) {
		checkCenterWave(t, aula.Connections{Wired: true})
	})
}

func checkCenterWave(t *testing.T, connection aula.Connections) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := test.NewApp()
	defer app.Quit()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	w := app.NewWindow("Centro")
	dev := autoTestDevice{customTestDevice: customTestDevice{recordedLighting: recordedLighting{ctx: ctx}}, native: make(chan aula.LightingConfig, 1)}
	s := newLightingStudio(ctx, w, keys, dev)
	w.SetContent(s.content())
	w.Resize(fyne.NewSize(1220, 760))
	s.connected = connection
	s.updateConnection()
	s.openEffectsLibrary()
	overlay := w.Canvas().Overlays().Top()
	for _, obj := range test.LaidOutObjects(overlay) {
		if check, ok := obj.(*widget.Check); ok && check.Text == "Usar animación del teclado" {
			check.SetChecked(true)
		}
	}
	var play *widget.Button
	var choice *widget.Select
	for _, obj := range test.LaidOutObjects(overlay) {
		switch item := obj.(type) {
		case *widget.Select:
			if item.Visible() && slices.Contains(item.Options, effectNames[aula.ModeOutward]) {
				choice = item
			}
		case *widget.Button:
			if item.Visible() && item.Text == "Guardar efecto en el Aula" {
				play = item
			}
		}
	}
	if play == nil || choice == nil {
		t.Fatal("missing native effect controls")
	}
	choice.SetSelected(effectNames[aula.ModeOutward])
	expected := aula.DefaultLightingConfig()
	expected.Mode = aula.ModeOutward
	firstFrame := effectPreview(keys, expected, 0, keylayout.Key{}, 0)
	var central bool
	for _, obj := range test.LaidOutObjects(overlay) {
		if button, ok := obj.(*widget.Button); ok && button.Text == "Guardar fotograma en el Aula" && button.Visible() {
			t.Fatal("static frame action visible during native playback")
		}
		if board, ok := obj.(*keyboardPreview); ok && board.colors == firstFrame {
			central = true
		}
	}
	if !central {
		t.Fatal("the preview must start with the recorded center wave")
	}
	select {
	case <-dev.native:
		t.Fatal("preview sent a command")
	default:
	}
	test.Tap(play)
	select {
	case cfg := <-dev.native:
		if cfg != expected {
			t.Fatal(cfg)
		}
	case <-time.After(time.Second):
		t.Fatal("no native command")
	}
	for deadline := time.Now().Add(time.Second); s.busy && time.Now().Before(deadline); {
		time.Sleep(time.Millisecond)
	}
	if s.busy || s.custom != nil || s.effectConfig() != expected {
		t.Fatal("incorrect inspector state or stream left running")
	}
	restored := newLightingStudio(ctx, w, keys, dev)
	if restored.effectConfig() != expected {
		t.Fatal("reopening Studio lost the hardware selection")
	}
}
