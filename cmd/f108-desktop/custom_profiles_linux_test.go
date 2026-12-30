package main

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

type customTestDevice struct {
	recordedLighting
	stream chan []aula.KeyColor
	static chan recordedWrite
	bands  chan byte
}

func (d customTestDevice) streamRGB(ctx context.Context, frames <-chan []aula.KeyColor, _ func(*aula.Device) error, ack func()) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case frame := <-frames:
			ack()
			select {
			case d.stream <- frame:
			default:
			}
		}
	}
}
func (d customTestDevice) applyPerKey(connection string, colors []aula.KeyColor, _ uint8) error {
	d.static <- recordedWrite{connection: connection, colors: colors}
	return nil
}

func (d customTestDevice) streamBands(ctx context.Context, frames <-chan []aula.KeyColor, _ []keylayout.Key, palette byte, _ func(commonKeyboard) error, ack func()) error {
	d.bands <- palette
	return d.streamRGB(ctx, frames, nil, ack)
}

func TestCreateSaveReplayAndManualProfile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	application := test.NewApp()
	t.Cleanup(application.Quit)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	device := customTestDevice{recordedLighting: recordedLighting{ctx: ctx}, stream: make(chan []aula.KeyColor, 1), static: make(chan recordedWrite, 1), bands: make(chan byte, 1)}
	window := application.NewWindow("AULA")
	studio := newLightingStudio(ctx, window, keys, device)
	window.SetContent(studio.content())
	window.Resize(fyne.NewSize(1180, 740))
	var tabs *container.AppTabs
	for _, object := range test.LaidOutObjects(window.Content()) {
		if v, ok := object.(*container.AppTabs); ok {
			tabs = v
			break
		}
	}
	if tabs == nil {
		t.Fatal("tabs missing")
	}
	findButton := func(text string) *widget.Button {
		t.Helper()
		for _, obj := range test.LaidOutObjects(tabs.Selected().Content) {
			if b, ok := obj.(*widget.Button); ok && b.Text == text {
				return b
			}
		}
		t.Fatalf("missing button %s", text)
		return nil
	}
	findEntry := func(placeholder string) *widget.Entry {
		t.Helper()
		for _, obj := range test.LaidOutObjects(tabs.Selected().Content) {
			if entry, ok := obj.(*widget.Entry); ok && entry.PlaceHolder == placeholder {
				return entry
			}
		}
		t.Fatalf("missing entry %s", placeholder)
		return nil
	}
	findSelect := func(placeholder string) *widget.Select {
		t.Helper()
		for _, obj := range test.LaidOutObjects(tabs.Selected().Content) {
			if selector, ok := obj.(*widget.Select); ok && selector.PlaceHolder == placeholder {
				return selector
			}
		}
		t.Fatalf("missing select %s", placeholder)
		return nil
	}
	tabs.SelectIndex(1)
	studio.connected = aula.Connections{Wired: true}
	studio.updateConnection()
	findSelect("Cargar plantilla").SetSelected("WASD animado")
	findEntry("Nombre del efecto").SetText("FPS Azul")
	test.Tap(findButton("Guardar"))
	var library effectsLibrary
	if err := loadLocal(effectsFile, &library); err != nil || len(library.Effects) != 1 || library.Effects[0].Name != "FPS Azul" || len(library.Effects[0].Layers) != 2 {
		t.Fatalf("incorrect saved effect: %+v %v", library, err)
	}
	test.Tap(findButton("Reproducir al Aula"))
	session := studio.custom
	if session == nil {
		t.Fatal("wired playback did not start")
	}
	select {
	case frame := <-device.stream:
		if len(frame) != len(keys) {
			t.Fatal("partial RGB frame")
		}
	case <-time.After(time.Second):
		t.Fatal("no custom frame reached the stream")
	}
	test.Tap(findButton("Detener reproducción"))
	select {
	case <-session.done:
	case <-time.After(time.Second):
		t.Fatal("stream did not stop")
	}
	// Allow the Fyne callback to finish after the worker exits.
	deadline := time.Now().Add(time.Second)
	for studio.busy && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	test.Tap(findButton("Crear perfil de este efecto"))
	if tabs.Selected().Text != "Perfiles" || findEntry("Nombre del perfil").Text != "FPS Azul" {
		t.Fatal("effect was not copied into a profile draft")
	}
	findEntry("Nombre del perfil").SetText("Shooter")
	findEntry("Ej. Counter-Strike").SetText("Counter-Strike")
	for _, obj := range test.LaidOutObjects(tabs.Selected().Content) {
		if selector, ok := obj.(*widget.Select); ok && slices.Contains(selector.Options, profileCustom) {
			selector.SetSelected(profileCustom)
			break
		}
	}
	findSelect("Selecciona un efecto guardado en Crear").SetSelected("FPS Azul")
	test.Tap(findButton("Guardar perfil"))
	var profiles profilesLibrary
	if err := loadLocal(profilesFile, &profiles); err != nil || len(profiles.Profiles) != 1 || profiles.Profiles[0].Name != "Shooter" || profiles.Profiles[0].Custom == nil || profiles.Profiles[0].Custom.Name != "FPS Azul" {
		t.Fatalf("incorrect profile %+v %v", profiles, err)
	}
	studio.connected = aula.Connections{Wireless: true}
	studio.updateConnection()
	for _, obj := range test.LaidOutObjects(tabs.Selected().Content) {
		if b, ok := obj.(*widget.Button); ok && b.Text == "Activar iluminación" && b.Visible() {
			t.Fatal("wireless streaming should be hidden")
		}
	}
	test.Tap(findButton("Aplicar fotograma estático"))
	select {
	case write := <-device.static:
		if write.connection != receiver || len(write.colors) != len(keys) {
			t.Fatalf("incorrect wireless snapshot %+v", write)
		}
	case <-time.After(time.Second):
		t.Fatal("wireless profile snapshot not sent")
	}
	deadline = time.Now().Add(time.Second)
	for studio.busy && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if studio.busy {
		t.Fatal("wireless profile save did not finish")
	}
	test.Tap(findButton("Reproducir · 2.4 GHz"))
	overlay := window.Canvas().Overlays().Top()
	if overlay == nil {
		t.Fatal("missing band palette dialog")
	}
	var play *widget.Button
	for _, obj := range test.LaidOutObjects(overlay) {
		if chk, ok := obj.(*widget.Check); ok && chk.Text == "Usar animación del teclado" {
			chk.SetChecked(false)
		}
		if b, ok := obj.(*widget.Button); ok && b.Text == "Reproducir" {
			play = b
		}
	}
	if play == nil {
		t.Fatal("missing confirmation")
	}
	test.Tap(play)
	session = studio.custom
	if session == nil || session.bandPalette != 2 {
		t.Fatal("expected a wireless band session using rainbow")
	}
	select {
	case palette := <-device.bands:
		if palette != 2 {
			t.Fatal(palette)
		}
	case <-time.After(time.Second):
		t.Fatal("wireless band playback did not start")
	}
	test.Tap(findButton("Detener efecto"))
	select {
	case <-session.done:
	case <-time.After(time.Second):
		t.Fatal("wireless band playback did not stop")
	}
}

