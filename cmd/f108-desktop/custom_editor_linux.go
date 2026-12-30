package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"io"
	"maps"
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/inferno9246/aula-studio/internal/effects"
	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

type customEditor struct {
	studio                                                              *lightingStudio
	doc                                                                 effects.Composition
	library                                                             effectsLibrary
	loadErr                                                             error
	selected, selectedFrame                                             int
	updating, dirty, preview                                            bool
	started                                                             time.Time
	presses                                                             map[uint8]float64
	frame                                                               effects.Frame
	board                                                               *keyboardPreview
	librarySelect, kind, blend, region, frames                          *widget.Select
	name, layerName                                                     *widget.Entry
	visible, noBackground                                               *widget.Check
	selectionShape                                                      *widget.Select
	layers                                                              *widget.List
	primary, secondary, brush, save, play, apply, addFrame, removeFrame *widget.Button
	primaryChip, secondaryChip, brushChip                               *canvas.Rectangle
	speed, opacity, duration, cursor                                    *widget.Slider
	mode                                                                *widget.RadioGroup
	status, selection, timing, layerValues                              *widget.Label
	brushColor                                                          effects.RGB
	framePanel                                                          *fyne.Container
	frameActions                                                        *fyne.Container
	primaryRow, secondaryRow, speedRow                                  fyne.CanvasObject
	paletteRow                                                          fyne.CanvasObject
	colorMode                                                           *widget.Select
	paletteEdit                                                         *widget.Button
	direction, easing                                                   *widget.Select
	width, density, fade                                                *widget.Slider
	directionRow, widthRow, densityRow, fadeRow                         fyne.CanvasObject
	widthLabel, densityLabel, fadeLabel                                 *widget.Label
	undoButton, redoButton, bakeButton                                  *widget.Button
	historyDoc                                                          effects.Composition
	undoDocs, redoDocs                                                  []effects.Composition
	frameTime                                                           *widget.Entry
	frameMarkers                                                        *fyne.Container
	markerRow, paintTools                                               fyne.CanvasObject
	brushB                                                              effects.RGB
	brushBButton                                                        *widget.Button
	brushBChip                                                          *canvas.Rectangle
	clipboard                                                           map[uint8]effects.RGB
	clipboardAlpha                                                      map[uint8]float64
	libraryPreview                                                      func(time.Time)
	profileTarget                                                       *profileEffectTarget
	profileLabel                                                        *widget.Label
}

