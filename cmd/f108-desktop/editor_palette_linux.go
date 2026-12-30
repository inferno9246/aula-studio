package main

import (
	"fmt"
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/inferno9246/aula-studio/internal/effects"
)

func defaultMulticolorPalette() []effects.RGB {
	return []effects.RGB{{244, 55, 107}, {244, 155, 46}, {91, 217, 137}, {44, 180, 235}, {136, 91, 236}}
}

func (e *customEditor) editLayerPalette() {
	colors := slices.Clone(e.layer().Palette)
	if len(colors) < 2 {
		colors = defaultMulticolorPalette()
	}
	rows := container.NewVBox()
	var refresh func()
	add := widget.NewButton("Añadir color", func() {
		if len(colors) < 8 {
			colors = append(colors, colors[len(colors)-1])
			refresh()
		}
	})
	refresh = func() {
		rows.Objects = nil
		for i, value := range colors {
			index := i
			swatch := canvas.NewRectangle(toNRGBA(value))
			swatch.SetMinSize(fyne.NewSize(28, 24))
			swatch.CornerRadius = 4
			pick := widget.NewButton(paintHex(toNRGBA(value)), func() {
				showPaintDialog(e.studio.window, toNRGBA(colors[index]), func(c color.NRGBA) { colors[index] = effects.RGB{c.R, c.G, c.B}; refresh() })
			})
			remove := widget.NewButton("Quitar", func() {
				if len(colors) > 2 {
					colors = slices.Delete(colors, index, index+1)
					refresh()
				}
			})
			setActionEnabled(remove, len(colors) > 2)
			rows.Add(container.NewBorder(nil, nil, container.NewHBox(widget.NewLabel(fmt.Sprintf("%d", i+1)), swatch), remove, pick))
		}
		rows.Refresh()
		setActionEnabled(add, len(colors) < 8)
	}
	refresh()
	dialog.ShowCustomConfirm("Paleta multicolor", "Usar paleta", "Cancelar", container.NewVBox(wrappedLabel("Los colores se interpolan en el orden de la lista. Puedes seleccionar de 2 a 8."), rows, add), func(ok bool) {
		if ok {
			e.layer().Palette = slices.Clone(colors)
			e.layer().ColorMode = effects.ColorPalette
			e.changed()
			e.refresh()
		}
	}, e.studio.window)
}