func TestProfileMacroReferencesResolveReorderedLibrary(t *testing.T) {
	a := savedMacro{Name: "A", Events: []string{"down:a", "up:a"}}
	b := savedMacro{Name: "B", Events: []string{"down:b", "up:b"}}
	profile := newProfile("Keys")
	profile.Macros = savedMacros{Macros: []savedMacro{a, b}}
	profile.Bindings = savedRemaps{Normal: map[string]string{"116": "macro:0:hold"}, FN: map[string]string{"1": "macro:1"}}
	result, err := resolveProfileBindings(profile, savedMacros{Macros: []savedMacro{b, a}})
	if err != nil {
		t.Fatal(err)
	}
	want := savedRemaps{Normal: map[string]string{"116": "macro:1:hold"}, FN: map[string]string{"1": "macro:0"}}
	if !reflect.DeepEqual(result, want) {
		t.Fatalf("incorrect macro slots: %+v", result)
	}
	if _, err := resolveProfileBindings(profile, savedMacros{Macros: []savedMacro{b}}); err == nil {
		t.Fatal("unavailable macro was not rejected")
	}
}

type inputWatchTestDevice struct {
	linuxKeyboard
	events           chan uint8
	started, stopped chan struct{}
}

func (d inputWatchTestDevice) watchKeys(ctx context.Context, _ bool, ready func(), pressed func(uint8)) error {
	ready()
	close(d.started)
	defer close(d.stopped)
	for {
		select {
		case <-ctx.Done():
			return nil
		case key := <-d.events:
			pressed(key)
		}
	}
}

