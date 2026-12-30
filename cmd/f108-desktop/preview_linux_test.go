package main

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

// Render documentation previews using isolated, synthetic state and zero HID I/O.
func TestStudioPreviews(t *testing.T) {
	dir := os.Getenv("AULA_PREVIEW_DIR")
	if dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := test.NewApp()
	defer app.Quit()
	app.Settings().SetTheme(desktopTheme{Theme: theme.DefaultTheme()})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	w := app.NewWindow("Studio")
	s := newLightingStudio(ctx, w, keys, recordedLighting{ctx: ctx})
	w.SetContent(s.content())
	s.connected = aula.Connections{Wired: true}
	s.updateConnection()
	s.toggleRGBView()
	cfg := aula.DefaultLightingConfig()
	cfg.Mode = aula.ModeOutward
	s.syncNativeControls(cfg)
	s.status.batteryReading = savedBattery{Level: 94, Source: receiver, ReadAt: time.Now().Add(-time.Hour)}
	s.refreshStatus(time.Now())
	s.drawPreview(s.started.Add(time.Second))
	w.Resize(fyne.NewSize(1024, 720))
	if size := w.Content().MinSize(); size.Width > 1024 || size.Height > 720 {
		t.Fatalf("laptop minimum exceeded: %v", size)
	}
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
	if dir == "" {
		return
	}
	for _, item := range tabs.Items {
		tabs.Select(item)
		w.Resize(fyne.NewSize(1220, 760))
		t.Log(item.Text, item.Content.MinSize(), w.Content().MinSize(), w.Canvas().Size())
		f, err := os.Create(filepath.Join(dir, item.Text+".png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, w.Canvas().Capture())
		if err != nil {
			t.Fatal(err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}

	}
}
