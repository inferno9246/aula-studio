package main

import (
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
	"github.com/inferno9246/aula-studio/internal/effects"
	"github.com/inferno9246/aula-studio/internal/keylayout"
)

var directionNames = []string{"→ Derecha", "← Izquierda", "↓ Abajo", "↑ Arriba", "↘ Diagonal", "↖ Diagonal inversa"}
var easingNames = []string{"Lineal", "Suave", "Acelerar", "Desacelerar"}

const editorHistoryLimit = 40

func (e *customEditor) updateHistoryButtons() {
	if e.undoButton != nil {
		setActionEnabled(e.undoButton, len(e.undoDocs) > 0)
	}
	if e.redoButton != nil {
		setActionEnabled(e.redoButton, len(e.redoDocs) > 0)
	}
}
func (e *customEditor) recordHistory() {
	if reflect.DeepEqual(e.doc, e.historyDoc) {
		return
	}
	if e.historyDoc.Version != 0 {
		e.undoDocs = append(e.undoDocs, e.historyDoc)
		if len(e.undoDocs) > editorHistoryLimit {
			e.undoDocs = slices.Delete(e.undoDocs, 0, 1)
		}
	}
	e.historyDoc = e.doc.Clone()
	e.redoDocs = nil
	e.updateHistoryButtons()
}
func (e *customEditor) undo() {
	if len(e.undoDocs) == 0 {
		return
	}
	index := len(e.undoDocs) - 1
	e.redoDocs = append(e.redoDocs, e.doc.Clone())
	doc := e.undoDocs[index]
	e.undoDocs = e.undoDocs[:index]
	e.restoreHistory(doc)
}
func (e *customEditor) redo() {
	if len(e.redoDocs) == 0 {
		return
	}
	index := len(e.redoDocs) - 1
	e.undoDocs = append(e.undoDocs, e.doc.Clone())
	doc := e.redoDocs[index]
	e.redoDocs = e.redoDocs[:index]
	e.restoreHistory(doc)
}
func (e *customEditor) restoreHistory(doc effects.Composition) {
	e.doc = doc.Clone()
	e.historyDoc = e.doc.Clone()
	e.selected = min(e.selected, len(e.doc.Layers)-1)
	e.selectedFrame = 0
	e.dirty = true
	e.preview = false
	e.changed()
	e.refresh()
	e.updateHistoryButtons()
}

// Drag selects or colours each key only once per stroke. A secondary click
// removes it from the layer selection or paints that key black.
func (e *customEditor) selectKeys(key keylayout.Key, include bool) {
	shape := "Tecla"
	if e.selectionShape != nil {
		shape = e.selectionShape.Selected
	}
	var indices []uint8
	for _, candidate := range e.board.keys {
		match := candidate.LightIndex == key.LightIndex
		switch shape {
		case "Fila":
			match = math.Abs(float64(candidate.Rect.Y-key.Rect.Y)) < 10
		case "Columna":
			x := key.Rect.X + key.Rect.W/2
			match = x >= candidate.Rect.X && x <= candidate.Rect.X+candidate.Rect.W
		}
		if match {
			indices = append(indices, candidate.LightIndex)
		}
	}
	e.updateSelectedKeys(indices, include)
}
func (e *customEditor) updateSelectedKeys(target []uint8, include bool) {
	l := e.layer()
	var indices []uint8
	for _, candidate := range e.board.keys {
		match := slices.Contains(target, candidate.LightIndex)
		if (match && include) || (!match && l.Contains(candidate.LightIndex)) {
			indices = append(indices, candidate.LightIndex)
		}
	}
	if len(indices) == len(e.board.keys) {
		if l.All {
			return
		}
		l.All, l.Keys = true, nil
	} else {
		if !l.All && slices.Equal(l.Keys, indices) {
			return
		}
		l.All, l.Keys = false, indices
	}
	e.changed()
	e.refreshSelection()
}

