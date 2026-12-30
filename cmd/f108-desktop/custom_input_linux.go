package main

import (
	"context"

	"fyne.io/fyne/v2/widget"
)

type effectInputWatch struct {
	connection string
	cancel     context.CancelFunc
}

func (s *lightingStudio) backgroundInputControls() (*widget.Check, *widget.Label) {
	status := wrappedLabel("Las pulsaciones se usan solo para la iluminación del Aula.")
	check := widget.NewCheck("Teclas del Aula en segundo plano", func(value bool) {
		if s.backgroundInput == value {
			return
		}
		s.backgroundInput = value
		for _, control := range s.backgroundChecks {
			control.SetChecked(value)
		}
		s.updateEffectInput()
	})
	check.SetChecked(s.backgroundInput)
	visible(status, s.backgroundInput)
	s.backgroundChecks = append(s.backgroundChecks, check)
	s.backgroundStatus = append(s.backgroundStatus, status)
	return check, status
}

func (s *lightingStudio) inputMessage(message string) {
	for _, label := range s.backgroundStatus {
		label.SetText(message)
		visible(label, s.backgroundInput)
	}
}

func (s *lightingStudio) updateEffectInput() {
	wanted := s.backgroundInput && s.hasConfigTransport() && (s.creatorTab || s.custom != nil)
	if watch := s.effectInput; watch != nil {
		if wanted && watch.connection == s.active {
			return
		}
		watch.cancel()
		s.effectInput = nil
	}
	if !wanted {
		if s.backgroundInput && !s.hasConfigTransport() {
			s.inputMessage("Conecta por cable o 2.4 GHz para recibir pulsaciones en segundo plano.")
		} else {
			s.inputMessage("Las pulsaciones se usan solo para iluminación del Aula.")
		}
		return
	}
	ctx, cancel := context.WithCancel(s.ctx)
	watch := &effectInputWatch{connection: s.active, cancel: cancel}
	s.effectInput = watch
	s.inputMessage("Abriendo las pulsaciones del Aula…")
	go func() {
		defer cancel()
		err := s.device.watchKeys(ctx, watch.connection == receiver, func() {
			s.onUI(func() {
				if s.effectInput == watch {
					s.inputMessage("Aula activo en segundo plano · lectura sin bloqueo.")
				}
			})
		}, func(index uint8) {
			s.onUI(func() {
				if s.effectInput != watch {
					return
				}
				if s.creatorTab && s.previewPress != nil {
					s.previewPress(index)
				}
				s.pressCustom(index)
			})
		})
		s.onUI(func() {
			if s.effectInput != watch {
				return
			}
			s.effectInput = nil
			if err != nil {
				s.inputMessage("Pulsaciones locales disponibles. No se pudo abrir el Aula: " + err.Error())
			}
		})
	}()
}
