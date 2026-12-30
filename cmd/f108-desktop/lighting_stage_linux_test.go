package main

import (
	"context"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
	"testing"
)

func TestLightingShortcutExitsLiveRGBWithoutWriting(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := test.NewApp()
	defer app.Quit()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	d := recordedLighting{ctx: ctx, writes: make(chan recordedWrite, 1)}
	w := app.NewWindow("Lighting")
	s := newLightingStudio(ctx, w, keys, d)
	w.SetContent(s.content())
	s.connected = aula.Connections{Wired: true}
	s.updateConnection()
	var fixed *widget.Button
	for _, obj := range test.LaidOutObjects(w.Content()) {
		if b, ok := obj.(*widget.Button); ok && b.Text == "Fijo" {
			fixed = b
			break
		}
	}
	if fixed == nil || fixed.Disabled() {
		t.Fatal("fixed shortcut unavailable in live RGB")
	}
	test.Tap(fixed)
	if s.liveRGB || s.config.Mode != aula.ModeStatic || s.effectConfig().Colorful || s.paint != rgb(0xd0e2ff) {
		t.Fatal("shortcut failed to preview the fixed color")
	}
	select {
	case <-d.writes:
		t.Fatal("preset was written before Apply")
	default:
	}
}