func (e *customEditor) drag(key keylayout.Key) {
	if e.mode.Selected == "Seleccionar" {
		e.selectKeys(key, true)
	} else if e.mode.Selected == "Pintar" {
		e.tap(key)
	}
}
func (e *customEditor) erase(key keylayout.Key) {
	if e.mode.Selected == "Seleccionar" {
		e.selectKeys(key, false)
		return
	}
	if e.mode.Selected == "Pintar" && e.layer().Kind == effects.Timeline && e.layer().Contains(key.LightIndex) {
		frame := &e.layer().Frames[e.selectedFrame]
		if frame.Colors == nil {
			frame.Colors = map[uint8]effects.RGB{}
		}
		if e.layer().NoBackground {
			delete(frame.Colors, key.LightIndex)
		} else {
			frame.Colors[key.LightIndex] = effects.RGB{}
		}
		delete(frame.Alpha, key.LightIndex)
		e.preview = false
		e.changed()
	}
}

func (e *customEditor) selectFrame(index int) {
	if e.layer().Kind != effects.Timeline || index < 0 || index >= len(e.layer().Frames) {
		return
	}
	e.selectedFrame = index
	e.preview = false
	e.updating = true
	e.cursor.SetValue(e.layer().Frames[index].At)
	e.updating = false
	e.refreshFrames()
	e.draw(time.Now())
}
func (e *customEditor) refreshFrameMarkers() {
	if e.frameMarkers == nil {
		return
	}
	var buttons []fyne.CanvasObject
	for i, frame := range e.layer().Frames {
		index := i
		button := widget.NewButton(fmt.Sprintf("%.2fs", frame.At), func() { e.selectFrame(index) })
		if i == e.selectedFrame {
			button.Importance = widget.HighImportance
		}
		buttons = append(buttons, button)
	}
	e.frameMarkers.Objects = buttons
	e.frameMarkers.Refresh()
}
func (e *customEditor) moveFrameTime(text string) {
	if e.layer().Kind != effects.Timeline {
		return
	}
	at, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(at) || at < 0 || at >= e.doc.Duration {
		e.status.SetText("El tiempo debe estar dentro de la duración.")
		return
	}
	frames := slices.Clone(e.layer().Frames)
	frames[e.selectedFrame].At = at
	sort.Slice(frames, func(i, j int) bool { return frames[i].At < frames[j].At })
	for i := 1; i < len(frames); i++ {
		if frames[i].At-frames[i-1].At < .25 {
			e.status.SetText("Separa los fotogramas al menos 0,25 s.")
			return
		}
	}
	if len(frames) > 1 && e.doc.Duration-frames[len(frames)-1].At+frames[0].At < .25 {
		e.status.SetText("El último fotograma queda demasiado cerca del primero.")
		return
	}
	e.layer().Frames = frames
	for i, frame := range frames {
		if frame.At == at {
			e.selectedFrame = i
			break
		}
	}
	e.changed()
	e.selectFrame(e.selectedFrame)
}
func (e *customEditor) paintSelection(mode string) {
	l := e.layer()
	if l.Kind != effects.Timeline || len(l.Frames) == 0 {
		return
	}
	frame := &l.Frames[e.selectedFrame]
	if frame.Colors == nil {
		frame.Colors = map[uint8]effects.RGB{}
	}
	minX, maxX := float32(math.MaxFloat32), -float32(math.MaxFloat32)
	for _, key := range e.board.keys {
		if l.Contains(key.LightIndex) {
			x := key.Rect.X + key.Rect.W/2
			minX = min(minX, x)
			maxX = max(maxX, x)
		}
	}
	for _, key := range e.board.keys {
		if !l.Contains(key.LightIndex) {
			continue
		}
		value := e.brushColor
		switch mode {
		case "clear":
			if l.NoBackground {
				delete(frame.Colors, key.LightIndex)
				delete(frame.Alpha, key.LightIndex)
				continue
			}
			value = effects.RGB{}
		case "gradient":
			t := float64((key.Rect.X + key.Rect.W/2 - minX) / max(1, maxX-minX))
			for i := range value {
				value[i] = uint8(math.Round(float64(e.brushColor[i])*(1-t) + float64(e.brushB[i])*t))
			}
		}
		frame.Colors[key.LightIndex] = value
		delete(frame.Alpha, key.LightIndex)
	}
	e.preview = false
	e.changed()
}
func (e *customEditor) copyFrame() {
	if e.layer().Kind != effects.Timeline {
		return
	}
	e.clipboard = make(map[uint8]effects.RGB)
	e.clipboardAlpha = maps.Clone(e.layer().Frames[e.selectedFrame].Alpha)
	for index, value := range e.layer().Frames[e.selectedFrame].Colors {
		e.clipboard[index] = value
	}
	e.status.SetText("Fotograma copiado.")
}
func (e *customEditor) pasteFrame() {
	l := e.layer()
	if l.Kind != effects.Timeline || e.clipboard == nil {
		e.status.SetText("Copia primero un fotograma.")
		return
	}
	frame := &l.Frames[e.selectedFrame]
	if frame.Colors == nil {
		frame.Colors = map[uint8]effects.RGB{}
	}
	for _, key := range e.board.keys {
		if l.Contains(key.LightIndex) {
			if value, ok := e.clipboard[key.LightIndex]; ok {
				frame.Colors[key.LightIndex] = value
			} else {
				delete(frame.Colors, key.LightIndex)
			}
			delete(frame.Alpha, key.LightIndex)
			if alpha, ok := e.clipboardAlpha[key.LightIndex]; ok {
				if frame.Alpha == nil {
					frame.Alpha = make(map[uint8]float64)
				}
				frame.Alpha[key.LightIndex] = alpha
			}
		}
	}
	e.preview = false
	e.changed()
}

