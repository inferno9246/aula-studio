package main

import (
	"context"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/inferno9246/aula-studio/internal/effects"
	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

func TestGeneratedMotionBakesIntoEditableFramesWithUndoRedo(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := test.NewApp()
	defer app.Quit()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	window := app.NewWindow("Crear")
	studio := newLightingStudio(ctx, window, keys, recordedLighting{ctx: ctx})
	window.SetContent(studio.content())
	window.Resize(fyne.NewSize(1180, 760))
	var tabs *container.AppTabs
	for _, obj := range test.LaidOutObjects(window.Content()) {
		if item, ok := obj.(*container.AppTabs); ok {
			tabs = item
			break
		}
	}
	if tabs == nil {
		t.Fatal("tabs missing")
	}
	tabs.SelectIndex(1)
	findButton := func(text string) *widget.Button {
		t.Helper()
		for _, obj := range test.LaidOutObjects(tabs.Selected().Content) {
			if b, ok := obj.(*widget.Button); ok && b.Text == text {
				return b
			}
		}
		t.Fatalf("missing %s", text)
		return nil
	}
	for _, obj := range test.LaidOutObjects(tabs.Selected().Content) {
		if selector, ok := obj.(*widget.Select); ok && selector.PlaceHolder == "Cargar plantilla" {
			selector.SetSelected("Visor turquesa")
			break
		}
	}
	test.Tap(findButton("Convertir en fotogramas"))
	test.Tap(findButton("Rellenar"))
	test.Tap(findButton("Deshacer"))
	test.Tap(findButton("Rehacer"))
	test.Tap(findButton("Guardar"))
	var library effectsLibrary
	if err := loadLocal(effectsFile, &library); err != nil || len(library.Effects) != 1 {
		t.Fatalf("saved effect %v: %v", library, err)
	}
	layer := library.Effects[0].Layers[0]
	if layer.Kind != effects.Timeline || len(layer.Frames) < 2 || layer.Frames[0].Colors[aula.KeyW] != (effects.RGB{40, 185, 235}) {
		t.Fatalf("baked/painted frames: kind=%v count=%d color=%v", layer.Kind, len(layer.Frames), layer.Frames[0].Colors[aula.KeyW])
	}
}

func TestKeyboardAreaSelectsOnlyEnclosedKey(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	board := newKeyboardPreview(keys, nil)
	key := keys[0]

	board.Resize(fyne.NewSize(boardWidth, boardHeight))
	var selected []uint8
	board.areaEnabled = func() bool { return true }
	board.areaSelect = func(indices []uint8) { selected = indices }
	board.areaStart = fyne.NewPos(key.Rect.X-5, key.Rect.Y-32)
	board.areaEnd = fyne.NewPos(key.Rect.X-5+key.Rect.W, key.Rect.Y-32+key.Rect.H)
	board.areaActive = true
	board.DragEnd()
	if len(selected) != 1 || selected[0] != key.LightIndex {
		t.Fatalf("area selected %v", selected)
	}
}

func TestEveryEffectTemplateHasValidAnimatedComposition(t *testing.T) {
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	for _, template := range effectTemplates {
		t.Run(template.name, func(t *testing.T) {
			doc := effectPreset(template.name, keys)
			if err := doc.Validate(keys); err != nil {
				t.Fatal(err)
			}
			if !doc.Animated() {
				t.Fatal("template is static")
			}
			first := effects.Render(doc, keys, 0, nil)
			later := effects.Render(doc, keys, 1.3, map[uint8]float64{aula.KeyW: 1})
			if first == later {
				t.Fatal("template does not change over time")
			}
		})
	}
}

func TestEffectLibraryIsVisibleAndAppliesFromLighting(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := test.NewApp()
	defer app.Quit()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	device := customTestDevice{recordedLighting: recordedLighting{ctx: ctx}, stream: make(chan []aula.KeyColor, 1), static: make(chan recordedWrite, 1)}
	w := app.NewWindow("Biblioteca")
	s := newLightingStudio(ctx, w, keys, device)
	waitForUI := queueStudioUpdates(t, s)
	w.SetContent(s.content())
	w.Resize(fyne.NewSize(1180, 760))
	s.connected = aula.Connections{Wireless: true}
	s.updateConnection()
	var tabs *container.AppTabs
	for _, o := range test.LaidOutObjects(w.Content()) {
		if item, ok := o.(*container.AppTabs); ok {
			tabs = item
			break
		}
	}
	if tabs == nil {
		t.Fatal("missing tabs")
	}
	findButton := func(object fyne.CanvasObject, label string) *widget.Button {
		t.Helper()
		for _, o := range test.LaidOutObjects(object) {
			if b, ok := o.(*widget.Button); ok && b.Text == label && b.Visible() {
				return b
			}
		}
		t.Fatalf("missing %s", label)
		return nil
	}
	test.Tap(findButton(tabs.Selected().Content, "Biblioteca de efectos"))
	overlay := w.Canvas().Overlays().Top()
	if overlay == nil {
		t.Fatal("library did not open")
	}
	for _, o := range test.LaidOutObjects(overlay) {
		if check, ok := o.(*widget.Check); ok && check.Text == "Usar animación del teclado" {
			check.SetChecked(false)
		}
	}
	for _, o := range test.LaidOutObjects(overlay) {
		if pick, ok := o.(*widget.Select); ok && len(pick.Options) == 3 && pick.Options[1] == "Arcoíris" {
			pick.SetSelected("Arcoíris")
			break
		}
	}
	test.Tap(findButton(overlay, "Guardar fotograma en el Aula"))
	select {
	case write := <-device.static:
		if write.connection != receiver || len(write.colors) != len(keys) {
			t.Fatal("library did not apply full RGB map")
		}
	case <-time.After(time.Second):
		t.Fatal("no library RGB write")
	}
	waitForUI()
	if tabs.Selected().Text != "Iluminación" {
		t.Fatal("library unexpectedly navigated away")
	}
	s.showCreator()
	test.Tap(findButton(tabs.Selected().Content, "Biblioteca de efectos"))
	if w.Canvas().Overlays().Top() == nil {
		t.Fatal("creator library missing")
	}
}

func TestLibraryPlaysMotionInBackgroundInsteadOfSavingAFrame(t *testing.T) {
	for _, conn := range []string{receiver, cable} {
		t.Run(conn, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			app := test.NewApp()
			defer app.Quit()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			keys, err := keylayout.Keys()
			if err != nil {
				t.Fatal(err)
			}
			device := customTestDevice{recordedLighting: recordedLighting{ctx: ctx}, stream: make(chan []aula.KeyColor, 1), static: make(chan recordedWrite, 1), bands: make(chan byte, 1)}
			w := app.NewWindow("Effects")
			s := newLightingStudio(ctx, w, keys, device)
			w.SetContent(s.content())
			w.Resize(fyne.NewSize(1220, 760))
			s.connected = aula.Connections{Wireless: conn == receiver, Wired: conn == cable}
			s.updateConnection()
			s.openEffectsLibrary()
			overlay := w.Canvas().Overlays().Top()
			want := "Reproducir en el Aula"
			if conn == receiver {
				want = "Reproducir por bandas"
				for _, obj := range test.LaidOutObjects(overlay) {
					if b, ok := obj.(*widget.Check); ok && b.Text == "Usar animación del teclado" {
						if !b.Checked {
							t.Fatal("native variant must be default")
						}
						b.SetChecked(false)
					}
				}
			}
			var play *widget.Button
			for _, obj := range test.LaidOutObjects(overlay) {
				if b, ok := obj.(*widget.Button); ok && b.Text == want && b.Visible() {
					play = b
				}
			}
			if play == nil {
				t.Fatalf("missing %s", want)
			}
			test.Tap(play)
			session := s.custom
			if session == nil {
				t.Fatal("animation did not start")
			}
			defer s.finishCustom()
			if (session.bandPalette != 0) != (conn == receiver) {
				t.Fatal("wrong stream")
			}
			w.Hide()
			receive := func() []aula.KeyColor {
				select {
				case frame := <-device.stream:
					return frame
				case <-device.static:
					t.Fatal("animation used a static write")
				case <-time.After(time.Second):
					t.Fatal("no frame")
				}
				return nil
			}
			first := receive()
			s.pollCustom(session.started.Add(1650 * time.Millisecond))
			second := receive()
			if len(first) != len(keys) || slices.Equal(first, second) {
				t.Fatal("frames did not advance in background")
			}
			s.stopCustomManually()
			select {
			case <-session.done:
			case <-time.After(time.Second):
				t.Fatal("playback did not stop")
			}
		})
	}
}
