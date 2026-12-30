package main

import (
	"context"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

type recordedRemap struct {
	key aula.KeyRemap
	fn  bool
}

type recordedKeys struct {
	linuxKeyboard
	ctx    context.Context
	writes chan recordedRemap
}

func (d recordedKeys) remap(key aula.KeyRemap, fn bool) error {
	d.writes <- recordedRemap{key: key, fn: fn}
	<-d.ctx.Done()
	return d.ctx.Err()
}

func TestKeyMapAssignsNamedMacroOnlyOnApplyOverReceiver(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := saveLocal(macroFile, savedMacros{Macros: []savedMacro{{Name: "Escribir W"}}}); err != nil {
		t.Fatal(err)
	}
	app := test.NewApp()
	t.Cleanup(app.Quit)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	device := recordedKeys{ctx: ctx, writes: make(chan recordedRemap, 1)}
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	window := app.NewWindow("Teclas")
	studio := newLightingStudio(ctx, window, keys, device)
	window.SetContent(studio.content())
	window.Resize(fyne.NewSize(1180, 690))

	findTabs := func() *container.AppTabs {
		t.Helper()
		for _, child := range test.LaidOutObjects(window.Content()) {
			if tabs, ok := child.(*container.AppTabs); ok {
				return tabs
			}
		}
		t.Fatal("no tabs found")
		return nil
	}
	tabs := findTabs()
	tabs.SelectIndex(4)
	var board *keyboardPreview
	var layer *widget.RadioGroup
	var action, macro *widget.Select
	var apply *widget.Button
	for _, child := range test.LaidOutObjects(tabs.Selected().Content) {
		switch control := child.(type) {
		case *keyboardPreview:
			board = control
		case *widget.RadioGroup:
			layer = control
		case *widget.Select:
			if control.Selected == "Otra tecla" {
				action = control
			}
		case *widget.Button:
			if control.Text == "Aplicar asignación" {
				apply = control
			}
		}
	}
	if board == nil || layer == nil || action == nil || apply == nil {
		t.Fatal("the assignment controls were not laid out")
	}

	studio.connected = aula.Connections{Wired: true, Wireless: true}
	studio.updateConnection()
	for _, key := range board.keys {
		if key.LightIndex == aula.KeyInsert {
			origin, scale := boardGeometry(board.Size())
			point := fyne.NewPos(origin.X+(key.Rect.X-5+key.Rect.W/2)*scale,
				origin.Y+(key.Rect.Y-32+key.Rect.H/2)*scale)
			test.TapAt(board, point)
			break
		}
	}
	layer.SetSelected("Con Fn")
	action.SetSelected("Macro")
	for _, child := range test.LaidOutObjects(tabs.Selected().Content) {
		if control, ok := child.(*widget.Select); ok && control.PlaceHolder == "Selecciona una macro" {
			macro = control
			break
		}
	}
	if macro == nil || len(macro.Options) != 1 || macro.Options[0] != "01 · Escribir W" {
		t.Fatal("the uploaded macro did not appear by name")
	}
	macro.SetSelectedIndex(0)
	if board.colors[aula.KeyInsert] != accent || apply.Disabled() {
		t.Fatal("the key must be highlighted and the valid USB assignment enabled")
	}
	studio.connected.Wired = false
	studio.updateConnection()
	if apply.Disabled() {
		t.Fatal("receiver mode should enable the valid assignment")
	}
	var playback *widget.Select
	var repetitions *widget.Entry
	for _, child := range test.LaidOutObjects(tabs.Selected().Content) {
		switch control := child.(type) {
		case *widget.Select:
			if control.Selected == "Una vez" {
				playback = control
			}
		case *widget.Entry:
			if control.Text == "2" {
				repetitions = control
			}
		}
	}
	if playback == nil || repetitions == nil {
		t.Fatal("missing macro playback controls")
	}
	playback.SetSelected("Repetir varias veces")
	repetitions.SetText("256")
	if !apply.Disabled() {
		t.Fatal("invalid repetitions allowed")
	}
	repetitions.SetText("3")
	if apply.Disabled() {
		t.Fatal("valid repetitions rejected")
	}
	select {
	case <-device.writes:
		t.Fatal("editing an assignment sent a write before Apply")
	default:
	}
	test.Tap(apply)
	select {
	case write := <-device.writes:
		want := recordedRemap{key: aula.KeyRemap{SourceIndex: aula.KeyInsert, Action: aula.RemapMacro, Param2: 1, Param3: 3}, fn: true}
		if write != want {
			t.Fatalf("remap = %+v, want %+v", write, want)
		}
	case <-time.After(time.Second):
		t.Fatal("Apply did not send the assignment")
	}
}

type resetRecorder struct {
	linuxKeyboard
	resets chan recordedRemap
}

func (d resetRecorder) resetKey(index uint8, fn bool) error {
	d.resets <- recordedRemap{key: aula.KeyRemap{SourceIndex: index}, fn: fn}
	return nil
}

func TestDeleteAssignmentResetsOnlyTheSelectedLayerAndKey(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	start := savedRemaps{
		Normal: map[string]string{"116": "a", "37": "b"},
		FN:     map[string]string{"116": "c"},
	}
	if err := saveLocal(remapFile, start); err != nil {
		t.Fatal(err)
	}
	app := test.NewApp()
	t.Cleanup(app.Quit)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	device := resetRecorder{resets: make(chan recordedRemap, 1)}
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	window := app.NewWindow("Teclas")
	studio := newLightingStudio(ctx, window, keys, device)
	window.SetContent(studio.content())
	window.Resize(fyne.NewSize(1180, 690))
	studio.connected = aula.Connections{Wireless: true}
	studio.updateConnection()

	for _, child := range test.LaidOutObjects(window.Content()) {
		if tabs, ok := child.(*container.AppTabs); ok {
			tabs.SelectIndex(4)
			break
		}
	}
	var source *widget.SelectEntry
	var remove *widget.Button
	for _, child := range test.LaidOutObjects(window.Content()) {
		switch control := child.(type) {
		case *widget.SelectEntry:
			if control.PlaceHolder == "Escribe el nombre de una tecla" {
				source = control
			}
		case *widget.Button:
			if control.Text == "Borrar asignación" {
				remove = control
			}
		}
	}
	if source == nil || remove == nil {
		t.Fatal("missing the source or delete control")
	}
	source.SetText("insert")
	test.Tap(remove)
	select {
	case reset := <-device.resets:
		if reset.key.SourceIndex != aula.KeyInsert || reset.fn {
			t.Fatalf("reset targeted the wrong key or layer: %+v", reset)
		}
	case <-time.After(time.Second):
		t.Fatal("the selected assignment was not reset")
	}
	deadline := time.Now().Add(time.Second)
	for {
		var latest savedRemaps
		if err := loadLocal(remapFile, &latest); err != nil {
			t.Fatal(err)
		}
		if _, ok := latest.Normal["116"]; !ok {
			if latest.Normal["37"] != "b" || latest.FN["116"] != "c" {
				t.Fatalf("reset changed other assignments: %+v", latest)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the reset was not reflected in the stored assignments")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