func TestBackgroundInputIsLimitedToEditorOrPlayback(t *testing.T) {
	application := test.NewApp()
	t.Cleanup(application.Quit)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	device := inputWatchTestDevice{events: make(chan uint8, 1), started: make(chan struct{}), stopped: make(chan struct{})}
	output := make(chan uint8, 1)
	studio := &lightingStudio{ctx: ctx, device: device, active: receiver, backgroundInput: true, creatorTab: true, previewPress: func(index uint8) { output <- index }}
	studio.updateEffectInput()
	select {
	case <-device.started:
	case <-time.After(time.Second):
		t.Fatal("opt-in did not start the listener")
	}
	device.events <- aula.KeyW
	select {
	case index := <-output:
		if index != aula.KeyW {
			t.Fatal("incorrect reactive key")
		}
	case <-time.After(time.Second):
		t.Fatal("physical press did not reach the editor")
	}
	studio.creatorTab = false
	studio.updateEffectInput()
	select {
	case <-device.stopped:
	case <-time.After(time.Second):
		t.Fatal("listener remained active after leaving Create")
	}
	if studio.effectInput != nil {
		t.Fatal("listener state was not released")
	}
}

func TestRGBPumpRecoversSingleMissingAcknowledgement(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	frames := make(chan []aula.KeyColor)
	ticks := make(chan time.Time)
	done := make(chan error, 1)
	responses := []error{aula.ErrNoACK, nil, aula.ErrNoACK, aula.ErrNoACK, aula.ErrNoACK}
	sent := 0
	acked := 0
	go func() {
		done <- pumpRGB(ctx, frames, ticks, func(frame []aula.KeyColor) error {
			if len(frame) != 1 {
				t.Error("incorrect RGB frame")
			}
			err := responses[sent]
			sent++
			return err
		}, func() { acked++ })
	}()
	frames <- []aula.KeyColor{{LightIndex: aula.KeyW, R: 255}}
	for range responses {
		select {
		case ticks <- time.Now():
		case <-ctx.Done():
			t.Fatal("RGB pump stopped prematurely")
		}
	}
	select {
	case err := <-done:
		if err != aula.ErrNoACK || sent != 5 || acked != 1 {
			t.Fatalf("unexpected result: %v, sent=%d, acked=%d", err, sent, acked)
		}
	case <-ctx.Done():
		t.Fatal("consecutive failures did not stop playback")
	}
}

type profileBindingRecorder struct {
	linuxKeyboard
	actual  [][]aula.MacroEvent
	written [][]aula.MacroEvent
	patch   []aula.KeyRemap
}

func (d *profileBindingRecorder) readWiredMacros() ([][]aula.MacroEvent, error) { return d.actual, nil }
func (d *profileBindingRecorder) applyWiredMacros(previous, desired [][]aula.MacroEvent) error {
	if !slices.EqualFunc(previous, d.actual, slices.Equal[[]aula.MacroEvent]) {
		return fmt.Errorf("unexpected original macros")
	}
	d.written = desired
	return nil
}
func (d *profileBindingRecorder) patchWiredRemaps(patch []aula.KeyRemap, fn bool) error {
	if fn {
		return fmt.Errorf("unexpected Fn patch")
	}
	d.patch = patch
	return nil
}
func TestWiredProfileAppendsMissingMacroAndBindsItsActualSlot(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := test.NewApp()
	t.Cleanup(app.Quit)
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	local := savedMacros{Macros: []savedMacro{{Name: "W capturada", Events: []string{"tap:w"}}}}
	if err := saveLocal(macroFile, local); err != nil {
		t.Fatal(err)
	}
	actual, err := parseMacros(local)
	if err != nil {
		t.Fatal(err)
	}
	device := &profileBindingRecorder{actual: actual}
	studio := newLightingStudio(context.Background(), app.NewWindow("Perfiles"), keys, device)
	p := newProfile("Juego")
	p.Macros = savedMacros{Macros: []savedMacro{{Name: "F12", Events: []string{"tap:f12"}}}}
	p.Bindings.Normal = map[string]string{"116": "macro:0"}
	if _, err := studio.applyProfileBindings(p, cable); err != nil {
		t.Fatal(err)
	}
	if len(device.written) != 2 || !slices.Equal(device.written[0], actual[0]) {
		t.Fatalf("existing macro not preserved: %v", device.written)
	}
	if len(device.patch) != 1 || device.patch[0] != (aula.KeyRemap{SourceIndex: aula.KeyInsert, Action: aula.RemapMacro, Param1: 1}) {
		t.Fatalf("wrong physical macro slot: %+v", device.patch)
	}
}
