package main

import (
	"image/color"
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"github.com/inferno9246/aula-studio/internal/keylayout"
)

const boardWidth, boardHeight = 792, 240

type keyColors [256]color.NRGBA

type keyboardPreview struct {
	widget.BaseWidget
	keys                  []keylayout.Key
	colors                keyColors
	selected              uint8
	allSelected           bool
	selectedKeys          []uint8
	minWidth              float32
	tapKey                func(keylayout.Key)
	dragKey, secondaryKey func(keylayout.Key)
	dragVisited           map[uint8]bool
	areaEnabled           func() bool
	areaSelect            func([]uint8)
	areaStart, areaEnd    fyne.Position
	areaActive            bool
}

func newKeyboardPreview(keys []keylayout.Key, tapKey func(keylayout.Key)) *keyboardPreview {
	board := &keyboardPreview{keys: keys, tapKey: tapKey}
	board.ExtendBaseWidget(board)
	return board
}

func (b *keyboardPreview) setColors(colors keyColors) {
	if b.colors != colors {
		b.colors = colors
		b.Refresh()
	}
}

func (b *keyboardPreview) setSelection(index uint8, all bool) {
	if b.selected != index || b.allSelected != all || len(b.selectedKeys) > 0 {
		b.selected, b.allSelected = index, all
		b.selectedKeys = nil
		b.Refresh()
	}
}

func (b *keyboardPreview) setSelectedKeys(indices []uint8, all bool) {
	if b.selected != 0 || b.allSelected != all || !slices.Equal(b.selectedKeys, indices) {
		b.selected, b.allSelected = 0, all
		b.selectedKeys = slices.Clone(indices)
		b.Refresh()
	}
}

func (b *keyboardPreview) keyAt(position fyne.Position) (keylayout.Key, bool) {
	origin, scale := boardGeometry(b.Size())
	if scale == 0 {
		return keylayout.Key{}, false
	}
	x, y := (position.X-origin.X)/scale+5, (position.Y-origin.Y)/scale+32
	for _, key := range b.keys {
		r := key.Rect
		if x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H {
			return key, true
		}
	}
	return keylayout.Key{}, false
}
func (b *keyboardPreview) Tapped(event *fyne.PointEvent) {
	if key, ok := b.keyAt(event.Position); ok && b.tapKey != nil {
		b.tapKey(key)
	}
}
func (b *keyboardPreview) TappedSecondary(event *fyne.PointEvent) {
	if key, ok := b.keyAt(event.Position); ok && b.secondaryKey != nil {
		b.secondaryKey(key)
	}
}
func (b *keyboardPreview) Dragged(event *fyne.DragEvent) {
	if b.areaEnabled != nil && b.areaEnabled() {
		if !b.areaActive {
			b.areaStart = fyne.NewPos(event.Position.X-event.Dragged.DX, event.Position.Y-event.Dragged.DY)
			b.areaActive = true
		}
		b.areaEnd = event.Position
		b.Refresh()
		return
	}
	if b.dragKey == nil {
		return
	}
	if b.dragVisited == nil {
		b.dragVisited = make(map[uint8]bool)
	}
	if key, ok := b.keyAt(event.Position); ok && !b.dragVisited[key.LightIndex] {
		b.dragVisited[key.LightIndex] = true
		b.dragKey(key)
	}
}
func (b *keyboardPreview) DragEnd() {
	b.dragVisited = nil
	if !b.areaActive {
		return
	}
	b.areaActive = false
	origin, scale := boardGeometry(b.Size())
	if scale > 0 && b.areaSelect != nil {
		left, right := min(b.areaStart.X, b.areaEnd.X), max(b.areaStart.X, b.areaEnd.X)
		top, bottom := min(b.areaStart.Y, b.areaEnd.Y), max(b.areaStart.Y, b.areaEnd.Y)
		var indices []uint8
		for _, key := range b.keys {
			x := origin.X + (key.Rect.X-5+key.Rect.W/2)*scale
			y := origin.Y + (key.Rect.Y-32+key.Rect.H/2)*scale
			if x >= left && x <= right && y >= top && y <= bottom {
				indices = append(indices, key.LightIndex)
			}
		}
		b.areaSelect(indices)
	}
	b.Refresh()
}