func (s *lightingStudio) customEditorPanel() fyne.CanvasObject {
	e := &customEditor{studio: s, doc: effects.New("Aurora propia"), selected: 0, selectedFrame: 0, preview: true, started: time.Now(), presses: map[uint8]float64{}, brushColor: effects.RGB{40, 185, 235}}
	e.loadErr = loadLocal(effectsFile, &e.library)
	e.historyDoc = e.doc.Clone()
	s.openEffectsLibrary = e.showEffectLibrary
	s.editProfileEffect = e.replaceForProfile
	e.profileLabel = widget.NewLabel("")
	e.profileLabel.Hide()
	e.brushB = effects.RGB{134, 88, 225}
	e.board = newKeyboardPreview(s.board.keys, e.tap)
	e.board.dragKey = e.drag
	e.board.secondaryKey = e.erase
	e.status = wrappedLabel("Vista previa local. La reproducción animada utiliza el cable USB.")
	e.selection = widget.NewLabel("")
	e.timing = widget.NewLabel("")
	e.layerValues = widget.NewLabel("")
	e.name = widget.NewEntry()
	e.name.SetPlaceHolder("Nombre del efecto")
	e.name.OnChanged = func(v string) {
		if !e.updating {
			e.doc.Name = v
			e.changed()
		}
	}
	e.librarySelect = widget.NewSelect(nil, nil)
	e.librarySelect.PlaceHolder = "Efectos guardados"
	open := widget.NewButton("Abrir", func() {
		if i := e.librarySelect.SelectedIndex(); i >= 0 && i < len(e.library.Effects) {
			e.replace(e.library.Effects[i])
		}
	})
	e.save = widget.NewButtonWithIcon("Guardar", theme.DocumentSaveIcon(), e.saveDocument)
	e.save.Importance = widget.HighImportance
	newDoc := widget.NewButton("Nuevo", func() { e.replace(effects.New("Mi efecto")) })
	var presetNames []string
	for _, template := range effectTemplates {
		presetNames = append(presetNames, template.name)
	}
	preset := widget.NewSelect(presetNames, nil)
	preset.PlaceHolder = "Cargar plantilla"
	preset.OnChanged = func(v string) {
		if v == "" {
			return
		}
		e.replace(effectPreset(v, s.board.keys))
		preset.ClearSelected()
	}
	explore := widget.NewButtonWithIcon("Biblioteca de efectos", theme.SearchIcon(), e.showEffectLibrary)
	explore.Importance = widget.HighImportance
	e.undoButton = widget.NewButton("Deshacer", e.undo)
	e.redoButton = widget.NewButton("Rehacer", e.redo)
	importButton := widget.NewButton("Importar efecto", e.importDocument)
	exportButton := widget.NewButton("Exportar efecto", e.exportDocument)
	createProfile := widget.NewButton("Crear perfil de este efecto", func() {
		if err := e.doc.Validate(e.board.keys); err != nil {
			e.status.SetText(err.Error())
			return
		}
		if s.createEffectProfile != nil && s.showProfiles != nil {
			s.showProfiles()
			s.createEffectProfile(e.doc.Clone())
		}
	})
	e.layers = widget.NewList(func() int { return len(e.doc.Layers) }, func() fyne.CanvasObject {
		return container.NewVBox(widget.NewLabel("Capa"), heading("Tipo", 12, muted))
	}, func(i widget.ListItemID, row fyne.CanvasObject) {
		l := e.doc.Layers[i]
		state := ""
		if !l.Visible {
			state = " · oculta"
		}
		item := row.(*fyne.Container)
		item.Objects[0].(*widget.Label).SetText(l.Name + state)
		typeLabel := item.Objects[1].(*canvas.Text)
		typeLabel.Text = l.Kind.Label()
		typeLabel.Refresh()
	})
	e.layers.OnSelected = func(i widget.ListItemID) {
		if !e.updating && i >= 0 && i < len(e.doc.Layers) {
			e.selected = i
			e.selectedFrame = 0
			e.refresh()
		}
	}
	var layerTypes []string
	for _, kind := range effects.Kinds {
		layerTypes = append(layerTypes, kind.Label())
	}
	addType := widget.NewSelect(layerTypes, nil)
	addType.SetSelectedIndex(0)
	add := widget.NewButtonWithIcon("Añadir", theme.ContentAddIcon(), func() {
		if len(e.doc.Layers) >= effects.MaxLayers {
			return
		}
		kind := effects.Solid
		if index := addType.SelectedIndex(); index >= 0 {
			kind = effects.Kinds[index]
		}
		e.doc.Layers = append(e.doc.Layers, effects.NewLayer(kind))
		e.selected = len(e.doc.Layers) - 1
		e.selectedFrame = 0
		e.changed()
		e.refresh()
	})
	up := widget.NewButtonWithIcon("", theme.MoveUpIcon(), func() { e.moveLayer(-1) })
	down := widget.NewButtonWithIcon("", theme.MoveDownIcon(), func() { e.moveLayer(1) })
	remove := widget.NewButton("Quitar", func() {
		if len(e.doc.Layers) <= 1 {
			return
		}
		e.doc.Layers = slices.Delete(e.doc.Layers, e.selected, e.selected+1)
		e.selected = min(e.selected, len(e.doc.Layers)-1)
		e.selectedFrame = 0
		e.changed()
		e.refresh()
	})
	duplicate := widget.NewButton("Duplicar", func() {
		if len(e.doc.Layers) >= effects.MaxLayers {
			return
		}
		copy := e.doc.Clone().Layers[e.selected]
		copy.Name += " copia"
		e.doc.Layers = append(e.doc.Layers, copy)
		e.selected = len(e.doc.Layers) - 1
		e.selectedFrame = 0
		e.changed()
		e.refresh()
	})
	listHeader := container.NewVBox(explore, heading("Capas", 17, foreground), container.NewBorder(nil, nil, nil, add, addType))
	listFooter := container.NewHBox(up, down, duplicate, remove)
	left := card(container.NewBorder(listHeader, listFooter, nil, nil, e.layers), 285)
	artwork := widget.NewButton("Imagen / GIF…", e.importArtwork)
	documentToolbar := container.NewVBox(
		container.NewBorder(nil, nil, heading("Proyecto", 16, foreground), container.NewHBox(newDoc, e.save, createProfile), e.name),
		e.profileLabel,
		container.NewBorder(nil, nil, nil, container.NewHBox(e.undoButton, e.redoButton, importButton, exportButton, artwork), container.NewGridWithColumns(2, container.NewBorder(nil, nil, nil, open, e.librarySelect), preset)),
	)

	e.layerName = widget.NewEntry()
	e.layerName.OnChanged = func(v string) {
		if !e.updating {
			e.layer().Name = v
			e.layers.Refresh()
			e.changed()
		}
	}
	var kinds []string
	for _, k := range effects.Kinds {
		kinds = append(kinds, k.Label())
	}
	e.kind = widget.NewSelect(kinds, func(v string) {
		if e.updating {
			return
		}
		i := slices.Index(kinds, v)
		if i < 0 {
			return
		}
		l := e.layer()
		l.Kind = effects.Kinds[i]
		if l.Kind == effects.Timeline && len(l.Frames) == 0 {
			l.Frames = []effects.Keyframe{{At: 0, Colors: map[uint8]effects.RGB{}}}
		}
		e.selectedFrame = 0
		e.changed()
		e.refresh()
	})
	e.visible = widget.NewCheck("Capa visible", func(v bool) {
		if !e.updating {
			e.layer().Visible = v
			e.layers.Refresh()
			e.changed()
		}
	})
	e.noBackground = widget.NewCheck("Sin fondo (transparente)", func(v bool) {
		if !e.updating {
			e.layer().NoBackground = v
			e.changed()
			e.refreshValues()
		}
	})
	blendLabels := []string{"Normal", "Sumar luz", "Trama (screen)", "Multiplicar", "Máximo"}
	e.blend = widget.NewSelect(blendLabels, func(v string) {
		if !e.updating {
			if i := slices.Index(blendLabels, v); i >= 0 {
				e.layer().Blend = effects.BlendModes[i]
				e.changed()
			}
		}
	})
	e.primary, e.primaryChip = e.colorControl(func() effects.RGB { return e.layer().Primary }, func(v effects.RGB) { e.layer().Primary = v; e.changed(); e.refreshColors() })
	e.secondary, e.secondaryChip = e.colorControl(func() effects.RGB { return e.layer().Secondary }, func(v effects.RGB) { e.layer().Secondary = v; e.changed(); e.refreshColors() })
	e.brush, e.brushChip = e.colorControl(func() effects.RGB { return e.brushColor }, func(v effects.RGB) { e.brushColor = v; e.refreshColors() })
	e.brushBButton, e.brushBChip = e.colorControl(func() effects.RGB { return e.brushB }, func(v effects.RGB) { e.brushB = v; e.refreshColors() })
	e.speed = widget.NewSlider(.1, .8)
	e.speed.Step = .05
	e.speed.OnChanged = func(v float64) {
		if !e.updating {
			e.layer().Speed = v
			e.changed()
			e.refreshValues()
		}
	}
	e.opacity = widget.NewSlider(0, 1)
	e.opacity.Step = .05
	e.opacity.OnChanged = func(v float64) {
		if !e.updating {
			e.layer().Opacity = v
			e.changed()
			e.refreshValues()
		}
	}
	e.direction = widget.NewSelect(directionNames, func(value string) {
		if !e.updating {
			if i := slices.Index(directionNames, value); i >= 0 {
				e.layer().Direction = effects.Directions[i]
				e.changed()
			}
		}
	})
	e.width = widget.NewSlider(.18, 1)
	e.width.Step = .02
	e.density = widget.NewSlider(.5, 3)
	e.density.Step = .1
	e.fade = widget.NewSlider(.8, effects.MaxReactiveDuration)
	e.fade.Step = .2
	e.widthLabel, e.densityLabel, e.fadeLabel = widget.NewLabel(""), widget.NewLabel(""), widget.NewLabel("")
	e.width.OnChanged = func(v float64) {
		if !e.updating {
			e.layer().Width = v
			e.changed()
			e.refreshValues()
		}
	}
	e.density.OnChanged = func(v float64) {
		if !e.updating {
			e.layer().Density = v
			e.changed()
			e.refreshValues()
		}
	}
	e.fade.OnChanged = func(v float64) {
		if !e.updating {
			e.layer().Fade = v
			e.changed()
			e.refreshValues()
		}
	}
	e.directionRow = container.NewVBox(heading("Dirección", 13, muted), e.direction)
	e.widthRow = container.NewVBox(e.widthLabel, e.width)
	e.densityRow = container.NewVBox(e.densityLabel, e.density)
	e.fadeRow = container.NewVBox(e.fadeLabel, e.fade)
	e.bakeButton = widget.NewButton("Convertir en fotogramas", e.bake)
	e.region = widget.NewSelect([]string{"WASD", "Alfanuméricas", "Fila de funciones", "Fila de números", "Fila QWERTY", "Fila ASDF", "Fila ZXCV", "Fila inferior", "Flechas", "Bloque numérico"}, func(v string) {
		if v != "" {
			e.selectRegion(v)
			e.region.ClearSelected()
		}
	})
	e.region.PlaceHolder = "Seleccionar región o fila"
	all := widget.NewButton("Todas", func() { e.layer().All = true; e.layer().Keys = nil; e.changed(); e.refreshSelection() })
	none := widget.NewButton("Ninguna", func() { e.layer().All = false; e.layer().Keys = nil; e.changed(); e.refreshSelection() })
	invert := widget.NewButton("Invertir", func() {
		l := e.layer()
		var indices []uint8
		for _, k := range s.board.keys {
			if !l.Contains(k.LightIndex) {
				indices = append(indices, k.LightIndex)
			}
		}
		l.All = false
		l.Keys = indices
		e.changed()
		e.refreshSelection()
	})
	colorRow := func(label string, chip *canvas.Rectangle, button *widget.Button) fyne.CanvasObject {
		return container.NewBorder(nil, nil, container.NewHBox(heading(label, 13, muted), chip), nil, button)
	}
	frameSlot := container.NewVBox()
	e.colorMode = widget.NewSelect([]string{"Colores originales", "Arcoíris", "Paleta multicolor"}, func(v string) {
		if e.updating {
			return
		}
		if v == "Arcoíris" {
			e.layer().ColorMode = effects.ColorRainbow
		} else if v == "Paleta multicolor" {
			e.layer().ColorMode = effects.ColorPalette
			if len(e.layer().Palette) < 2 {
				e.layer().Palette = defaultMulticolorPalette()
			}
		} else {
			e.layer().ColorMode = ""
		}
		e.changed()
		e.refreshValues()
	})
	e.paletteEdit = widget.NewButton("Editar colores de la paleta…", e.editLayerPalette)
	e.paletteRow = container.NewVBox(heading("Modo de color", 13, muted), e.colorMode, e.paletteEdit)
	e.primaryRow = colorRow("Color A", e.primaryChip, e.primary)
	e.secondaryRow = colorRow("Color B", e.secondaryChip, e.secondary)
	e.speedRow = container.NewVBox(heading("Velocidad", 13, muted), e.speed)
	inspectorFields := container.NewVBox(heading("Inspector de capa", 17, foreground), widget.NewSeparator(), e.layerName, e.kind, e.visible, frameSlot,
		e.paletteRow, e.primaryRow, e.secondaryRow, e.noBackground,
		widget.NewSeparator(), heading("Movimiento y mezcla", 15, foreground), e.layerValues, e.speedRow, e.directionRow, e.widthRow, e.densityRow, e.fadeRow, heading("Opacidad", 13, muted), e.opacity, e.blend, e.bakeButton)
	inspector := card(container.NewVScroll(inspectorFields), 280)

	e.mode = widget.NewRadioGroup([]string{"Seleccionar", "Pintar", "Probar pulsaciones"}, func(mode string) {
		e.refreshSelection()
		if mode == "Pintar" && e.cursor != nil && e.layer().Kind == effects.Solid {
			e.bake()
		}
		if mode == "Pintar" && e.cursor != nil && e.layer().Kind == effects.Timeline && len(e.layer().Frames) > 0 {
			e.preview = false
			e.cursor.SetValue(e.layer().Frames[e.selectedFrame].At)
			e.draw(time.Now())
		}
	})
	e.selectionShape = widget.NewSelect([]string{"Tecla", "Fila", "Columna", "Área", "Área (quitar)"}, nil)
	e.board.areaEnabled = func() bool {
		return e.mode.Selected == "Seleccionar" && strings.HasPrefix(e.selectionShape.Selected, "Área")
	}
	e.board.areaSelect = func(indices []uint8) { e.updateSelectedKeys(indices, e.selectionShape.Selected != "Área (quitar)") }
	e.selectionShape.SetSelectedIndex(0)
	e.mode.Horizontal = true
	e.mode.Required = true
	e.mode.SetSelected("Seleccionar")
	e.duration = widget.NewSlider(2, 30)
	e.duration.Step = .5
	e.duration.OnChanged = func(v float64) {
		if e.updating {
			return
		}
		for _, l := range e.doc.Layers {
			if l.Kind == effects.Timeline && len(l.Frames) > 0 && (l.Frames[len(l.Frames)-1].At >= v || (len(l.Frames) > 1 && v-l.Frames[len(l.Frames)-1].At+l.Frames[0].At < .25)) {
				e.status.SetText("Amplía la duración o elimina los últimos fotogramas.")
				e.updating = true
				e.duration.SetValue(e.doc.Duration)
				e.updating = false
				return
			}
		}
		e.doc.Duration = v
		e.cursor.Max = v - .25
		e.cursor.SetValue(min(e.cursor.Value, e.cursor.Max))
		e.changed()
		e.refreshValues()
	}
	e.cursor = widget.NewSlider(0, e.doc.Duration-.25)
	e.cursor.Step = .25
	e.cursor.OnChanged = func(float64) {
		if !e.updating {
			e.preview = false
			e.draw(time.Now())
		}
	}
	e.frames = widget.NewSelect(nil, func(string) {
		if e.updating {
			return
		}
		if i := e.frames.SelectedIndex(); i >= 0 {
			e.selectFrame(i)
		}
	})
	e.addFrame = widget.NewButton("Añadir fotograma", e.addKeyframe)
	e.removeFrame = widget.NewButton("Quitar", e.removeKeyframe)
	e.easing = widget.NewSelect(easingNames, func(v string) {
		if !e.updating && e.layer().Kind == effects.Timeline {
			if i := slices.Index(easingNames, v); i >= 0 {
				e.layer().Frames[e.selectedFrame].Ease = effects.Easings[i]
				e.changed()
			}
		}
	})
	e.frameTime = widget.NewEntry()
	e.frameTime.SetPlaceHolder("Tiempo (s)")
	e.frameTime.OnSubmitted = e.moveFrameTime
	e.framePanel = container.NewVBox(container.NewBorder(nil, nil, heading("Fotograma", 13, muted), nil, e.frames), widget.NewForm(widget.NewFormItem("Tiempo (s)", e.frameTime), widget.NewFormItem("Interpolación", e.easing)), wrappedLabel("Pulsa Intro para cambiar el tiempo."))
	e.frameActions = container.NewGridWithColumns(2, e.addFrame, e.removeFrame)
	e.frameMarkers = container.NewHBox()
	e.markerRow = container.NewHScroll(e.frameMarkers)
	fill := widget.NewButton("Rellenar", func() { e.paintSelection("fill") })
	erase := widget.NewButton("Borrar", func() { e.paintSelection("clear") })
	gradient := widget.NewButton("Degradado", func() { e.paintSelection("gradient") })
	copyFrame := widget.NewButton("Copiar cuadro", e.copyFrame)
	pasteFrame := widget.NewButton("Pegar", e.pasteFrame)
	e.paintTools = container.NewVBox(colorRow("Pincel A", e.brushChip, e.brush), colorRow("Pincel B", e.brushBChip, e.brushBButton), container.NewGridWithColumns(3, fill, erase, gradient), container.NewGridWithColumns(2, copyFrame, pasteFrame))
	frameSlot.Add(e.framePanel)
	frameSlot.Add(e.paintTools)
	backgroundCheck, backgroundStatus := s.backgroundInputControls()
	help := widget.NewButton("Guía", func() {
		guide := container.NewVBox(
			heading("Empezar con una plantilla", 16, foreground), wrappedLabel("Abre Biblioteca de efectos, elige una plantilla y cámbiale el nombre. Puedes editar todas sus capas y guardar el resultado."),
			heading("Capas y selección", 16, foreground), wrappedLabel("Selecciona una capa. Izquierdo incluye teclas; derecho excluye. Usa Ninguna antes de seleccionar una zona. Las capas posteriores se dibujan sobre las anteriores. Activa Sin fondo para dejar visible la iluminación inferior."),
			heading("Crear movimiento propio", 16, foreground), wrappedLabel("Añade una capa de fotogramas clave, ajusta el tiempo, pinta y añade cuadros. Los generadores se pueden convertir en fotogramas para retocarlos. Para reacciones, usa Halo u Ondas al pulsar y prueba las pulsaciones."),
			heading("Compartir y reproducir", 16, foreground), wrappedLabel("Exporta JSON para conservar tu proyecto. Imagen / GIF convierte imágenes en capas editables. El cable permite reproducir RGB animado; por 2.4 GHz guarda un fotograma o anima el brillo por 21 bandas con una paleta del teclado. Crear perfil de este efecto conserva la composición para un juego o aplicación."),
		)
		scroll := container.NewVScroll(guide)
		scroll.SetMinSize(fyne.NewSize(530, 360))
		popup := dialog.NewCustom("Guía de Crear", "Cerrar", scroll, s.window)
		popup.Resize(fyne.NewSize(590, 450))
		popup.Show()
	})
	previewToggle := widget.NewButtonWithIcon("Pausar vista previa", theme.MediaPauseIcon(), nil)
	previewToggle.OnTapped = func() {
		e.preview = !e.preview
		if e.preview {
			e.started = time.Now().Add(-time.Duration(e.cursor.Value * float64(time.Second)))
			e.presses = map[uint8]float64{}
		}
		e.draw(time.Now())
	}
	e.play = widget.NewButtonWithIcon("Reproducir al Aula", theme.MediaPlayIcon(), func() {
		if s.custom != nil {
			s.stopCustomManually()
			return
		}
		s.startCustom(e.doc, "editor")
	})
	e.play.Importance = widget.HighImportance
	bandPlay := widget.NewButtonWithIcon("Reproducir · 2.4 GHz", theme.MediaPlayIcon(), func() {
		if s.custom != nil {
			s.stopCustomManually()
			return
		}
		s.chooseBandPlayback(e.doc.Clone(), "editor")
	})
	bandPlay.Importance = widget.HighImportance
	e.apply = widget.NewButton("Guardar fotograma en el Aula", func() { s.applyCustomFrame(e.frame) })
	timeline := card(container.NewVBox(container.NewBorder(nil, nil, heading("Línea de tiempo", 16, foreground), e.timing), container.NewGridWithColumns(2, e.cursor, container.NewBorder(nil, nil, heading("Duración", 13, muted), nil, e.duration)), e.markerRow, e.frameActions), 0)
	previewCard := card(container.NewBorder(container.NewVBox(container.NewBorder(nil, nil, heading("Lienzo del teclado", 17, foreground), container.NewHBox(help, previewToggle)), container.NewHBox(e.mode, backgroundCheck), container.NewBorder(nil, nil, container.NewHBox(e.selectionShape, all, none, invert), e.region, e.selection), heading("Izquierdo incluye · derecho excluye · arrastra con Área para seleccionar en bloque", 12, muted)), container.NewVBox(e.status, backgroundStatus), nil, nil, e.board), 0)
	center := container.NewBorder(nil, container.NewVBox(timeline, container.NewGridWithColumns(2, container.NewStack(e.play, bandPlay), e.apply)), nil, nil, previewCard)
	s.previewPress = func(index uint8) {
		if e.mode.Selected != "Probar pulsaciones" {
			return
		}
		e.presses[index] = time.Since(e.started).Seconds()
		if !e.preview {
			e.preview = true
		}
		e.draw(time.Now())
	}
	s.pollEditor = func(now time.Time) {
		if e.libraryPreview != nil {
			e.libraryPreview(now)
		}
		if !s.creatorTab {
			return
		}
		e.draw(now)
		if e.preview && previewToggle.Text != "Pausar vista previa" {
			previewToggle.SetText("Pausar vista previa")
			previewToggle.SetIcon(theme.MediaPauseIcon())
		} else if !e.preview && previewToggle.Text != "Reproducir vista previa" {
			previewToggle.SetText("Reproducir vista previa")
			previewToggle.SetIcon(theme.MediaPlayIcon())
		}
	}
	s.availability = append(s.availability, func() {
		visible(e.play, s.active == cable)
		visible(bandPlay, s.active == receiver)
		setActionEnabled(bandPlay, s.custom != nil || (!s.busy && s.active == receiver))
		setActionEnabled(e.play, s.custom != nil || (!s.busy && s.active == cable))
		visible(e.apply, s.active != bluetooth)
		setActionEnabled(e.apply, !s.busy && s.hasConfigTransport())
		if s.custom != nil {
			bandPlay.SetText("Detener animación por bandas")
			bandPlay.SetIcon(theme.MediaStopIcon())
			e.play.SetText("Detener reproducción")
			e.play.SetIcon(theme.MediaStopIcon())
		} else {
			bandPlay.SetText("Reproducir · 2.4 GHz")
			bandPlay.SetIcon(theme.MediaPlayIcon())
			e.play.SetText("Reproducir al Aula")
			e.play.SetIcon(theme.MediaPlayIcon())
			if s.active == receiver {
				e.status.SetText("2.4 GHz · fotograma RGB estático o animación de brillo por 21 bandas.")
			} else if s.active == bluetooth {
				e.status.SetText("Bluetooth · diseño local; configuración RGB requiere cable o receptor.")
			} else if s.active == cable {
				e.status.SetText("USB disponible para animaciones en directo.")
			}
		}
	})
	e.refreshLibrary()
	e.refresh()
	e.updateHistoryButtons()
	e.draw(time.Now())
	sidebar := container.NewVSplit(left, inspector)
	sidebar.SetOffset(.27)
	return container.NewBorder(documentToolbar, nil, sidebar, nil, center)
}

