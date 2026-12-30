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

type settingsTestDevice struct {
	recordedLighting
	original aula.FunctionSettings
	writes   chan [2]aula.FunctionSettings
}

func (d settingsTestDevice) readWiredSettings() (aula.FunctionSettings, error) {
	return d.original, nil
}
func (d settingsTestDevice) applyWiredSettings(previous, desired aula.FunctionSettings) error {
	d.writes <- [2]aula.FunctionSettings{previous, desired}
	return nil
}

func TestWiredSettingsReadThenApply(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := test.NewApp()
	t.Cleanup(app.Quit)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	device := settingsTestDevice{recordedLighting: recordedLighting{ctx: ctx}, original: aula.FunctionSettings{Sleep: 1, Response: 2, BlockAltTab: true}, writes: make(chan [2]aula.FunctionSettings, 1)}
	window := app.NewWindow("Dispositivo")
	studio := newLightingStudio(ctx, window, keys, device)
	window.SetContent(studio.content())
	window.Resize(fyne.NewSize(1180, 760))
	for _, object := range test.LaidOutObjects(window.Content()) {
		if tabs, ok := object.(*container.AppTabs); ok {
			tabs.SelectIndex(7)
			break
		}
	}
	studio.connected = aula.Connections{Wired: true}
	studio.updateConnection()
	var read, apply *widget.Button
	var response *widget.Select
	var block *widget.Check
	for _, object := range test.LaidOutObjects(window.Content()) {
		switch control := object.(type) {
		case *widget.Button:
			if control.Text == "Leer ajustes del Aula" {
				read = control
			}
			if control.Text == "Aplicar ajustes" {
				apply = control
			}
		case *widget.Select:
			if len(control.Options) == 5 {
				response = control
			}
		case *widget.Check:
			if control.Text == "Bloquear Alt+Tab" {
				block = control
			}
		}
	}
	if read == nil || apply == nil || response == nil || block == nil {
		t.Fatal("USB settings controls missing")
	}
	if !apply.Disabled() {
		t.Fatal("USB settings must be read before writing")
	}
	test.Tap(read)
	deadline := time.Now().Add(time.Second)
	for apply.Disabled() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond * 10)
	}
	if apply.Disabled() || response.SelectedIndex() != 1 || !block.Checked {
		t.Fatal("current USB settings not displayed")
	}
	response.SetSelectedIndex(2)
	select {
	case <-device.writes:
		t.Fatal("editing should not send a write")
	default:
	}
	test.Tap(apply)
	select {
	case write := <-device.writes:
		want := device.original
		want.Response = 3
		if write != ([2]aula.FunctionSettings{device.original, want}) {
			t.Fatalf("unexpected settings: %+v", write)
		}
	case <-time.After(time.Second):
		t.Fatal("writing settings did not reach the device")
	}
}