// Baking provides editable keyframes for motion or static layers. Reactive
// effects keep their press-time context and cannot be baked into a fixed loop.
func (e *customEditor) bake() {
	l := e.layer()
	if l.Kind == effects.Timeline || l.Kind.Reactive() {
		return
	}
	source := *l
	source.Visible = true
	source.Opacity = 1
	source.Blend = "normal"
	doc := e.doc.Clone()
	doc.Layers = []effects.Layer{source}
	count := 1
	if source.Kind.Motion() {
		count = min(48, max(2, int(doc.Duration/.25)))
	}
	frames := make([]effects.Keyframe, count)
	for i := range frames {
		at := float64(i) * doc.Duration / float64(count)
		colors := make(map[uint8]effects.RGB)
		alpha := make(map[uint8]float64)
		for _, key := range e.board.keys {
			if source.Contains(key.LightIndex) {
				value, opacity := effects.SampleLayer(source, key, at, doc.Duration, e.board.keys)
				colors[key.LightIndex] = value
				if source.NoBackground && opacity != 1 {
					alpha[key.LightIndex] = opacity
				}
			}
		}
		frames[i] = effects.Keyframe{At: at, Colors: colors, Alpha: alpha}
	}
	l.Kind, l.Frames = effects.Timeline, frames
	e.selectedFrame = 0
	e.preview = false
	e.changed()
	e.refresh()
	e.mode.SetSelected("Pintar")
	e.selectFrame(0)
	e.status.SetText(fmt.Sprintf("%d fotogramas editables creados.", count))
}

func (e *customEditor) importArtwork() {
	picker := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			e.status.SetText(err.Error())
			return
		}
		if reader == nil {
			return
		}
		defer reader.Close()
		doc, err := effects.ImportArtwork(reader, reader.URI().Name(), e.board.keys)
		if err != nil {
			e.status.SetText(err.Error())
			return
		}
		e.replace(doc)
	}, e.studio.window)
	picker.SetFilter(storage.NewExtensionFileFilter([]string{".png", ".jpg", ".jpeg", ".gif"}))
	picker.Show()
}