func (b *keyboardPreview) CreateRenderer() fyne.WidgetRenderer {
	r := &boardRenderer{
		board:      b,
		body:       canvas.NewRectangle(rgb(0x0d1013)),
		bar:        canvas.NewRectangle(rgb(0x242b39)),
		leftStrip:  canvas.NewRectangle(rgb(0x354251)),
		rightStrip: canvas.NewRectangle(rgb(0x354251)),
		lcd:        canvas.NewRectangle(rgb(0x080c12)),
		lcdGlass:   canvas.NewRectangle(rgb(0x192c44)),
		knob:       canvas.NewCircle(rgb(0x293141)),
		knobInset:  canvas.NewCircle(rgb(0x202734)),
		logo:       canvas.NewImageFromResource(aulaBoardLogo),
	}
	r.body.CornerRadius = 13
	r.body.StrokeColor, r.body.StrokeWidth = rgb(0x48535b), 1
	r.lcd.CornerRadius = 4
	r.lcd.StrokeWidth, r.lcd.StrokeColor = 1, border
	r.lcdGlass.CornerRadius = 2
	r.knob.StrokeColor, r.knob.StrokeWidth = rgb(0x64708b), 1
	r.knobInset.StrokeColor, r.knobInset.StrokeWidth = rgb(0x384356), 1
	r.logo.FillMode = canvas.ImageFillContain
	r.leftStrip.CornerRadius = 2
	r.rightStrip.CornerRadius = 2
	r.objects = []fyne.CanvasObject{r.body, r.leftStrip, r.rightStrip, r.bar, r.lcd, r.lcdGlass, r.knob, r.knobInset, r.logo}
	for _, key := range b.keys {
		cap := canvas.NewRectangle(rgb(0x262d33))
		cap.CornerRadius, cap.StrokeWidth = 4, 1
		light := canvas.NewRectangle(rgb(0x374049))
		light.CornerRadius = 1
		legend := canvas.NewText(keyLegend(key), foreground)
		legend.TextStyle.Bold = true
		legend.Alignment = fyne.TextAlignCenter
		r.caps = append(r.caps, keyCap{cap: cap, light: light, legend: legend})
		r.objects = append(r.objects, cap, light, legend)
	}
	r.marquee = canvas.NewRectangle(color.NRGBA{R: 36, G: 170, B: 218, A: 45})
	r.marquee.StrokeColor, r.marquee.StrokeWidth = accent, 1
	r.marquee.Hide()
	r.objects = append(r.objects, r.marquee)
	r.Refresh()
	return r
}

func keyLegend(key keylayout.Key) string {
	if len(key.ID) == 1 {
		return key.ID
	}
	switch key.ID {
	case "PRINT":
		return "PrtSc"
	case "SCROLL":
		return "ScrLk"
	case "PAUSE":
		return "Pause"
	case "INSERT":
		return "Ins"
	case "HOME":
		return "Home"
	case "PAGEUP":
		return "PgUp"
	case "PAGEDOWN":
		return "PgDn"
	case "END":
		return "End"
	case "DELETE":
		return "Del"
	case "CAPSLOCK":
		return "Caps"
	case "LSHIFT", "RSHIFT":
		return "Shift"
	case "LCTRL", "RCTRL":
		return "Ctrl"
	case "LALT", "RALT":
		return "Alt"
	case "LWIN":
		return "Win"
	case "RWIN":
		return "Menú"
	case "KP_ENTER":
		return "↵"
	case "KP_DIVIDE":
		return "/"
	case "LBRACKET":
		return "["
	case "RBRACKET":
		return "]"
	}
	return key.Label
}

type keyCap struct {
	cap, light *canvas.Rectangle
	legend     *canvas.Text
}

type boardRenderer struct {
	board                 *keyboardPreview
	body, bar, lcd        *canvas.Rectangle
	leftStrip, rightStrip *canvas.Rectangle
	lcdGlass, marquee     *canvas.Rectangle
	logo                  *canvas.Image
	knob, knobInset       *canvas.Circle
	caps                  []keyCap
	objects               []fyne.CanvasObject
}

