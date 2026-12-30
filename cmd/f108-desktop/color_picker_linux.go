package main

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

type hsvColor struct{ h, s, v float64 }

func hsvFromRGB(c color.NRGBA, fallbackHue float64) hsvColor {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi, lo := max(r, g, b), min(r, g, b)
	delta := hi - lo
	result := hsvColor{h: fallbackHue, v: hi}
	if hi > 0 {
		result.s = delta / hi
	}
	if delta == 0 {
		return result
	}
	switch hi {
	case r:
		result.h = (g - b) / delta / 6
	case g:
		result.h = ((b-r)/delta + 2) / 6
	case b:
		result.h = ((r-g)/delta + 4) / 6
	}
	result.h -= math.Floor(result.h)
	return result
}

func (h hsvColor) rgb() color.NRGBA {
	hue := h.h - math.Floor(h.h)
	s, v := clampColor(h.s), clampColor(h.v)
	c := v * s
	x := c * (1 - math.Abs(math.Mod(hue*6, 2)-1))
	m := v - c
	var r, g, b float64
	switch int(hue * 6) {
	case 0:
		r, g = c, x
	case 1:
		r, g = x, c
	case 2:
		g, b = c, x
	case 3:
		g, b = x, c
	case 4:
		r, b = x, c
	case 5:
		r, b = c, x
	}
	return color.NRGBA{R: uint8(math.Round((r + m) * 255)), G: uint8(math.Round((g + m) * 255)), B: uint8(math.Round((b + m) * 255)), A: 255}
}

func clampColor(value float64) float64 { return max(0, min(1, value)) }

// colorField is either a saturation/value plane or a vertical hue slider.
// Its marker and numeric controls represent the same HSV state.
type colorField struct {
	widget.BaseWidget
	value   hsvColor
	hueOnly bool
	changed func(hsvColor)
}

func newColorField(hueOnly bool, changed func(hsvColor)) *colorField {
	field := &colorField{hueOnly: hueOnly, changed: changed}
	field.ExtendBaseWidget(field)
	return field
}
func (f *colorField) setValue(value hsvColor) {
	if f.value != value {
		f.value = value
		f.Refresh()
	}
}
func (f *colorField) pick(position fyne.Position) {
	size := f.Size()
	if size.Width <= 0 || size.Height <= 0 {
		return
	}
	x, y := clampColor(float64(position.X/size.Width)), clampColor(float64(position.Y/size.Height))
	value := f.value
	if f.hueOnly {
		value.h = min(y, math.Nextafter(1, 0))
	} else {
		value.s, value.v = x, 1-y
	}
	f.changed(value)
}
func (f *colorField) Tapped(event *fyne.PointEvent) { f.pick(event.Position) }
func (f *colorField) Dragged(event *fyne.DragEvent) { f.pick(event.Position) }
func (f *colorField) DragEnd()                      {}
func (f *colorField) CreateRenderer() fyne.WidgetRenderer {
	r := &colorFieldRenderer{field: f, hue: -1}
	r.surface = canvas.NewRasterWithPixels(func(x, y, w, h int) color.Color {
		if f.hueOnly {
			return (hsvColor{h: float64(y) / float64(max(1, h-1)), s: 1, v: 1}).rgb()
		}
		return (hsvColor{h: f.value.h, s: float64(x) / float64(max(1, w-1)), v: 1 - float64(y)/float64(max(1, h-1))}).rgb()
	})
	r.outer = canvas.NewCircle(color.Transparent)
	r.outer.StrokeWidth, r.outer.StrokeColor = 2, rgb(0x10141b)
	r.inner = canvas.NewCircle(color.Transparent)
	r.inner.StrokeWidth, r.inner.StrokeColor = 2, rgb(0xf8fafc)
	r.bar = canvas.NewRectangle(color.Transparent)
	r.bar.StrokeWidth, r.bar.StrokeColor = 2, rgb(0xf8fafc)
	if f.hueOnly {
		r.objects = []fyne.CanvasObject{r.surface, r.bar}
	} else {
		r.objects = []fyne.CanvasObject{r.surface, r.outer, r.inner}
	}
	return r
}

type colorFieldRenderer struct {
	field        *colorField
	surface      *canvas.Raster
	outer, inner *canvas.Circle
	bar          *canvas.Rectangle
	objects      []fyne.CanvasObject
	hue          float64
}

func (r *colorFieldRenderer) MinSize() fyne.Size {
	if r.field.hueOnly {
		return fyne.NewSize(24, 200)
	}
	return fyne.NewSize(260, 200)
}
func (r *colorFieldRenderer) Layout(size fyne.Size) {
	r.surface.Resize(size)
	r.placeMarker(size)
}
func (r *colorFieldRenderer) placeMarker(size fyne.Size) {
	value := r.field.value
	if r.field.hueOnly {
		y := float32(value.h) * size.Height
		r.bar.Resize(fyne.NewSize(size.Width, 6))
		r.bar.Move(fyne.NewPos(0, max(0, min(size.Height-6, y-3))))
		return
	}
	x, y := float32(value.s)*size.Width, float32(1-value.v)*size.Height
	x = max(7, min(size.Width-7, x))
	y = max(7, min(size.Height-7, y))
	r.outer.Resize(fyne.NewSize(16, 16))
	r.outer.Move(fyne.NewPos(x-8, y-8))
	r.inner.Resize(fyne.NewSize(12, 12))
	r.inner.Move(fyne.NewPos(x-6, y-6))
}
func (r *colorFieldRenderer) Refresh() {
	if !r.field.hueOnly && r.hue != r.field.value.h {
		r.hue = r.field.value.h
		r.surface.Refresh()
	}
	r.placeMarker(r.field.Size())
	if r.field.hueOnly {
		r.bar.Refresh()
	} else {
		r.outer.Refresh()
		r.inner.Refresh()
	}
}
func (r *colorFieldRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (*colorFieldRenderer) Destroy()                       {}

// A compact, clickable colour sample used for the recent-colour row.
type colorSwatch struct {
	widget.BaseWidget
	tint   color.NRGBA
	tapped func()
}

func newColorSwatch(tint color.NRGBA, tapped func()) *colorSwatch {
	s := &colorSwatch{tint: tint, tapped: tapped}
	s.ExtendBaseWidget(s)
	return s
}
func (s *colorSwatch) Tapped(*fyne.PointEvent) { s.tapped() }
func (s *colorSwatch) CreateRenderer() fyne.WidgetRenderer {
	rect := canvas.NewRectangle(s.tint)
	rect.CornerRadius = 4
	rect.StrokeColor = border
	rect.StrokeWidth = 1
	rect.SetMinSize(fyne.NewSize(28, 24))
	return widget.NewSimpleRenderer(rect)
}