func (e *customEditor) layer() *effects.Layer { return &e.doc.Layers[e.selected] }
func (e *customEditor) changed() {
	e.recordHistory()
	e.dirty = true
	if e.studio.custom != nil && e.studio.custom.origin == "editor" && e.doc.Validate(e.studio.board.keys) == nil {
		e.studio.custom.composition = e.doc.Clone()
	}
	e.draw(time.Now())
}
func (e *customEditor) refresh() {
	e.updating = true
	e.name.SetText(e.doc.Name)
	l := e.layer()
	e.layerName.SetText(l.Name)
	e.kind.SetSelected(l.Kind.Label())
	e.visible.SetChecked(l.Visible)
	e.noBackground.SetChecked(l.NoBackground)
	switch l.ColorMode {
	case effects.ColorRainbow:
		e.colorMode.SetSelectedIndex(1)
	case effects.ColorPalette:
		e.colorMode.SetSelectedIndex(2)
	default:
		e.colorMode.SetSelectedIndex(0)
	}
	if i := slices.Index(effects.BlendModes, l.Blend); i >= 0 {
		e.blend.SetSelectedIndex(i)
	}
	if i := slices.Index(effects.Directions, l.DirectionValue()); i >= 0 {
		e.direction.SetSelectedIndex(i)
	}
	e.width.SetValue(l.WidthValue())
	e.density.SetValue(l.DensityValue())
	e.fade.SetValue(l.FadeValue())
	e.speed.SetValue(l.Speed)
	e.opacity.SetValue(l.Opacity)
	e.duration.SetValue(e.doc.Duration)
	e.cursor.Max = e.doc.Duration - .25
	e.cursor.SetValue(min(e.cursor.Value, e.cursor.Max))
	e.layers.UnselectAll()
	e.layers.Refresh()
	e.layers.Select(e.selected)
	e.updating = false
	e.refreshColors()
	e.refreshValues()
	e.refreshSelection()
	e.refreshFrames()
	e.draw(time.Now())
}
func (e *customEditor) refreshValues() {
	layer := e.layer()
	animated := layer.Kind.Motion()
	visible(e.paletteRow, layer.Kind != effects.Timeline)
	visible(e.paletteEdit, layer.ColorMode == effects.ColorPalette)
	visible(e.primaryRow, layer.Kind.UsesColors() && layer.ColorMode == "")
	visible(e.secondaryRow, layer.Kind.UsesColors() && layer.Kind != effects.Solid && !(layer.Kind == effects.Gradient && layer.ColorMode != "") && (!layer.NoBackground || !layer.Kind.SupportsBackground()))
	visible(e.noBackground, layer.Kind.SupportsBackground())
	visible(e.speedRow, animated && layer.Kind != effects.Reactive)
	visible(e.directionRow, layer.Kind.UsesDirection())
	visible(e.widthRow, layer.Kind.UsesWidth())
	visible(e.densityRow, layer.Kind.UsesDensity())
	visible(e.fadeRow, layer.Kind.Reactive())
	visible(e.bakeButton, layer.Kind != effects.Timeline && !layer.Kind.Reactive())
	e.widthLabel.SetText(fmt.Sprintf("Anchura · %.0f %%", layer.WidthValue()*100))
	e.densityLabel.SetText(fmt.Sprintf("Densidad · %.1f", layer.DensityValue()))
	e.fadeLabel.SetText(fmt.Sprintf("Desvanecimiento · %.1f s", layer.FadeValue()))
	if animated {
		e.layerValues.SetText(fmt.Sprintf("%.2f ciclos/s · %.0f %%", layer.Speed, layer.Opacity*100))
	} else {
		e.layerValues.SetText(fmt.Sprintf("%.0f %% de opacidad", layer.Opacity*100))
	}
}
func (e *customEditor) refreshSelection() {
	l := e.layer()
	n := len(l.Keys)
	if l.All {
		n = len(e.board.keys)
	}
	e.selection.SetText(fmt.Sprintf("%d teclas seleccionadas", n))
	if e.paintTools != nil {
		visible(e.paintTools, l.Kind == effects.Timeline && e.mode.Selected == "Pintar")
	}
	if e.mode.Selected == "Seleccionar" {
		e.board.setSelectedKeys(l.Keys, l.All)
	} else {
		e.board.setSelectedKeys(nil, false)
	}
}
func (e *customEditor) refreshColors() {
	for _, pair := range []struct {
		button *widget.Button
		chip   *canvas.Rectangle
		v      effects.RGB
	}{{e.primary, e.primaryChip, e.layer().Primary}, {e.secondary, e.secondaryChip, e.layer().Secondary}, {e.brush, e.brushChip, e.brushColor}, {e.brushBButton, e.brushBChip, e.brushB}} {
		c := toNRGBA(pair.v)
		pair.button.SetText(paintHex(c))
		pair.chip.FillColor = c
		pair.chip.Refresh()
	}
}
func toNRGBA(v effects.RGB) color.NRGBA { return color.NRGBA{R: v[0], G: v[1], B: v[2], A: 255} }
func (e *customEditor) colorControl(get func() effects.RGB, set func(effects.RGB)) (*widget.Button, *canvas.Rectangle) {
	chip := canvas.NewRectangle(toNRGBA(get()))
	chip.CornerRadius = 4
	chip.SetMinSize(fyne.NewSize(20, 20))
	button := widget.NewButtonWithIcon("", theme.ColorPaletteIcon(), func() {
		showPaintDialog(e.studio.window, toNRGBA(get()), func(c color.NRGBA) { set(effects.RGB{c.R, c.G, c.B}) })
	})
	return button, chip
}
func (e *customEditor) tap(key keylayout.Key) {
	e.studio.window.Canvas().Unfocus()
	l := e.layer()
	switch e.mode.Selected {
	case "Seleccionar":
		e.selectKeys(key, true)
	case "Pintar":
		if l.Kind != effects.Timeline {
			e.status.SetText("Usa una capa de fotogramas clave para pintar.")
			return
		}
		if !l.Contains(key.LightIndex) {
			e.status.SetText("Selecciona esa tecla en la capa primero.")
			return
		}
		if l.Frames[e.selectedFrame].Colors == nil {
			l.Frames[e.selectedFrame].Colors = map[uint8]effects.RGB{}
		}
		l.Frames[e.selectedFrame].Colors[key.LightIndex] = e.brushColor
		delete(l.Frames[e.selectedFrame].Alpha, key.LightIndex)
		e.preview = false
		e.changed()
	default:
		e.studio.previewPress(key.LightIndex)
		e.studio.pressCustom(key.LightIndex)
	}
}
func (e *customEditor) selectRegion(region string) {
	l := e.layer()
	l.All = false
	l.Keys = nil
	for _, k := range e.board.keys {
		if regionContains(region, k) {
			l.Keys = append(l.Keys, k.LightIndex)
		}
	}
	e.mode.SetSelected("Seleccionar")
	e.changed()
	e.refreshSelection()
}
func regionContains(region string, k keylayout.Key) bool {
	switch region {
	case "WASD":
		return slices.Contains([]uint8{aula.KeyW, aula.KeyA, aula.KeyS, aula.KeyD}, k.LightIndex)
	case "Alfanuméricas":
		return k.Rect.X < 535 && k.Rect.Y >= 90
	case "Fila de funciones":
		return k.Rect.Y < 80
	case "Fila de números":
		return k.Rect.Y >= 80 && k.Rect.Y < 120
	case "Fila QWERTY":
		return k.Rect.Y >= 120 && k.Rect.Y < 150
	case "Fila ASDF":
		return k.Rect.Y >= 150 && k.Rect.Y < 187
	case "Fila ZXCV":
		return k.Rect.Y >= 187 && k.Rect.Y < 222
	case "Fila inferior":
		return k.Rect.Y >= 222
	case "Flechas":
		return slices.Contains([]uint8{aula.KeyUp, aula.KeyDown, aula.KeyLeft, aula.KeyRight}, k.LightIndex)
	case "Bloque numérico":
		return k.Rect.X >= 640
	}
	return false
}
func (e *customEditor) draw(now time.Time) {
	if e.board == nil || e.cursor == nil {
		return
	}
	seconds := e.cursor.Value
	if e.preview {
		seconds = now.Sub(e.started).Seconds()
		e.updating = true
		e.cursor.SetValue(min(e.cursor.Max, seconds-e.doc.Duration*float64(int(seconds/e.doc.Duration))))
		e.updating = false
	}
	if session := e.studio.custom; session != nil && session.origin == "editor" {
		e.frame = session.frame
		label := "En directo"
		if session.bandPalette != 0 {
			label = "Vista estimada de bandas"
		}
		e.status.SetText(fmt.Sprintf("%s · %d fotogramas confirmados", label, session.acked.Load()))
	} else {
		for key, at := range e.presses {
			if seconds-at > effects.MaxReactiveDuration {
				delete(e.presses, key)
			}
		}
		e.frame = effects.Render(e.doc, e.board.keys, seconds, e.presses)
	}
	e.board.setColors(visualFrame(e.frame))
	e.timing.SetText(fmt.Sprintf("%.2f / %.1f s", e.cursor.Value, e.doc.Duration))
}
func (e *customEditor) refreshFrames() {
	l := e.layer()
	show := l.Kind == effects.Timeline
	visible(e.framePanel, show)
	if e.frameActions != nil {
		visible(e.frameActions, show)
	}
	if e.markerRow != nil {
		visible(e.markerRow, show)
	}
	if !show {
		return
	}
	e.selectedFrame = min(max(0, e.selectedFrame), len(l.Frames)-1)
	options := make([]string, len(l.Frames))
	for i, f := range l.Frames {
		options[i] = fmt.Sprintf("%.2f s", f.At)
	}
	e.updating = true
	e.frames.SetOptions(options)
	e.frames.SetSelectedIndex(e.selectedFrame)
	if e.frameTime != nil {
		e.frameTime.SetText(fmt.Sprintf("%.2f", l.Frames[e.selectedFrame].At))
	}
	if e.easing != nil {
		index := slices.Index(effects.Easings, l.Frames[e.selectedFrame].Ease)
		e.easing.SetSelectedIndex(max(0, index))
	}
	e.updating = false
	e.refreshFrameMarkers()
	setActionEnabled(e.removeFrame, len(l.Frames) > 1)
	setActionEnabled(e.addFrame, len(l.Frames) < 100)
}
func (e *customEditor) addKeyframe() {
	l := e.layer()
	if l.Kind != effects.Timeline || len(l.Frames) >= 100 {
		return
	}
	at := e.cursor.Value
	for i, f := range l.Frames {
		if f.At == at {
			e.selectFrame(i)
			return
		}
		delta := math.Abs(f.At - at)
		if min(delta, e.doc.Duration-delta) < .25 {
			e.status.SetText("Separa los fotogramas al menos 0,25 s.")
			return
		}
	}
	colors := make(map[uint8]effects.RGB)
	var alpha map[uint8]float64
	if len(l.Frames) > 0 {
		alpha = maps.Clone(l.Frames[e.selectedFrame].Alpha)
		for k, v := range l.Frames[e.selectedFrame].Colors {
			colors[k] = v
		}
	}
	l.Frames = append(l.Frames, effects.Keyframe{At: at, Colors: colors, Alpha: alpha})
	sort.Slice(l.Frames, func(i, j int) bool { return l.Frames[i].At < l.Frames[j].At })
	for i, f := range l.Frames {
		if f.At == at {
			e.selectedFrame = i
			break
		}
	}
	e.preview = false
	e.mode.SetSelected("Pintar")
	e.changed()
	e.refreshFrames()
}
func (e *customEditor) removeKeyframe() {
	l := e.layer()
	if len(l.Frames) <= 1 {
		return
	}
	l.Frames = slices.Delete(l.Frames, e.selectedFrame, e.selectedFrame+1)
	e.selectedFrame = min(e.selectedFrame, len(l.Frames)-1)
	e.cursor.SetValue(l.Frames[e.selectedFrame].At)
	e.changed()
	e.refreshFrames()
}
func (e *customEditor) moveLayer(delta int) {
	next := e.selected + delta
	if next < 0 || next >= len(e.doc.Layers) {
		return
	}
	e.doc.Layers[e.selected], e.doc.Layers[next] = e.doc.Layers[next], e.doc.Layers[e.selected]
	e.selected = next
	e.changed()
	e.refresh()
}

