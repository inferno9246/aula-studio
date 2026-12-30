package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/internal/lcdimage"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

type displayTestDevice struct {
	linuxKeyboard
	gifs chan []byte
}

func (d displayTestDevice) watchRGB(ctx context.Context, _ func([]aula.KeyColor)) error {
	<-ctx.Done()
	return nil
}

func (d displayTestDevice) uploadGIF(data []byte, progress func(int, int)) error {
	d.gifs <- data
	pages := len(data) / lcdimage.PageSize
	progress(pages, pages)
	return nil
}

func TestDisplaySendsValidatedGIFOnlyAfterWiredConfirmation(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	sourceDir := t.TempDir()
	file, err := os.Create(filepath.Join(sourceDir, "preview.gif"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	frame := image.NewPaletted(image.Rect(0, 0, lcdimage.Width, lcdimage.Height),
		color.Palette{color.RGBA{R: 60, G: 20, B: 150, A: 255}, color.Black})
	if err := gif.EncodeAll(file, &gif.GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{50, 50}}); err != nil {
		t.Fatal(err)
	}

	app := test.NewApp()
	t.Cleanup(app.Quit)
	app.Preferences().SetString("fyne:fileDialogLastFolder", storage.NewFileURI(sourceDir).String())
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	device := displayTestDevice{gifs: make(chan []byte, 1)}
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	window := app.NewWindow("Pantalla")
	studio := newLightingStudio(ctx, window, keys, device)
	window.SetContent(studio.content())
	window.Resize(fyne.NewSize(1180, 690))
	var tabs *container.AppTabs
	for _, child := range test.LaidOutObjects(window.Content()) {
		if item, ok := child.(*container.AppTabs); ok {
			tabs = item
			break
		}
	}
	if tabs == nil {
		t.Fatal("missing tabs")
	}
	display := tabs.Items[6]
	tabs.Select(display)

	findButton := func(object fyne.CanvasObject, name string) *widget.Button {
		t.Helper()
		for _, child := range test.LaidOutObjects(object) {
			if button, ok := child.(*widget.Button); ok && button.Text == name {
				return button
			}
		}
		t.Fatalf("missing button %q", name)
		return nil
	}
	studio.connected = aula.Connections{Wired: true}
	studio.updateConnection()
	upload := findButton(window.Content(), "Cargar GIF al Aula…")
	next := findButton(window.Content(), "Siguiente")
	test.Tap(findButton(window.Content(), "Abrir GIF…"))
	overlay := window.Canvas().Overlays().Top()
	for _, child := range test.LaidOutObjects(overlay) {
		if grid, ok := child.(*widget.GridWrap); ok {
			grid.Select(1) // The single file is listed after the parent folder.
			break
		}
	}
	open := findButton(overlay, "Abrir GIF")
	if open.Disabled() {
		t.Fatal("the GIF file wasn't selected")
	}
	test.Tap(open)
	deadline := time.Now().Add(time.Second)
	for next.Disabled() {
		if time.Now().After(deadline) {
			t.Fatal("GIF frames did not load")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if upload.Disabled() {
		t.Fatal("loaded GIF should be ready over cable")
	}
	// The confirmation becomes stale when the USB mode changes.
	test.Tap(upload)
	studio.connected = aula.Connections{Wireless: true}
	studio.updateConnection()
	if !upload.Disabled() || tabs.Selected().Text != "Iluminación" {
		t.Fatal("receiver must hide the screen and disable upload")
	}
	for _, item := range tabs.Items {
		if item == display {
			t.Fatal("Pantalla is visible over receiver")
		}
	}
	if window.Canvas().Overlays().Top() != nil {
		t.Fatal("stale USB upload dialog should close on switching to the receiver")
	}
	studio.connected.Wired = true
	studio.updateConnection()
	tabs.Select(display)
	select {
	case <-device.gifs:
		t.Fatal("stale confirmation crossed a connection change")
	default:
	}
	var unconfirmed savedLCDAnimation
	if err := loadLocal(lcdBackupFile, &unconfirmed); err != nil || len(unconfirmed.GIF) != 0 {
		t.Fatal("a stale confirmation must not create a backup")
	}
	// Existing GIF draft remains available when USB returns.
	if upload.Disabled() {
		t.Fatal("the wired connection did not enable upload for the GIF")
	}
	test.Tap(upload)
	test.Tap(findButton(window.Canvas().Overlays().Top(), "Cancelar"))
	select {
	case <-device.gifs:
		t.Fatal("canceling the upload sent data")
	default:
	}
	test.Tap(upload)
	test.Tap(findButton(window.Canvas().Overlays().Top(), "Reemplazar GIF"))
	select {
	case data := <-device.gifs:
		if err := lcdimage.Validate(data); err != nil || data[0] != 2 {
			t.Fatalf("invalid two-frame transfer: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("confirmed GIF was not sent")
	}
	deadline = time.Now().Add(time.Second)
	for studio.busy && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	var backup savedLCDAnimation
	original, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	if err := loadLocal(lcdBackupFile, &backup); err != nil || backup.Name != "preview.gif" || backup.ConfirmedAt.IsZero() || !bytes.Equal(backup.GIF, original) {
		t.Fatalf("missing exact source backup: %v", err)
	}
	if err := os.Remove(file.Name()); err != nil {
		t.Fatal(err)
	}
	// The original path no longer exists. Reopen the confirmed local backup.
	test.Tap(findButton(window.Content(), "Abrir última carga"))
	deadline = time.Now().Add(time.Second)
	for next.Disabled() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if next.Disabled() || findButton(window.Content(), "Exportar GIF guardado…").Disabled() {
		t.Fatal("the saved GIF cannot be reopened or exported")
	}
	// Export through the real Fyne save dialog back to the now-missing path.
	app.Preferences().SetString("fyne:fileDialogLastFolder", storage.NewFileURI(sourceDir).String())
	test.Tap(findButton(window.Content(), "Exportar GIF guardado…"))
	export := findButton(window.Canvas().Overlays().Top(), "Exportar GIF")
	if export.Disabled() {
		t.Fatal("archive export dialog is disabled")
	}
	test.Tap(export)
	deadline = time.Now().Add(time.Second)
	var exported []byte
	for time.Now().Before(deadline) {
		exported, err = os.ReadFile(file.Name())
		if err == nil && len(exported) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil || !bytes.Equal(exported, original) {
		t.Fatalf("exported GIF differs from the original: %v", err)
	}

}

type interruptedLCDDevice struct{ linuxKeyboard }

func (interruptedLCDDevice) uploadGIF([]byte, func(int, int)) error {
	return fmt.Errorf("missing page acknowledgement")
}
func TestInterruptedUploadKeepsPreviousArchive(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	original := savedLCDAnimation{Name: "previous.gif", ConfirmedAt: time.Now(), GIF: []byte("previous source")}
	if err := saveLocal(lcdBackupFile, original); err != nil {
		t.Fatal(err)
	}
	_, uploadErr, saveErr := uploadLCDWithBackup(interruptedLCDDevice{}, nil, []byte("new source"), "next.gif", nil)
	if uploadErr == nil || saveErr != nil {
		t.Fatal("upload failure must not create an archive")
	}
	var after savedLCDAnimation
	if err := loadLocal(lcdBackupFile, &after); err != nil || after.Name != original.Name || !bytes.Equal(after.GIF, original.GIF) {
		t.Fatalf("previous archive changed: %v", err)
	}
}
