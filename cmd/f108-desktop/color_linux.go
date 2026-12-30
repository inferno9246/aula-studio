package main

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func parsePaint(text string) (color.NRGBA, error) {
	text = strings.TrimPrefix(strings.TrimSpace(text), "#")
	if len(text) != 6 {
		return color.NRGBA{}, fmt.Errorf("Escribe seis dígitos RGB, por ejemplo #29B8F3")
	}
	value, err := strconv.ParseUint(text, 16, 24)
	if err != nil {
		return color.NRGBA{}, fmt.Errorf("Usa dígitos hexadecimales de 0 a 9 y de A a F")
	}
	return rgb(uint32(value)), nil
}

func paintHex(c color.NRGBA) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

func (s *lightingStudio) chooseColor() {
	showPaintDialog(s.window, s.paint, func(paint color.NRGBA) {
		s.paint = paint
		if s.perKey {
			if s.paintAll {
				for _, key := range s.board.keys {
					s.draft[key.LightIndex] = paint
				}
			} else if s.selectedPaintKey != 0 {
				s.draft[s.selectedPaintKey] = paint
			}
		}
		s.editPreview()
	})
}

// Recent colours are shared by the selector in Illumination, Create and Profiles.
var recentPaintColors []color.NRGBA

func rememberPaint(c color.NRGBA) {
	next := []color.NRGBA{c}
	for _, previous := range recentPaintColors {
		if previous != c && len(next) < 8 {
			next = append(next, previous)
		}
	}
	recentPaintColors = next
}

func showPaintDialog(window fyne.Window, initial color.NRGBA, apply func(color.NRGBA)) {
	value := hsvFromRGB(initial, 0)
	hex := widget.NewEntry()
	hex.SetPlaceHolder("#RRGGBB")
	invalid := wrappedLabel("")
	confirm := widget.NewButton("Usar color", nil)
	confirm.Importance = widget.HighImportance
	updating := false
	var rgbEntries, hsvEntries [3]*widget.Entry
	var plane, hue *colorField
	before, after := canvas.NewRectangle(initial), canvas.NewRectangle(initial)
	for _, sample := range []*canvas.Rectangle{before, after} {
		sample.SetMinSize(fyne.NewSize(92, 36))
		sample.CornerRadius = 6
		sample.StrokeColor = border
		sample.StrokeWidth = 1
	}
	setError := func(err error) {
		if err == nil {
			invalid.SetText("")
			visible(invalid, false)
			setActionEnabled(confirm, true)
		} else {
			visible(invalid, true)
			invalid.SetText(err.Error())
			setActionEnabled(confirm, false)
		}
	}
	render := func(next hsvColor, source string) {
		value = next
		updating = true
		paint := value.rgb()
		plane.setValue(value)
		hue.setValue(value)
		if source != "hex" {
			hex.SetText(paintHex(paint))
		}
		if source != "rgb" {
			for i, n := range []uint8{paint.R, paint.G, paint.B} {
				rgbEntries[i].SetText(strconv.Itoa(int(n)))
			}
		}
		if source != "hsv" {
			for i, n := range []int{int(value.h * 360), int(value.s*100 + .5), int(value.v*100 + .5)} {
				hsvEntries[i].SetText(strconv.Itoa(n))
			}
		}
		after.FillColor = paint
		after.Refresh()
		setError(nil)
		updating = false
	}
	plane = newColorField(false, func(next hsvColor) { render(next, "") })
	hue = newColorField(true, func(next hsvColor) { render(next, "") })
	parseValues := func(entries [3]*widget.Entry, limits [3]int) ([3]int, error) {
		var values [3]int
		for i, e := range entries {
			n, err := strconv.Atoi(strings.TrimSpace(e.Text))
			if err != nil || n < 0 || n > limits[i] {
				return values, fmt.Errorf("Valor fuera de rango (0–%d)", limits[i])
			}
			values[i] = n
		}
		return values, nil
	}
	makeFields := func(labels []string, fields *[3]*widget.Entry, onChange func(string)) fyne.CanvasObject {
		objects := make([]fyne.CanvasObject, 0, 3)
		for i, label := range labels {
			field := widget.NewEntry()
			field.OnChanged = onChange
			fields[i] = field
			objects = append(objects, container.NewVBox(heading(label, 12, muted), field))
		}
		return container.NewGridWithColumns(3, objects...)
	}
	rgbRow := makeFields([]string{"R · 0–255", "G · 0–255", "B · 0–255"}, &rgbEntries, func(string) {
		if updating {
			return
		}
		n, err := parseValues(rgbEntries, [3]int{255, 255, 255})
		if err != nil {
			setError(err)
			return
		}
		render(hsvFromRGB(color.NRGBA{R: uint8(n[0]), G: uint8(n[1]), B: uint8(n[2]), A: 255}, value.h), "rgb")
	})
	hsvRow := makeFields([]string{"H · 0–360°", "S · 0–100 %", "V · 0–100 %"}, &hsvEntries, func(string) {
		if updating {
			return
		}
		n, err := parseValues(hsvEntries, [3]int{360, 100, 100})
		if err != nil {
			setError(err)
			return
		}
		render(hsvColor{h: float64(n[0]%360) / 360, s: float64(n[1]) / 100, v: float64(n[2]) / 100}, "hsv")
	})
	hex.OnChanged = func(text string) {
		if updating {
			return
		}
		candidate, err := parsePaint(text)
		if err != nil {
			setError(err)
			return
		}
		render(hsvFromRGB(candidate, value.h), "hex")
	}
	var colors []fyne.CanvasObject
	for _, c := range recentPaintColors {
		tint := c
		colors = append(colors, newColorSwatch(tint, func() { render(hsvFromRGB(tint, value.h), "") }))
	}
	if len(colors) < 8 {
		for _, c := range []uint32{0xffffff, 0x000000, 0xff0000, 0xffb000, 0x00ff50, 0x00c8ff, 0x215dff, 0xe000ff} {
			if len(colors) == 8 {
				break
			}
			tint := rgb(c)
			colors = append(colors, newColorSwatch(tint, func() { render(hsvFromRGB(tint, value.h), "") }))
		}
	}
	spectrum := container.NewBorder(nil, nil, nil, hue, plane)
	previews := container.NewGridWithColumns(2, container.NewVBox(heading("Anterior", 12, muted), before), container.NewVBox(heading("Nuevo", 12, muted), after))
	content := container.NewVBox(spectrum, previews, container.NewBorder(nil, nil, heading("HEX", 13, muted), nil, hex), rgbRow, hsvRow, heading("Colores rápidos y recientes", 12, muted), container.NewGridWithColumns(8, colors...), invalid)
	picker := dialog.NewCustomWithoutButtons("Seleccionar color", content, window)
	confirm.OnTapped = func() {
		if confirm.Disabled() {
			return
		}
		selected := value.rgb()
		rememberPaint(selected)
		apply(selected)
		picker.Hide()
	}
	hex.OnSubmitted = func(string) { confirm.OnTapped() }
	picker.SetButtons([]fyne.CanvasObject{widget.NewButton("Cancelar", picker.Hide), confirm})
	render(value, "")
	picker.Resize(fyne.NewSize(460, 485))
	picker.Show()
}
