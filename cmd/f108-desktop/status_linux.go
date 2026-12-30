package main

import (
	"errors"
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/inferno9246/aula-studio/pkg/aula"
)

var clockGlyph = theme.NewThemedResource(fyne.NewStaticResource("lcd-clock.svg", []byte(
	`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#fff" d="M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20zm0 2a8 8 0 1 1 0 16 8 8 0 0 1 0-16zm-1 2h2v5.6l3.2 2-1 1.7-4.2-2.6z"/></svg>`)))

var batteryGlyph = theme.NewThemedResource(fyne.NewStaticResource("keyboard-battery.svg", []byte(
	`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#fff" d="M3 6h17v3h2v6h-2v3H3zm2 2v8h13V8zm1 1h7v6H6z"/></svg>`)))

type studioStatus struct {
	battery, clock *widget.Label
	level          int
	batteryReading savedBattery
	batteryRetryAt time.Time
	batteryRetries int
	lastClock      time.Time
}

func (s *lightingStudio) statusBar() fyne.CanvasObject {
	s.status.battery = widget.NewLabel("")
	s.status.clock = widget.NewLabel("")
	var saved savedClock
	if loadLocal(clockFile, &saved) == nil {
		s.status.lastClock = saved.SyncedAt
	}
	_ = loadLocal(batteryFile, &s.status.batteryReading)
	s.refreshStatus(time.Now())
	fixed := func(content fyne.CanvasObject, width float32) fyne.CanvasObject {
		space := canvas.NewRectangle(color.Transparent)
		space.SetMinSize(fyne.NewSize(width, 0))
		return container.NewStack(space, content)
	}
	s.connectionLight = canvas.NewCircle(muted)
	dot := canvas.NewRectangle(color.Transparent)
	dot.SetMinSize(fyne.NewSize(9, 9))
	s.connection.Alignment = fyne.TextAlignLeading
	s.connection.TextStyle.Bold = true
	s.statusRow = container.NewHBox(container.NewCenter(container.NewStack(dot, s.connectionLight)), s.connection, widget.NewSeparator(), widget.NewIcon(clockGlyph), fixed(s.status.clock, 120), widget.NewSeparator(), widget.NewIcon(batteryGlyph), s.status.battery)
	return s.statusRow
}

func (s *lightingStudio) refreshStatus(now time.Time) {
	if s.status.clock == nil {
		return
	}
	clock := "LCD —"
	if s.active != "" && !s.status.lastClock.IsZero() {
		clock = "LCD " + now.In(s.status.lastClock.Location()).Format("15:04") + " aprox."
	}
	battery := "— %"
	reading := s.status.batteryReading
	source := reading.Source
	if source == "" {
		source = receiver
	}
	if !reading.ReadAt.IsZero() && reading.Level >= 0 && reading.Level <= 100 {
		origin := map[string]string{receiver: "2.4", cable: "USB", bluetooth: "BT"}[source]
		battery = fmt.Sprintf("%d %% · %s ant.", reading.Level, origin)
		if s.active == source && now.Sub(reading.ReadAt) < 2*time.Minute {
			battery = fmt.Sprintf("%d %%", reading.Level)
			if source == cable {
				switch reading.Charge {
				case "Charging":
					battery = fmt.Sprintf("%d %% · cargando", reading.Level)
				case "Full":
					battery = fmt.Sprintf("%d %% · completa", reading.Level)
				case "Discharging":
					battery = fmt.Sprintf("%d %% · batería", reading.Level)
				case "Not charging":
					battery = fmt.Sprintf("%d %% · sin carga", reading.Level)
				}
			}
		}
	}
	if s.status.clock.Text != clock {
		s.status.clock.SetText(clock)
	}
	if s.status.battery.Text != battery {
		s.status.battery.SetText(battery)
	}
}

func (s *lightingStudio) pollBattery(explicit bool) {
	if s.active == "" || s.busy || s.cancelMusic != nil {
		return
	}
	s.status.batteryRetryAt = time.Time{}
	version, connection := s.connectionVersion, s.active
	s.busy = true
	if explicit {
		s.notice.SetText("Consultando batería…")
	}
	s.updateActions()
	go func() {
		var power aula.PowerReading
		var err error
		if connection == receiver {
			power.Level, err = s.device.battery()
		} else {
			power, err = s.device.power(connection)
		}
		reading := savedBattery{Level: power.Level, Source: connection, Charge: power.Charge, ReadAt: time.Now()}
		if err == nil {
			_ = saveLocal(batteryFile, reading)
		}
		s.onUI(func() {
			s.busy = false
			if version == s.connectionVersion {
				if err == nil {
					s.status.batteryReading = reading
					s.status.batteryRetries = 2
					s.status.batteryRetryAt = time.Now().Add(60 * time.Second)
				} else if !explicit && connection != cable && s.status.batteryRetries > 0 {
					s.status.batteryRetries--
					s.status.batteryRetryAt = time.Now().Add(5 * time.Second)
				}
				if explicit {
					switch {
					case err == nil:
						s.notice.SetText(fmt.Sprintf("Batería del Aula · %d %% (%s)", power.Level, connection))
					case errors.Is(err, aula.ErrPowerUnavailable):
						s.notice.SetText("El Aula no expone batería ni carga por esta conexión. Se conserva la última lectura.")
					case errors.Is(err, aula.ErrNoACK):
						s.notice.SetText("El teclado no respondió. Pulsa una tecla y reintenta.")
					default:
						s.notice.SetText(err.Error())
					}
				}
			}
			s.refreshStatus(time.Now())
			s.updateActions()
		})
	}()
}

func (s *lightingStudio) syncDeviceClock() {
	stamp := time.Now()
	version := s.connectionVersion
	s.runOperation("Sincronizando reloj…", func(connection string) (string, error) {
		if err := s.device.syncClock(connection, stamp); err != nil {
			return "", err
		}
		s.onUI(func() {
			if s.connectionVersion == version {
				s.status.lastClock = stamp
				s.refreshStatus(time.Now())
			}
		})
		if err := saveLocal(clockFile, savedClock{SyncedAt: stamp}); err != nil {
			return "", fmt.Errorf("reloj sincronizado. Error al guardar la referencia local: %w", err)
		}
		return "Reloj sincronizado.", nil
	})
}
