package main

import (
	"context"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/theme"
	"github.com/godbus/dbus/v5"

	"github.com/inferno9246/aula-studio/internal/keylayout"
)

func main() {
	bus, _ := dbus.SessionBus()
	if activateExisting(bus) {
		return
	}
	keys, err := keylayout.Keys()
	if err != nil {
		log.Fatal(err)
	}
	if err := ensureFortniteProfile(keys); err != nil {
		log.Printf("Perfil Fortnite: %v", err)
	}
	desktop := app.NewWithID("io.github.parsiya.f108-pro")
	desktop.SetIcon(aulaLogo)
	desktop.Settings().SetTheme(desktopTheme{Theme: theme.DefaultTheme()})
	window := desktop.NewWindow("AULA Studio · F108 Pro")
	window.SetIcon(aulaLogo)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	studio := newLightingStudio(ctx, window, keys, linuxKeyboard{})
	studio.setupTray(desktop, bus)
	window.SetContent(studio.content())
	window.Resize(fyne.NewSize(1220, 760))
	window.CenterOnScreen()

	window.SetOnClosed(cancel)
	go studio.updateLoop()
	window.ShowAndRun()
	cancel()
	studio.finishAudio()
	studio.finishCustom()
	studio.finishAutomaticProfiles()
}
