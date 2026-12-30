package main

import (
	"context"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/godbus/dbus/v5"
)

const studioBusName = "io.github.parsiya.f108_pro"
const studioBusPath = dbus.ObjectPath("/io/github/parsiya/f108_pro")

// The launcher should bring back the existing window instead of starting a
// second HID writer when Studio is already active in the background.
func activateExisting(bus *dbus.Conn) bool {
	if bus == nil {
		return false
	}
	reply, err := bus.RequestName(studioBusName, dbus.NameFlagDoNotQueue)
	if err != nil {
		return false
	}
	if reply == dbus.RequestNameReplyExists {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		return bus.Object(studioBusName, studioBusPath).CallWithContext(ctx, studioBusName+".Show", 0).Err == nil
	}
	return false
}

func trayAvailable(bus *dbus.Conn) bool {
	if bus == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	var value dbus.Variant
	err := bus.Object("org.kde.StatusNotifierWatcher", "/StatusNotifierWatcher").CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, "org.kde.StatusNotifierWatcher", "IsStatusNotifierHostRegistered").Store(&value)
	registered, _ := value.Value().(bool)
	return err == nil && registered
}

func (s *lightingStudio) setupTray(app fyne.App, bus *dbus.Conn) {
	w := s.window
	reveal := func() { w.Show(); w.RequestFocus() }
	if bus != nil {
		_ = bus.ExportMethodTable(map[string]interface{}{
			"Show": func() *dbus.Error { fyne.Do(reveal); return nil },
		}, studioBusPath, studioBusName)
	}
	quit := func() {
		if s.uploadingLCD {
			reveal()
			s.notice.SetText("Espera a que finalice el envío del GIF para cerrar la ventana.")
			return
		}
		// The tray keeps the driver running after the last window closes.
		// Quit the application so ShowAndRun returns and the HID workers finish.
		app.Quit()
	}
	tray, ok := app.(desktop.App)
	if !ok || !trayAvailable(bus) {
		w.SetCloseIntercept(quit)
		return
	}
	hide := func() {
		if s.endRecording != nil {
			s.endRecording()
		}
		w.Hide()
	}
	closeToTray := app.Preferences().BoolWithFallback("closeToTray", true)
	preference := fyne.NewMenuItem("", nil)
	refreshPreference := func() {
		preference.Label = "Al cerrar: salir de Studio"
		if closeToTray {
			preference.Label = "Al cerrar: enviar a bandeja"
		}
	}
	refreshPreference()
	var menu *fyne.Menu
	preference.Action = func() {
		closeToTray = !closeToTray
		refreshPreference()
		app.Preferences().SetBool("closeToTray", closeToTray)
		menu.Refresh()
	}
	exit := fyne.NewMenuItem("Salir de AULA Studio", quit)
	exit.IsQuit = true
	stop := fyne.NewMenuItem("Detener efecto", s.stopCustomManually)
	stop.Disabled = true
	s.availability = append(s.availability, func() {
		disabled := s.custom == nil
		if stop.Disabled != disabled {
			stop.Disabled = disabled
			menu.Refresh()
		}
	})
	menu = fyne.NewMenu("AULA Studio",
		fyne.NewMenuItem("Mostrar Studio", reveal),
		fyne.NewMenuItem("Ocultar ventana", hide),
		stop,
		fyne.NewMenuItemSeparator(), preference, exit)
	tray.SetSystemTrayMenu(menu)
	tray.SetSystemTrayIcon(aulaLogo)
	tray.SetSystemTrayWindow(w)
	s.hideToTray = func() {
		if trayAvailable(bus) {
			hide()
		} else {
			s.notice.SetText("La sesión no tiene una bandeja activa. Minimiza la ventana desde el escritorio.")
		}
	}
	w.SetCloseIntercept(func() {
		if closeToTray && trayAvailable(bus) {
			hide()
			return
		}
		quit()
	})
}
