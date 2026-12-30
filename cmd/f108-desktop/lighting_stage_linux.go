package main

import (
	"image"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

// Keep the drawing surface separate from the animated keyboard. The grid is
// rasterized on resize, never on HID frame updates.
func studioStage(board *keyboardPreview) fyne.CanvasObject {
	surface := canvas.NewRaster(func(w, h int) image.Image {
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				dx, dy := (2*x-w)*100/max(1, w), (2*y-h)*100/max(1, h)
				strength := max(0, 100-(dx*dx+dy*dy)/100)
				c := mix(rgb(0x12161a), rgb(0x222b32), strength, 100)
				if (x-w/2)%20 == 0 && (y-h/2)%20 == 0 {
					c = mix(c, muted, 19, 100)
				}
				img.SetNRGBA(x, y, c)
			}
		}
		return img
	})
	return container.NewStack(surface, inset(board, 12))
}

// A shortcut only edits the preview. The existing Apply action commits it.
func (s *lightingStudio) quickLighting(mode *widget.Select, library *widget.Button) fyne.CanvasObject {
	looks := []struct {
		label  string
		mode   aula.LightingMode
		paint  uint32
		colors []uint32
	}{
		{"Onda", aula.ModeRolling, 0, []uint32{0x63dec1, 0x5ecbed, 0x808af7, 0xc285ed, 0xe67799, 0xec996e}},
		{"Respiración", aula.ModeBreath, 0x56ddce, []uint32{0x194842, 0x2a8579, 0x56ddce, 0x56ddce, 0x2a8579, 0x194842}},
		{"Onda central", aula.ModeOutward, 0, []uint32{0x63dec1, 0x808af7, 0xec996e, 0xec996e, 0x808af7, 0x63dec1}},
		{"Fijo", aula.ModeStatic, 0xd0e2ff, []uint32{0xd0e2ff, 0xd0e2ff, 0xd0e2ff, 0xd0e2ff, 0xd0e2ff, 0xd0e2ff}},
	}
	buttons := container.NewGridWithColumns(len(looks))
	for _, look := range looks {
		button := widget.NewButton(look.label, func() {
			if s.busy {
				return
			}
			if s.perKey {
				s.selectEditor(false)
			}
			if look.paint != 0 {
				s.paint = rgb(look.paint)
			}
			s.multicolor.SetChecked(look.paint == 0)
			mode.SetSelectedIndex(int(look.mode))
			if look.mode == aula.ModeOutward {
				s.brightnessSlider.SetValue(5)
				s.speedSlider.SetValue(3)
			}
			s.editPreview()
		})
		spectrum := container.NewGridWithColumns(len(look.colors))
		for _, value := range look.colors {
			swatch := canvas.NewRectangle(rgb(value))
			swatch.CornerRadius = 2
			swatch.SetMinSize(fyne.NewSize(4, 4))
			spectrum.Add(swatch)
		}
		buttons.Add(container.NewVBox(button, inset(spectrum, 2)))
		s.availability = append(s.availability, func() { setActionEnabled(button, !s.busy) })
	}
	return card(container.NewVBox(container.NewBorder(nil, nil, heading("Accesos rápidos", 16, foreground), library), buttons), 0)
}