type profileEffectTarget struct {
	name string
	save func(effects.Composition) error
}

func (e *customEditor) replace(doc effects.Composition) { e.replaceForProfile(doc, nil) }

func (e *customEditor) replaceForProfile(doc effects.Composition, target *profileEffectTarget) {
	if err := doc.Validate(e.board.keys); err != nil {
		e.status.SetText(err.Error())
		return
	}
	load := func() {
		e.profileTarget = target
		if target != nil {
			e.profileLabel.SetText("Editando efecto del perfil · " + target.name)
			e.profileLabel.Show()
			e.save.SetText("Guardar en perfil")
		} else {
			e.profileLabel.Hide()
			e.save.SetText("Guardar")
		}
		e.doc = doc.Clone()
		e.historyDoc = e.doc.Clone()
		e.undoDocs = nil
		e.redoDocs = nil
		e.updateHistoryButtons()
		e.selected, e.selectedFrame = 0, 0
		e.started = time.Now()
		e.presses = map[uint8]float64{}
		e.dirty = false
		e.preview = true
		if session := e.studio.custom; session != nil && session.origin == "editor" {
			session.composition = e.doc.Clone()
			session.started = time.Now()
			session.presses = map[uint8]float64{}
		}
		e.refresh()
		if target != nil && e.studio.showCreator != nil {
			e.studio.showCreator()
		}
	}
	if e.dirty {
		dialog.NewConfirm("Cambiar efecto", "Hay cambios sin guardar. ¿Abrir otro efecto?", func(ok bool) {
			if ok {
				load()
			}
		}, e.studio.window).Show()
	} else {
		load()
	}
}
func (e *customEditor) refreshLibrary() {
	names := make([]string, len(e.library.Effects))
	for i, d := range e.library.Effects {
		names[i] = d.Name
	}
	e.librarySelect.SetOptions(names)
	if e.loadErr != nil {
		e.status.SetText(e.loadErr.Error())
	}
}
func (e *customEditor) saveDocument() {
	if err := e.doc.Validate(e.board.keys); err != nil {
		e.status.SetText(err.Error())
		return
	}
	if e.profileTarget != nil {
		if err := e.profileTarget.save(e.doc.Clone()); err != nil {
			e.status.SetText(err.Error())
			return
		}
		e.dirty = false
		e.status.SetText("Efecto actualizado en el perfil " + e.profileTarget.name + ".")
		e.studio.showProfiles()
		return
	}
	if e.loadErr != nil {
		e.status.SetText(e.loadErr.Error())
		return
	}
	library := effectsLibrary{Effects: slices.Clone(e.library.Effects)}
	found := false
	for i, d := range library.Effects {
		if d.Name == e.doc.Name {
			library.Effects[i] = e.doc.Clone()
			found = true
			break
		}
	}
	if !found {
		library.Effects = append(library.Effects, e.doc.Clone())
	}
	if err := saveLocal(effectsFile, library); err != nil {
		e.status.SetText(err.Error())
		return
	}
	e.library = library
	e.dirty = false
	e.refreshLibrary()
	e.librarySelect.SetSelected(e.doc.Name)
	e.status.SetText("Efecto guardado en la biblioteca.")
}
func (e *customEditor) importDocument() {
	picker := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			e.status.SetText(err.Error())
			return
		}
		if reader == nil {
			return
		}
		defer reader.Close()
		data, err := io.ReadAll(io.LimitReader(reader, (8<<20)+1))
		if err != nil {
			e.status.SetText(err.Error())
			return
		}
		if len(data) > 8<<20 {
			e.status.SetText("Archivo de efecto superior a 8 MiB.")
			return
		}
		var doc effects.Composition
		var format struct {
			Version *int `json:"version"`
		}
		if err = json.Unmarshal(data, &format); err == nil {
			if format.Version != nil {
				err = json.Unmarshal(data, &doc)
			} else {
				doc, err = effects.ImportKeylux(data, e.board.keys)
			}
		}
		if err != nil {
			e.status.SetText(err.Error())
			return
		}
		e.replace(doc)
		if format.Version == nil {
			e.status.SetText("KLX adaptado desde el F75. Revisa las teclas compartidas, los generadores y los tiempos suavizados.")
		}
	}, e.studio.window)
	picker.SetFilter(storage.NewExtensionFileFilter([]string{".json", ".klx"}))
	picker.Show()
}
func (e *customEditor) exportDocument() {
	if err := e.doc.Validate(e.board.keys); err != nil {
		e.status.SetText(err.Error())
		return
	}
	format := widget.NewRadioGroup([]string{"JSON F108 · proyecto editable", "KLX Keylux · animación F75"}, nil)
	format.Required = true
	format.SetSelected("JSON F108 · proyecto editable")
	info := wrappedLabel("JSON conserva capas, transparencia, zonas, generadores y reacciones. KLX renderiza la composición temporal en fotogramas para las teclas compartidas con el F75. La zona numérica y las reacciones en vivo requieren JSON. PNG/JPEG/GIF se importan desde Imagen / GIF.")
	dialog.ShowCustomConfirm("Formato de exportación", "Continuar", "Cancelar", container.NewVBox(format, info), func(ok bool) {
		if !ok {
			return
		}
		doc := e.doc.Clone()
		extension := ".json"
		var data []byte
		var err error
		if format.Selected == "KLX Keylux · animación F75" {
			extension = ".klx"
			data, err = effects.ExportKeylux(doc, e.board.keys)
		} else {
			data, err = json.MarshalIndent(doc, "", "  ")
		}
		if err != nil {
			e.status.SetText(err.Error())
			return
		}
		picker := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil {
				e.status.SetText(err.Error())
				return
			}
			if writer == nil {
				return
			}
			_, writeErr := writer.Write(data)
			closeErr := writer.Close()
			if writeErr != nil {
				e.status.SetText(writeErr.Error())
			} else if closeErr != nil {
				e.status.SetText(closeErr.Error())
			} else {
				e.status.SetText("Efecto exportado en " + extension + ".")
			}
		}, e.studio.window)
		picker.SetFileName(strings.ReplaceAll(doc.Name, "/", "-") + extension)
		picker.SetFilter(storage.NewExtensionFileFilter([]string{extension}))
		picker.Show()
	}, e.studio.window)
}
