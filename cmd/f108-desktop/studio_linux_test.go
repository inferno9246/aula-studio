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

// Fyne's headless driver executes fyne.Do on the caller's goroutine. Queue
// device callbacks so that only the test goroutine ever touches the widgets.
// Receiving a mock USB write alone does not mean the UI has finished updating.
func queueStudioUpdates(t *testing.T, s *lightingStudio) func() {
	t.Helper()
	updates := make(chan func(), 16)
	s.postUI = func(fn func()) {
		select {
		case updates <- fn:
		case <-s.ctx.Done():
		}
	}
	return func() {
		t.Helper()
		timeout := time.NewTimer(5 * time.Second)
		defer timeout.Stop()
		for {
			select {
			case update := <-updates:
				update()
				if !s.busy {
					return
				}
			case <-timeout.C:
				t.Fatal("timed out waiting for the UI callback")
			}
		}
	}
}

type recordedLighting struct {
	linuxKeyboard
	ctx    context.Context
	writes chan recordedWrite
}

type recordedWrite struct {
	connection string
	colors     []aula.KeyColor
}

func (f recordedLighting) connections() aula.Connections { return aula.Connections{Wireless: true} }
func (f recordedLighting) watchRGB(ctx context.Context, _ func([]aula.KeyColor)) error {
	// These UI tests exercise controls and writes. The test Fyne driver runs
	// callbacks on the calling thread, so an unsolicited frame would race
	// against the test's synthetic clicks and connection changes.
	<-ctx.Done()
	return nil
}

func (f recordedLighting) applyEffect(connection string, _ aula.LightingConfig) error {
	f.writes <- recordedWrite{connection: connection}
	<-f.ctx.Done()
	return f.ctx.Err()
}

func (f recordedLighting) applyPerKey(connection string, colors []aula.KeyColor, _ uint8) error {
	f.writes <- recordedWrite{connection: connection, colors: colors}
	<-f.ctx.Done()
	return f.ctx.Err()
}

func TestPerKeyPreviewSendsOnlyOnApply(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := test.NewApp()
	t.Cleanup(app.Quit)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	device := recordedLighting{ctx: ctx, writes: make(chan recordedWrite, 1)}
	window := app.NewWindow("Iluminación")
	studio := newLightingStudio(ctx, window, keys, device)
	window.SetContent(studio.content())
	window.Resize(fyne.NewSize(1180, 690))
	studio.connected = device.connections()
	studio.updateConnection()
	test.Tap(studio.perKeyTab)
	if !studio.applyButton.Disabled() {
		t.Fatal("an empty draft must not be sent")
	}

	setPaint := func(value string) {
		t.Helper()
		test.Tap(studio.colorButton)
		picker := window.Canvas().Overlays().Top()
		if picker == nil {
			t.Fatal("the RGB palette did not open")
		}
		var hex *widget.Entry
		var confirm *widget.Button
		for _, child := range test.LaidOutObjects(picker) {
			switch control := child.(type) {
			case *widget.Entry:
				if control.PlaceHolder == "#RRGGBB" {
					hex = control
				}
			case *widget.Button:
				if control.Text == "Usar color" {
					confirm = control
				}
			}
		}
		if hex == nil || confirm == nil {
			t.Fatal("the RGB palette is missing the HEX entry or apply action")
		}
		hex.SetText(value)
		test.Tap(confirm)
	}
	setPaint("#296BDF")
	if paintHex(studio.paint) != "#296BDF" {
		t.Fatalf("the selected RGB value became %s", paintHex(studio.paint))
	}

	escape := keys[0]
	origin, scale := boardGeometry(studio.board.Size())
	point := fyne.NewPos(origin.X+(escape.Rect.X-5+escape.Rect.W/2)*scale,
		origin.Y+(escape.Rect.Y-32+escape.Rect.H/2)*scale)
	test.TapAt(studio.board, point)
	if paintHex(studio.board.colors[aula.KeyEsc]) != "#184085" || studio.applyButton.Disabled() {
		t.Fatal("painting Esc should preview its color and enable Apply")
	}
	setPaint("#42DCAA")
	if studio.draft[aula.KeyEsc] != rgb(0x42dcaa) {
		t.Fatal("changing the palette must recolor the selected key")
	}
	test.Tap(studio.fillButton)
	setPaint("#FF685A")
	if studio.draft[aula.KeyEsc] != rgb(0xff685a) || studio.draft[aula.KeyW] != rgb(0xff685a) {
		t.Fatal("changing the palette must recolor all selected keys")
	}
	test.Tap(studio.clearButton)
	setPaint("#296BDF")
	test.TapAt(studio.board, point)
	test.Tap(studio.eraseButton)
	if _, ok := studio.draft[aula.KeyEsc]; ok {
		t.Fatal("erase must remove the selected key only")
	}
	test.TapAt(studio.board, point)
	select {
	case <-device.writes:
		t.Fatal("editing the preview sent a write")
	default:
	}
	studio.connected.Wired = true
	studio.updateConnection()
	test.Tap(studio.readButton)
	if studio.active != cable || studio.applyButton.Disabled() || studio.readButton.Disabled() {
		t.Fatal("automatic mode must expose USB readback and apply when both connections are present")
	}
	studio.connected.Wired = false
	studio.updateConnection()
	if studio.active != receiver {
		t.Fatal("automatic mode must fall back to the available receiver after unplugging the cable")
	}
	studio.connected.Wired = true
	studio.updateConnection()
	test.Tap(studio.readButton)

	test.Tap(studio.applyButton)
	select {
	case write := <-device.writes:
		want := aula.KeyColor{LightIndex: aula.KeyEsc, R: 0x29, G: 0x6b, B: 0xdf}
		if write.connection != cable || len(write.colors) != 1 || write.colors[0] != want {
			t.Fatalf("got %v, want %v over cable", write, want)
		}
	case <-time.After(time.Second):
		t.Fatal("Apply sent no RGB data")
	}
}

