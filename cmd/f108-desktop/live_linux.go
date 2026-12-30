package main

import (
	"context"
	"time"

	"github.com/inferno9246/aula-studio/pkg/aula"
)

func (s *lightingStudio) toggleRGBView() {
	s.liveRGB = !s.liveRGB
	s.snapshot = false
	s.updateRGBView()
	s.updateControls()
	s.drawPreview(time.Now())
}

func (s *lightingStudio) showAppliedRGB(connection string) {
	if connection == cable {
		s.onUI(func() {
			if s.active == cable {
				s.liveRGB = true
				s.snapshot = false
				s.updateControls()
			}
		})
	}
}

// While sampling, only the USB configuration interface is held. Closing the
// reader before any write keeps the keyboard's feature transactions in order.
func (s *lightingStudio) updateRGBView() {
	watching := s.liveRGB && s.active == cable && s.lightingTab && !s.busy
	if !watching {
		if s.cancelRGB != nil {
			s.cancelRGB()
			s.cancelRGB = nil
		}
		return
	}
	if s.rgbDone != nil {
		select {
		case <-s.rgbDone:
		default:
			return
		}
	}
	ctx, cancel := context.WithCancel(s.ctx)
	done := make(chan struct{})
	s.cancelRGB, s.rgbDone = cancel, done
	go func() {
		defer close(done)
		err := s.device.watchRGB(ctx, func(colors []aula.KeyColor) {
			s.onUI(func() {
				if ctx.Err() != nil {
					return
				}
				var frame keyColors
				for _, key := range colors {
					frame[key.LightIndex] = rgb(uint32(key.R)<<16 | uint32(key.G)<<8 | uint32(key.B))
				}
				if !s.snapshot {
					s.snapshot = true
					s.updateControls()
				}
				s.board.setColors(frame)
			})
		})
		if err != nil && ctx.Err() == nil {
			s.onUI(func() {
				if ctx.Err() == nil && s.rgbDone == done {
					s.toggleRGBView()
					s.notice.SetText("RGB en vivo se interrumpió: " + err.Error())
				}
			})
		}
	}()
}
