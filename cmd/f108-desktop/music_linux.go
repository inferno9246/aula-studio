package main

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/inferno9246/aula-studio/internal/music"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

func (s *lightingStudio) musicPanel() fyne.CanvasObject {
	s.audio = music.New(&sync.Mutex{})
	board := newKeyboardPreview(s.board.keys, nil)
	source := widget.NewSelect([]string{"Audio del equipo", "Micrófono"}, nil)
	source.SetSelectedIndex(0)
	effect := widget.NewSelect(music.ForegroundNames(), nil)
	effect.SetSelectedIndex(1)
	background := widget.NewSelect(music.BackgroundNames(), nil)
	background.SetSelectedIndex(0)
	brightness := widget.NewSlider(0, 100)
	brightness.SetValue(100)
	gain := widget.NewSlider(.1, 4)
	gain.Step = .1
	gain.SetValue(1)
	config := func() music.Config {
		capture := "monitor"
		if source.SelectedIndex() == 1 {
			capture = "mic"
		}
		return music.Config{Fore: effect.SelectedIndex() + 1, Back: background.SelectedIndex(), Bright: int(brightness.Value), Gain: gain.Value, Source: capture}
	}
	started := time.Now()
	draw := func(levels [21]byte) {
		var colors keyColors
		for _, key := range music.KeyFrame(board.keys, config(), levels, time.Since(started)) {
			colors[key.LightIndex] = rgb(uint32(key.R)<<16 | uint32(key.G)<<8 | uint32(key.B))
		}
		board.setColors(colors)
	}
	example := [21]byte{5, 4, 4, 5, 3, 3, 2, 4, 3, 2, 3, 4, 4, 3, 2, 3, 3, 2, 1, 2, 1}
	brightValue, gainValue := widget.NewLabel("100 %"), widget.NewLabel("1.0×")
	change := func() {
		brightValue.SetText(fmt.Sprintf("%.0f %%", brightness.Value))
		gainValue.SetText(fmt.Sprintf("%.1f×", gain.Value))
		if s.musicStarted {
			s.audio.Update(config())
		} else {
			draw(example)
		}
	}
	effect.OnChanged, background.OnChanged = func(string) { change() }, func(string) { change() }
	brightness.OnChanged, gain.OnChanged = func(float64) { change() }, func(float64) { change() }
	status := wrappedLabel("Vista previa con una muestra de espectro.")
	button := widget.NewButtonWithIcon("Activar música", theme.MediaPlayIcon(), func() {
		if s.cancelMusic != nil {
			s.cancelMusic()
			return
		}
		if s.busy || !s.hasConfigTransport() {
			return
		}
		connection := s.active
		restore, err := s.lightingRestore()
		if err != nil && connection == cable {
			status.SetText(err.Error())
			return
		}
		s.overrideAutoProfile()
		ctx, cancel := context.WithCancel(s.ctx)
		s.cancelMusic, s.busy = cancel, true
		s.updateRGBView()
		rgbDone := s.rgbDone
		settings := config()
		s.updateActions()
		status.SetText("Abriendo fuente de audio…")
		go func() {
			if rgbDone != nil {
				<-rgbDone
			}
			var err error
			if connection == cable {
				err = s.audio.StartWired(ctx, settings, board.keys, restore)
			} else {
				err = s.audio.StartDesktop(ctx, settings)
			}
			s.onUI(func() {
				if err != nil {
					cancel()
					s.cancelMusic, s.busy = nil, false
					status.SetText(err.Error())
					s.updateActions()
					return
				}
				s.musicStarted = true
				s.pollMusic()
			})
		}()
	})
	button.Importance = widget.HighImportance
	s.pollMusic = func() {
		if !s.musicStarted {
			return
		}
		reading := s.audio.Status()
		if reading.Running {
			draw(reading.Levels)
			status.SetText(fmt.Sprintf("En directo · %d cuadros confirmados", reading.Acked))
			return
		}
		s.cancelMusic()
		s.musicStarted, s.busy, s.cancelMusic = false, false, nil
		draw(example)
		if reading.Error != "" {
			status.SetText(reading.Error)
		} else {
			status.SetText("Modo música detenido. Vista previa de ejemplo.")
		}
		s.updateActions()
	}
	restoreInfo := wrappedLabel("USB restaura la última iluminación aplicada desde la app al detenerse. Si aún no hay una, recupera el efecto 1.")
	s.availability = append(s.availability, func() {
		if s.cancelMusic != nil {
			button.SetText("Detener música")
			button.SetIcon(theme.MediaStopIcon())
			source.Disable()
		} else {
			button.SetText("Activar música")
			button.SetIcon(theme.MediaPlayIcon())
			source.Enable()
		}
		setActionEnabled(button, s.cancelMusic != nil || (s.hasConfigTransport() && !s.busy))
		visible(restoreInfo, s.active == cable)
	})
	draw(example)
	visual := card(container.NewBorder(heading("Visualizador", 18, foreground), status, nil, nil, board), 0)
	fields := container.NewVBox(
		heading("Música", 18, foreground), widget.NewSeparator(),
		heading("Audio", 13, muted), source,
		heading("Paleta", 13, muted), effect,
		heading("Fondo", 13, muted), background,
		container.NewBorder(nil, nil, heading("Brillo del fondo", 13, muted), brightValue), brightness,
		container.NewBorder(nil, nil, heading("Sensibilidad", 13, muted), gainValue), gain,
		restoreInfo,
	)
	controls := card(container.NewBorder(nil, button, nil, nil, container.NewVScroll(fields)), 290)

	return container.NewBorder(nil, nil, nil, controls, visual)
}

func (s *lightingStudio) lightingRestore() (func(*aula.Device) error, error) {
	restore, err := s.commonLightingRestore()
	if err != nil {
		return nil, err
	}
	return func(d *aula.Device) error { return restore(d) }, nil
}

func (s *lightingStudio) commonLightingRestore() (func(commonKeyboard) error, error) {
	last := savedLighting{}
	if err := loadLocal(lightingFile, &last); err != nil {
		return nil, err
	}
	if last.PerKey != nil {
		brightness := last.PerKey.Brightness
		table := make([]aula.KeyColor, 0, len(last.PerKey.Keys))
		for _, key := range s.board.keys {
			value, ok := last.PerKey.Keys[strconv.Itoa(int(key.LightIndex))]
			if !ok {
				continue
			}
			paint, err := parsePaint(value)
			if err != nil {
				return nil, fmt.Errorf("color guardado de la tecla %s: %w", key.Label, err)
			}
			table = append(table, aula.KeyColor{LightIndex: key.LightIndex, R: paint.R, G: paint.G, B: paint.B})
		}
		return func(d commonKeyboard) error { return d.SetPerKeyRGB(table, brightness) }, nil
	}
	config := aula.DefaultLightingConfig()
	if last.Effect != nil {
		config = *last.Effect
	}
	return func(d commonKeyboard) error { return d.SetLighting(config) }, nil
}

func (s *lightingStudio) finishAudio() {
	if s.audio != nil {
		s.audio.Stop()
	}
}
