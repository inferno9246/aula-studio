package main

import (
	"context"
	"fmt"
	"image/color"
	"strconv"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/inferno9246/aula-studio/internal/effects"
	"github.com/inferno9246/aula-studio/internal/music"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

const effectsFile = "gui-effects.json"

type effectsLibrary struct {
	Effects []effects.Composition `json:"effects"`
}

type effectSession struct {
	composition effects.Composition
	origin      string
	started     time.Time
	presses     map[uint8]float64
	frames      chan []aula.KeyColor
	cancel      context.CancelFunc
	done        chan struct{}
	acked       atomic.Int64
	frame       effects.Frame
	bandPalette byte
}

func (s *lightingStudio) startCustom(composition effects.Composition, origin string) {
	s.startCustomPlayback(composition, origin, 0)
}

func (s *lightingStudio) chooseBandPlayback(composition effects.Composition, origin string) {
	if s.active != receiver || s.busy {
		return
	}
	palette := widget.NewSelect(music.ForegroundNames(), nil)
	palette.SetSelectedIndex(1)
	cfg, supported := receiverAlternative(composition)
	native := widget.NewCheck("Usar animación del teclado", nil)
	radioInfo := wrappedLabel("")
	paletteRow := widget.NewForm(widget.NewFormItem("Paleta de bandas", palette))
	native.OnChanged = func(value bool) {
		visible(paletteRow, !value)
		if value {
			radioInfo.SetText("Nativo · " + effectNames[cfg.Mode] + ". Versión adaptada a todo el teclado con el firmware del Aula. El proyecto conserva sus zonas y capas.")
		} else {
			radioInfo.SetText("El receptor representa el movimiento con 21 bandas de brillo. Usa USB para reproducir el RGB original por tecla.")
		}
	}
	native.SetChecked(supported)
	native.OnChanged(supported)
	visible(native, supported)
	content := container.NewVBox(native, radioInfo, paletteRow)
	dialog.ShowCustomConfirm("Reproducción · 2.4 GHz", "Reproducir", "Cancelar", content, func(ok bool) {
		if !ok || s.active != receiver || s.busy {
			return
		}
		if supported && native.Checked {
			s.playReceiverAlternative(cfg)
			return
		}
		s.startCustomPlayback(composition, origin, byte(palette.SelectedIndex()+1))
	}, s.window)
}

func (s *lightingStudio) startCustomPlayback(composition effects.Composition, origin string, bandPalette byte) {
	if s.busy || (bandPalette == 0 && s.active != cable) || (bandPalette != 0 && (s.active != receiver || bandPalette > 7)) {
		return
	}
	if err := composition.Validate(s.board.keys); err != nil {
		s.notice.SetText(err.Error())
		return
	}
	restore, err := s.commonLightingRestore()
	if err != nil {
		s.notice.SetText(err.Error())
		return
	}
	if origin != autoProfileOrigin {
		s.overrideAutoProfile()
	}
	ctx, cancel := context.WithCancel(s.ctx)
	session := &effectSession{composition: composition.Clone(), origin: origin, started: time.Now(), presses: make(map[uint8]float64), frames: make(chan []aula.KeyColor, 1), cancel: cancel, done: make(chan struct{}), bandPalette: bandPalette}
	s.custom, s.busy = session, true
	s.updateEffectInput()
	s.updateRGBView()
	rgbDone := s.rgbDone
	s.updateActions()
	transport := "USB"
	if bandPalette != 0 {
		transport = "2.4 GHz · 21 bandas"
	}
	s.notice.SetText("Reproduciendo «" + composition.Name + "» por " + transport)
	s.pollCustom(time.Now())
	version := s.connectionVersion
	go func() {
		defer close(session.done)
		defer cancel()
		if rgbDone != nil {
			select {
			case <-rgbDone:
			case <-ctx.Done():
			}
		}
		var err error
		if ctx.Err() == nil {
			ack := func() { session.acked.Add(1) }
			if bandPalette != 0 {
				err = s.device.streamBands(ctx, session.frames, s.board.keys, bandPalette, restore, ack)
			} else {
				err = s.device.streamRGB(ctx, session.frames, func(d *aula.Device) error { return restore(d) }, ack)
			}
		}
		s.onUI(func() {
			if s.custom != session {
				return
			}
			s.custom, s.busy = nil, false
			if session.origin == autoProfileOrigin && s.automatic != nil {
				if err != nil {
					s.automatic.streamed = false
					s.automatic.setStatus("Efecto automático detenido: " + err.Error())
				} else {
					s.automatic.setStatus("Reproducción automática detenida")
				}
			}
			s.updateEffectInput()
			if err != nil {
				s.notice.SetText("Efecto detenido: " + err.Error())
			} else if version == s.connectionVersion {
				s.notice.SetText("Efecto detenido. Iluminación restaurada.")
			}
			s.updateControls()
			s.updateRGBView()
		})
	}()
}

func (s *lightingStudio) stopCustom() {
	if s.custom != nil {
		s.custom.cancel()
	}
}
func (s *lightingStudio) stopCustomManually() {
	if s.custom != nil && s.custom.origin == autoProfileOrigin {
		s.overrideAutoProfile()
	}
	s.stopCustom()
}
func (s *lightingStudio) finishCustom() {
	if session := s.custom; session != nil {
		session.cancel()
		select {
		case <-session.done:
		case <-time.After(4 * time.Second):
		}
	}
}

func (s *lightingStudio) pollCustom(now time.Time) {
	if session := s.custom; session != nil {
		elapsed := now.Sub(session.started).Seconds()
		for index, at := range session.presses {
			if elapsed-at > effects.MaxReactiveDuration {
				delete(session.presses, index)
			}
		}
		session.frame = effects.Render(session.composition, s.board.keys, elapsed, session.presses)
		frame := session.frame.KeyColors(s.board.keys)
		if session.bandPalette != 0 {
			levels := music.BandLevels(s.board.keys, frame)
			for _, key := range music.KeyFrame(s.board.keys, music.Config{Fore: int(session.bandPalette), Back: 0, Bright: 100}, levels, now.Sub(session.started)) {
				session.frame[key.LightIndex] = effects.RGB{key.R, key.G, key.B}
			}
		}
		if s.lightingTab {
			s.board.setColors(visualFrame(session.frame))
			label := "Efecto propio en directo"
			if session.bandPalette != 0 {
				label = "Vista estimada · 21 bandas"
			}
			s.source.SetText(label + " · " + session.composition.Name)
		}
		select {
		case session.frames <- frame:
		default:
			select {
			case <-session.frames:
			default:
			}
			select {
			case session.frames <- frame:
			default:
			}
		}
	}
	if s.pollEditor != nil {
		s.pollEditor(now)
	}
	if s.pollProfiles != nil {
		s.pollProfiles(now)
	}
}

func (s *lightingStudio) pressCustom(index uint8) {
	if s.custom != nil {
		s.custom.presses[index] = time.Since(s.custom.started).Seconds()
	}
}

func visualFrame(frame effects.Frame) keyColors {
	var out keyColors
	for i, v := range frame {
		out[i] = color.NRGBA{R: v[0], G: v[1], B: v[2], A: 255}
	}
	return out
}

func (s *lightingStudio) applyCustomFrame(frame effects.Frame) {
	if s.busy || !s.hasConfigTransport() {
		return
	}
	s.overrideAutoProfile()
	colors := frame.KeyColors(s.board.keys)
	saved := savedPerKey{Brightness: 5, Keys: make(map[string]string, len(colors))}
	for _, key := range colors {
		saved.Keys[strconv.Itoa(int(key.LightIndex))] = fmt.Sprintf("#%02X%02X%02X", key.R, key.G, key.B)
	}
	s.runOperation("Guardando fotograma RGB…", func(connection string) (string, error) {
		if err := s.device.applyPerKey(connection, colors, 5); err != nil {
			return "", err
		}
		if err := saveLocal(lightingFile, savedLighting{PerKey: &saved}); err != nil {
			return "", err
		}
		if err := saveLocal(perKeyFile, saved); err != nil {
			return "", err
		}
		return "Fotograma guardado en el Aula.", nil
	})
}