func TestTransportTabsPreserveEditorAndHideCableOnlyActions(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := test.NewApp()
	defer app.Quit()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	w := app.NewWindow("Transportes")
	studio := newLightingStudio(ctx, w, keys, recordedLighting{ctx: ctx})
	w.SetContent(studio.content())
	var tabs *container.AppTabs
	for _, obj := range test.LaidOutObjects(w.Content()) {
		if v, ok := obj.(*container.AppTabs); ok {
			tabs = v
			break
		}
	}
	if tabs == nil {
		t.Fatal("missing tabs")
	}
	studio.connected = aula.Connections{Wired: true}
	studio.updateConnection()
	display, creator, profiles := tabs.Items[6], tabs.Items[1], tabs.Items[3]
	tabs.Select(creator)
	var name *widget.Entry
	for _, obj := range test.LaidOutObjects(creator.Content) {
		if entry, ok := obj.(*widget.Entry); ok && entry.PlaceHolder == "Nombre del efecto" {
			name = entry
			break
		}
	}
	if name == nil {
		t.Fatal("missing effect name")
	}
	name.SetText("Borrador de prueba")
	studio.connected = aula.Connections{Wireless: true}
	studio.updateConnection()
	if len(tabs.Items) != 7 || tabs.Selected() != creator || !studio.creatorTab || name.Text != "Borrador de prueba" {
		t.Fatal("receiver must preserve the current creator draft")
	}
	for _, obj := range test.LaidOutObjects(creator.Content) {
		if b, ok := obj.(*widget.Button); ok && b.Text == "Reproducir al Aula" && b.Visible() {
			t.Fatal("receiver must hide playback")
		}
	}
	studio.showProfiles()
	if tabs.Selected() != profiles || !studio.profilesTab {
		t.Fatal("profile navigation uses stale tab index")
	}
	studio.connected.Wired = true
	studio.updateConnection()
	if len(tabs.Items) != 8 || tabs.Items[6] != display || tabs.Selected() != profiles {
		t.Fatal("USB should restore the screen and preserve selection")
	}
	tabs.Select(display)
	studio.connected.Wired = false
	studio.updateConnection()
	if tabs.Selected().Text != "Iluminación" || !studio.lightingTab || studio.creatorTab || studio.profilesTab {
		t.Fatal("hidden screen must return to lighting")
	}
	studio.showCreator()
	if tabs.Selected() != creator || name.Text != "Borrador de prueba" {
		t.Fatal("creator navigation must preserve edits")
	}
}

func TestBluetoothTabsDisableHardwareConfiguration(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := test.NewApp()
	defer app.Quit()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	w := app.NewWindow("Bluetooth")
	studio := newLightingStudio(ctx, w, keys, recordedLighting{ctx: ctx})
	w.SetContent(studio.content())
	var tabs *container.AppTabs
	for _, obj := range test.LaidOutObjects(w.Content()) {
		if v, ok := obj.(*container.AppTabs); ok {
			tabs = v
			break
		}
	}
	if tabs == nil {
		t.Fatal("missing tabs")
	}
	studio.connected = aula.Connections{Bluetooth: true, Wireless: true}
	studio.updateConnection()
	if studio.active != bluetooth || studio.hasConfigTransport() || len(tabs.Items) != 3 {
		t.Fatalf("unexpected connection or tabs: %s, %d", studio.active, len(tabs.Items))
	}
	for i, want := range []string{"Crear", "Perfiles", "Dispositivo"} {
		if tabs.Items[i].Text != want {
			t.Fatal(tabs.Items[i].Text)
		}
	}
	studio.showCreator()
	studio.connected.Bluetooth = false
	studio.updateConnection()
	if studio.active != receiver || tabs.Selected().Text != "Crear" || len(tabs.Items) != 7 {
		t.Fatal("receiver must preserve creator")
	}
}