func boardGeometry(size fyne.Size) (fyne.Position, float32) {
	scale := min(size.Width/boardWidth, size.Height/boardHeight)
	origin := fyne.NewPos((size.Width-boardWidth*scale)/2, (size.Height-boardHeight*scale)/2)
	return origin, scale
}

func (r *boardRenderer) Layout(size fyne.Size) {
	origin, scale := boardGeometry(size)
	place := func(object fyne.CanvasObject, x, y, w, h float32) {
		object.Move(fyne.NewPos(origin.X+x*scale, origin.Y+y*scale))
		object.Resize(fyne.NewSize(w*scale, h*scale))
	}
	place(r.body, 0, 0, boardWidth, boardHeight)
	place(r.leftStrip, 3, 68, 3, 130)
	place(r.rightStrip, boardWidth-6, 68, 3, 130)
	place(r.logo, 536, 133, 35, 13)
	place(r.bar, 575, 138, 52, 3)
	place(r.lcd, 650, 18, 66, 30)
	place(r.lcdGlass, 655, 22, 56, 22)
	place(r.knob, 737, 17, 33, 33)
	place(r.knobInset, 742, 22, 23, 23)
	for index, key := range r.board.keys {
		cap := r.caps[index]
		d := key.Rect
		x, y := d.X-5, d.Y-32
		place(cap.cap, x, y, d.W, d.H)
		place(cap.light, x+4, y+d.H-4, d.W-8, 2)
		fontSize := max(7, 10*scale)
		width := fyne.MeasureText(cap.legend.Text, fontSize, cap.legend.TextStyle).Width
		cap.legend.TextSize = min(fontSize, fontSize*(d.W-4)*scale/max(1, width))
		place(cap.legend, x, y+(d.H-14)/2, d.W, 13)
	}
}

func (r *boardRenderer) Refresh() {
	if r.board.areaActive {
		a, b := r.board.areaStart, r.board.areaEnd
		r.marquee.Move(fyne.NewPos(min(a.X, b.X), min(a.Y, b.Y)))
		r.marquee.Resize(fyne.NewSize(float32(math.Abs(float64(a.X-b.X))), float32(math.Abs(float64(a.Y-b.Y)))))
		r.marquee.Show()
	} else {
		r.marquee.Hide()
	}
	for i, key := range r.board.keys {
		cap := r.caps[i]
		value := r.board.colors[key.LightIndex]
		lit := value.R != 0 || value.G != 0 || value.B != 0
		fill, outline, light := rgb(0x262d33), rgb(0x3a444d), rgb(0x374049)
		if lit {
			value.A = 255
			fill = mix(fill, value, 36, 100)
			outline = mix(outline, value, 58, 100)
			light = value
		}
		if r.board.allSelected || r.board.selected == key.LightIndex || slices.Contains(r.board.selectedKeys, key.LightIndex) {
			outline = accent
		}
		if cap.cap.FillColor != fill || cap.cap.StrokeColor != outline {
			cap.cap.FillColor, cap.cap.StrokeColor = fill, outline
			cap.cap.Refresh()
		}
		legendColor := foreground
		if luminance(fill) > .18 {
			legendColor = rgb(0x0b1320)
		}
		if cap.legend.Color != legendColor {
			cap.legend.Color = legendColor
			cap.legend.Refresh()
		}
		if cap.light.FillColor != light {
			cap.light.FillColor = light
			cap.light.Refresh()
		}
	}
}

func (r *boardRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *boardRenderer) MinSize() fyne.Size {
	if r.board.minWidth > 0 {
		return fyne.NewSize(r.board.minWidth, 150)
	}
	return fyne.NewSize(500, 175)
}
func (r *boardRenderer) Destroy() {}

func mix(base, tint color.NRGBA, amount, total int) color.NRGBA {
	channel := func(a, b uint8) uint8 { return uint8((int(a)*(total-amount) + int(b)*amount) / total) }
	return color.NRGBA{R: channel(base.R, tint.R), G: channel(base.G, tint.G), B: channel(base.B, tint.B), A: 255}
}

func luminance(c color.NRGBA) float64 {
	linear := func(value uint8) float64 {
		v := float64(value) / 255
		if v <= .04045 {
			return v / 12.92
		}
		return math.Pow((v+.055)/1.055, 2.4)
	}
	return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
}
