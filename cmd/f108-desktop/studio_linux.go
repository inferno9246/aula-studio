package main

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"slices"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/inferno9246/aula-studio/internal/effects"
	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/internal/music"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

const (
	receiver  = "2.4 GHz"
	cable     = "Cable directo"
	bluetooth = "Bluetooth"
)

type lightingStudio struct {
	postUI             func(func())
	speedSlider        *widget.Slider
	syncNativeControls func(aula.LightingConfig)
	hideToTray         func()
	window             fyne.Window
	device             lightingDevice
	ctx                context.Context
	status             studioStatus
	statusRow          *fyne.Container
	connectionLight    *canvas.Circle
	presets            fyne.CanvasObject
	board              *keyboardPreview
	config             aula.LightingConfig
	paint              color.NRGBA
	draft              map[uint8]color.NRGBA
	draftBrightness    uint8
	draftEdited        bool
	selectedPaintKey   uint8
	paintAll           bool

	perKey, snapshot, busy, uploadingLCD bool
	liveRGB, lightingTab                 bool
	cancelRGB                            context.CancelFunc
	rgbDone                              <-chan struct{}
	connectionVersion                    uint64
	connected                            aula.Connections
	active                               string
	started, tappedAt                    time.Time
	tapped                               keylayout.Key

	applyButton, readButton, effectTab, perKeyTab     *widget.Button
	useSample                                         *widget.Button
	brightnessSlider                                  *widget.Slider
	colorButton, clearButton, eraseButton, fillButton *widget.Button
	paintTarget                                       *widget.Label
	connection, source, notice                        *widget.Label
	brightnessValue, speedValue                       *widget.Label
	modeRow, brightnessRow, speedRow                  *fyne.Container
	directionRow, colorRow                            *fyne.Container
	direction                                         *widget.Select
	draftRow                                          *fyne.Container
	multicolor                                        *widget.Check
	chip                                              *canvas.Rectangle
	availability                                      []func()
	refreshKeyEditor                                  func()
	refreshTransportTabs                              func()
	endRecording                                      func()
	audio                                             *music.Player
	cancelMusic                                       context.CancelFunc
	musicStarted                                      bool
	pollMusic                                         func()
	custom                                            *effectSession
	pollEditor, pollProfiles                          func(time.Time)
	refreshProfiles                                   func()
	refreshMacros                                     func()
	createEffectProfile                               func(effects.Composition)
	editProfileEffect                                 func(effects.Composition, *profileEffectTarget)
	showProfiles                                      func()
	showCreator                                       func()
	openEffectsLibrary                                func()
	creatorTab, profilesTab                           bool
	previewPress                                      func(uint8)
	backgroundInput                                   bool
	backgroundChecks                                  []*widget.Check
	backgroundStatus                                  []*widget.Label
	effectInput                                       *effectInputWatch
	automatic                                         *automaticProfiles
}

func newLightingStudio(ctx context.Context, window fyne.Window, keys []keylayout.Key, device lightingDevice) *lightingStudio {
	s := &lightingStudio{
		ctx: ctx, window: window, device: device, lightingTab: true, automatic: &automaticProfiles{},
		config: aula.LightingConfig{Mode: aula.ModeRolling, Brightness: 3, Speed: 3, Colorful: true},
		paint:  rgb(0x289bdf), draft: make(map[uint8]color.NRGBA), started: time.Now(),
	}
	var previous savedLighting
	if loadLocal(lightingFile, &previous) == nil && previous.Effect != nil {
		cfg := *previous.Effect
		if cfg.Mode >= 0 && int(cfg.Mode) < len(effectNames) && cfg.Brightness <= 5 && cfg.Speed <= 5 && cfg.Direction <= 1 {
			s.config = cfg
			s.paint = rgb(uint32(cfg.R)<<16 | uint32(cfg.G)<<8 | uint32(cfg.B))
		}
	}
	s.board = newKeyboardPreview(keys, s.tapKey)
	s.board.dragKey = func(key keylayout.Key) {
		if s.perKey && !s.liveRGB {
			s.tapKey(key)
		}
	}
	s.board.secondaryKey = func(key keylayout.Key) {
		if s.perKey && !s.liveRGB {
			delete(s.draft, key.LightIndex)
			s.selectedPaintKey = key.LightIndex
			s.paintAll = false
			s.draftEdited = true
			s.editPreview()
		}
	}
	s.draftBrightness = s.config.Brightness
	var history savedPerKey
	if err := loadLocal(perKeyFile, &history); err == nil && history.Keys != nil && history.Brightness <= 5 {
		s.draftBrightness = history.Brightness
		for _, key := range s.board.keys {
			if hex, ok := history.Keys[strconv.Itoa(int(key.LightIndex))]; ok && len(hex) == 7 && hex[0] == '#' {
				if value, err := strconv.ParseUint(hex[1:], 16, 24); err == nil {
					s.draft[key.LightIndex] = rgb(uint32(value))
				}
			}
		}
	}
	return s
}

func (s *lightingStudio) content() fyne.CanvasObject {
	s.connection = widget.NewLabel("Sin conexión activa")
	s.connection.Alignment = fyne.TextAlignTrailing
	s.source = widget.NewLabel("")
	s.source.Importance = widget.MediumImportance
	s.source.Wrapping = fyne.TextWrapWord
	s.notice = widget.NewLabel("")
	s.notice.Wrapping = fyne.TextWrapWord
	s.notice.Importance = widget.MediumImportance
	s.readButton = widget.NewButtonWithIcon("RGB en vivo", theme.ViewRefreshIcon(), s.toggleRGBView)
	s.useSample = widget.NewButton("Editar copia", s.editSnapshot)
	s.applyButton = widget.NewButtonWithIcon("Aplicar al teclado", theme.ConfirmIcon(), s.apply)
	s.applyButton.Importance = widget.HighImportance

	state := s.statusBar()
	if s.hideToTray != nil {
		minimize := widget.NewButtonWithIcon("A la bandeja", theme.MoveDownIcon(), s.hideToTray)
		minimize.Importance = widget.LowImportance
		state = container.NewHBox(state, widget.NewSeparator(), minimize)
	}
	header := container.NewBorder(nil, nil, container.NewHBox(brandImage(), widget.NewSeparator(), heading("Studio", 21, foreground), inset(heading("F108 Pro", 14, muted), 6)), state)
	readWidth := canvas.NewRectangle(color.Transparent)
	readWidth.SetMinSize(fyne.NewSize(250, 0))
	readActions := container.NewStack(readWidth, container.NewHBox(layout.NewSpacer(), s.useSample, s.readButton))
	preview := card(container.NewBorder(
		container.NewBorder(nil, nil, heading("Vista del teclado", 18, foreground), readActions),
		container.NewVBox(widget.NewSeparator(), s.source), nil, nil, studioStage(s.board),
	), 0)
	right := s.inspector()
	workspace := container.NewBorder(nil, nil, nil, right, container.NewBorder(nil, s.presets, nil, nil, preview))
	lighting := container.NewTabItemWithIcon("Iluminación", theme.ColorPaletteIcon(), workspace)
	deviceTab := container.NewTabItemWithIcon("Dispositivo", theme.SettingsIcon(), s.devicePanel())
	display := container.NewTabItemWithIcon("Pantalla", theme.DesktopIcon(), s.displayPanel())
	creator := container.NewTabItemWithIcon("Crear", theme.DocumentCreateIcon(), s.customEditorPanel())
	profiles := container.NewTabItemWithIcon("Perfiles", theme.AccountIcon(), s.profilesPanel())
	macros := container.NewTabItemWithIcon("Macros", theme.ListIcon(), s.macrosPanel())
	allTabs := []*container.TabItem{
		lighting, creator,
		container.NewTabItemWithIcon("Música", theme.MediaMusicIcon(), s.musicPanel()),
		profiles,
		container.NewTabItemWithIcon("Teclas", theme.GridIcon(), s.keysPanel()),
		macros, display, deviceTab,
	}
	for _, tab := range []*container.TabItem{creator, profiles, macros} {
		tab.Content = container.NewScroll(tab.Content)
	}
	tabs := container.NewAppTabs(allTabs...)
	tabs.SetTabLocation(container.TabLocationLeading)
	s.showProfiles = func() { tabs.Select(profiles) }
	s.showCreator = func() { tabs.Select(creator) }
	onSelected := func(item *container.TabItem) {
		s.lightingTab = item.Text == "Iluminación"
		s.creatorTab, s.profilesTab = item.Text == "Crear", item.Text == "Perfiles"
		s.updateEffectInput()
		if s.profilesTab && s.refreshProfiles != nil {
			s.refreshProfiles()
		}
		s.updateRGBView()
		if item.Text != "Macros" {
			s.endRecording()
		} else if s.refreshMacros != nil {
			s.refreshMacros()
		}
		if item.Text == "Teclas" {
			s.refreshKeyEditor()
		}
	}
	tabs.OnSelected = onSelected
	s.refreshTransportTabs = func() {
		items := allTabs
		if s.active == bluetooth {
			items = []*container.TabItem{creator, profiles, deviceTab}
		} else if s.active == receiver {
			items = make([]*container.TabItem, 0, len(allTabs)-1)
			for _, item := range allTabs {
				if item != display {
					items = append(items, item)
				}
			}
		}
		if len(items) == len(tabs.Items) {
			return
		}
		previous := tabs.Selected()
		next := previous
		if !slices.Contains(items, previous) {
			if s.active == bluetooth {
				next = deviceTab
			} else {
				next = lighting
			}
		}
		// AppTabs keeps its selection by index when SetItems changes the list.
		// Preserve the selected item and its draft across transport changes.
		tabs.OnSelected = nil
		tabs.SetItems(items)
		tabs.Select(next)
		tabs.OnSelected = onSelected
		if next != previous {
			onSelected(next)
		}
	}
	content := container.NewBorder(container.NewVBox(header, widget.NewSeparator()), s.notice, nil, nil, tabs)
	s.window.Canvas().SetOnTypedKey(func(event *fyne.KeyEvent) {
		if s.window.Canvas().Focused() != nil || s.window.Canvas().Overlays().Top() != nil {
			return
		}
		if index := aula.KeyNameToIndex[macroKey(event.Name)]; index != 0 {
			if s.creatorTab && s.previewPress != nil {
				s.previewPress(index)
			}
			s.pressCustom(index)
		}
	})
	s.updateConnection()
	s.updateControls()
	return inset(content, 14)
}

func (s *lightingStudio) inspector() fyne.CanvasObject {
	s.effectTab = widget.NewButton("Efectos", func() { s.selectEditor(false) })
	s.perKeyTab = widget.NewButton("Por tecla", func() { s.selectEditor(true) })
	mode := widget.NewSelect(effectNames, nil)
	mode.SetSelected(effectNames[s.config.Mode])
	mode.OnChanged = func(name string) {
		for i, option := range effectNames {
			if option == name {
				s.config.Mode = aula.LightingMode(i)
				break
			}
		}
		s.editPreview()
	}
	s.modeRow = container.NewVBox(heading("Efecto del teclado", 13, muted), mode)

	s.chip = canvas.NewRectangle(s.paint)
	s.chip.CornerRadius = 5
	s.chip.SetMinSize(fyne.NewSize(22, 22))
	s.colorButton = widget.NewButtonWithIcon("", theme.ColorPaletteIcon(), s.chooseColor)
	s.colorRow = container.NewBorder(nil, nil, container.NewHBox(heading("Color", 13, muted), s.chip), nil, s.colorButton)
	s.multicolor = widget.NewCheck("Multicolor", func(value bool) {
		s.config.Colorful = value
		s.editPreview()
	})
	s.multicolor.Checked = s.config.Colorful
	s.brightnessValue, s.brightnessRow, s.brightnessSlider = sliderRow("Brillo", s.config.Brightness, func(value uint8) {
		if s.perKey {
			s.draftBrightness = value
		} else {
			s.config.Brightness = value
		}
		s.editPreview()
	})
	s.speedValue, s.speedRow, s.speedSlider = sliderRow("Velocidad", s.config.Speed, func(value uint8) {
		s.config.Speed = value
		s.editPreview()
	})
	s.direction = widget.NewSelect(nil, nil)
	s.direction.OnChanged = func(string) {
		s.config.Direction = uint8(max(0, s.direction.SelectedIndex()))
		s.editPreview()
	}
	s.directionRow = container.NewVBox(heading("Dirección", 13, muted), s.direction)

	s.fillButton = widget.NewButton("Pintar todo", func() {
		s.paintAll, s.selectedPaintKey, s.draftEdited = true, 0, true
		for _, key := range s.board.keys {
			s.draft[key.LightIndex] = s.paint
		}
		s.editPreview()
	})
	s.clearButton = widget.NewButton("Limpiar todo", func() {
		clear(s.draft)
		s.paintAll, s.selectedPaintKey, s.draftEdited = false, 0, true
		s.editPreview()
	})
	s.eraseButton = widget.NewButton("Borrar tecla", func() {
		if s.selectedPaintKey != 0 {
			delete(s.draft, s.selectedPaintKey)
			s.draftEdited = true
			s.editPreview()
		}
	})
	s.paintTarget = wrappedLabel("")
	palette := widget.NewSelect(nil, nil)
	for _, entry := range lightingPalettes {
		palette.Options = append(palette.Options, entry.name)
	}
	palette.PlaceHolder = "Elegir una paleta"
	palette.OnChanged = func(string) {
		if i := palette.SelectedIndex(); i >= 0 {
			applyPalette(s.draft, s.board.keys, lightingPalettes[i])
			s.paintAll, s.selectedPaintKey, s.draftEdited = false, 0, true
			s.editPreview()
			palette.ClearSelected()
		}
	}
	s.draftRow = container.NewVBox(
		s.paintTarget,
		container.NewGridWithColumns(2, s.fillButton, s.eraseButton), s.clearButton,
		heading("Paletas estáticas", 13, muted), palette,
		wrappedLabel("Pinta con clic o arrastre. Clic derecho borra una tecla."),
	)

	softwareEffects := widget.NewButtonWithIcon("Biblioteca de efectos", theme.SearchIcon(), func() {
		if s.openEffectsLibrary != nil {
			s.openEffectsLibrary()
		}
	})
	s.syncNativeControls = func(cfg aula.LightingConfig) {
		s.perKey = false
		s.config = cfg
		s.paint = rgb(uint32(cfg.R)<<16 | uint32(cfg.G)<<8 | uint32(cfg.B))
		s.multicolor.SetChecked(cfg.Colorful)
		mode.SetSelectedIndex(int(cfg.Mode))
		s.brightnessSlider.SetValue(float64(cfg.Brightness))
		s.speedSlider.SetValue(float64(cfg.Speed))
		if len(directionOptions(cfg.Mode)) > 0 {
			s.direction.SetSelectedIndex(int(cfg.Direction))
		}
		s.editPreview()
	}
	s.presets = s.quickLighting(mode, softwareEffects)
	softwareEffects.Importance = widget.LowImportance
	stopEffect := widget.NewButtonWithIcon("Detener efecto propio", theme.MediaStopIcon(), s.stopCustomManually)
	s.availability = append(s.availability, func() { visible(stopEffect, s.custom != nil); setActionEnabled(stopEffect, s.custom != nil) })
	zones := widget.NewButtonWithIcon("Barra AULA y luces laterales", theme.InfoIcon(), func() { showAuxiliaryLights(s.window) })
	form := container.NewVBox(
		container.NewGridWithColumns(2, s.effectTab, s.perKeyTab), widget.NewSeparator(),
		s.modeRow, s.colorRow, s.multicolor, s.brightnessRow, s.speedRow, s.directionRow, s.draftRow, widget.NewSeparator(), zones,
	)
	return card(container.NewBorder(container.NewVBox(heading("Iluminación", 18, foreground), widget.NewSeparator()), container.NewVBox(s.applyButton, stopEffect), nil, nil, container.NewVScroll(form)), 290)
}

func wrappedLabel(value string) *widget.Label {
	label := widget.NewLabel(value)
	label.Wrapping = fyne.TextWrapWord
	return label
}

func sliderRow(title string, initial uint8, changed func(uint8)) (*widget.Label, *fyne.Container, *widget.Slider) {
	value := widget.NewLabel(fmt.Sprint(initial))
	slider := widget.NewSlider(0, 5)
	slider.SetValue(float64(initial))
	slider.OnChanged = func(next float64) { changed(uint8(next)) }
	label := container.NewHBox(heading(title, 13, muted), layout.NewSpacer(), value)
	return value, container.NewVBox(label, slider), slider
}

func (s *lightingStudio) selectEditor(perKey bool) {
	s.perKey = perKey
	s.brightnessSlider.SetValue(float64(s.editorBrightness()))
	s.editPreview()
}

func (s *lightingStudio) editorBrightness() uint8 {
	if s.perKey {
		return s.draftBrightness
	}
	return s.config.Brightness
}

func (s *lightingStudio) editSnapshot() {
	if !s.snapshot {
		return
	}
	clear(s.draft)
	for _, key := range s.board.keys {
		s.draft[key.LightIndex] = s.board.colors[key.LightIndex]
	}
	s.draftBrightness = 5
	s.draftEdited, s.paintAll, s.selectedPaintKey = true, false, 0
	s.selectEditor(true)
}

func (s *lightingStudio) editPreview() {
	s.liveRGB = false
	s.snapshot = false
	s.updateRGBView()
	s.updateControls()
	s.drawPreview(time.Now())
}

func (s *lightingStudio) tapKey(key keylayout.Key) {
	if s.liveRGB {
		return
	}
	if s.perKey {
		s.paintAll, s.selectedPaintKey, s.draftEdited = false, key.LightIndex, true
		s.draft[key.LightIndex] = s.paint
	} else {
		s.tapped, s.tappedAt = key, time.Now()
	}
	s.editPreview()
}

func (s *lightingStudio) updateControls() {
	s.effectTab.Importance, s.perKeyTab.Importance = widget.HighImportance, widget.LowImportance
	if s.perKey {
		s.effectTab.Importance, s.perKeyTab.Importance = widget.LowImportance, widget.HighImportance
	}
	s.effectTab.Refresh()
	s.perKeyTab.Refresh()
	mode := s.config.Mode
	visible(s.modeRow, !s.perKey)

	visible(s.brightnessRow, s.perKey || mode != aula.ModeOff)
	visible(s.speedRow, !s.perKey && mode != aula.ModeOff && mode != aula.ModeStatic)
	directions := directionOptions(mode)
	visible(s.directionRow, !s.perKey && len(directions) > 0)
	if len(directions) > 0 && (len(s.direction.Options) == 0 || s.direction.Options[0] != directions[0]) {
		change := s.direction.OnChanged
		s.direction.OnChanged = nil
		s.direction.SetOptions(directions)
		s.direction.SetSelectedIndex(int(s.config.Direction))
		s.direction.OnChanged = change
	}
	visible(s.multicolor, !s.perKey && mode != aula.ModeOff && !rainbowOnly(mode))
	visible(s.colorRow, s.perKey || (mode != aula.ModeOff && !rainbowOnly(mode) && !s.config.Colorful))
	visible(s.draftRow, s.perKey)
	if s.perKey && !s.liveRGB {
		s.board.setSelection(s.selectedPaintKey, s.paintAll)
	} else {
		s.board.setSelection(0, false)
	}
	target := "Pincel · elige una tecla o pinta todo"
	if s.paintAll {
		target = "Todas las teclas seleccionadas"
	} else if s.selectedPaintKey != 0 {
		for _, key := range s.board.keys {
			if key.LightIndex == s.selectedPaintKey {
				target = "Tecla seleccionada · " + keyLegend(key)
				break
			}
		}
	}
	s.paintTarget.SetText(target)
	setActionEnabled(s.eraseButton, s.selectedPaintKey != 0 && !s.paintAll)
	s.chip.FillColor = s.paint
	s.chip.Refresh()
	s.colorButton.SetText(paintHex(s.paint))
	s.brightnessValue.SetText(fmt.Sprint(s.editorBrightness()))
	s.speedValue.SetText(fmt.Sprint(s.config.Speed))
	if s.liveRGB && s.snapshot {
		s.source.SetText("RGB del Aula en vivo · USB directo")
	} else if s.liveRGB {
		s.source.SetText("Conectando con el RGB del Aula…")
	} else if s.perKey {
		s.source.SetText(fmt.Sprintf("Vista previa · %d teclas pintadas", len(s.draft)))
	} else {
		label := "Simulación · " + effectNames[mode]
		if _, ok := capturedEffects[mode]; ok {
			label = "Vista estimada · " + effectNames[mode]
			cfg := s.effectConfig()
			if cfg.Colorful && cfg.Speed == 3 && cfg.Direction == 0 && cfg.Brightness == 5 {
				label = "Muestra del Aula · " + effectNames[mode]
			}
		}
		if mode == aula.ModeSingleOn || mode == aula.ModeSingleOff || mode == aula.ModeRipples || mode == aula.ModeExplode || mode == aula.ModeLaunch {
			label += " · Haz clic en una tecla del mapa"
		}
		s.source.SetText(label)
	}
	s.updateActions()
}

func visible(object fyne.CanvasObject, show bool) {
	if show {
		object.Show()
	} else {
		object.Hide()
	}
}

func (s *lightingStudio) drawPreview(now time.Time) {
	if s.liveRGB {
		return
	}
	if s.perKey {
		var frame keyColors
		for index, value := range s.draft {
			frame[index] = dim(value, float64(s.draftBrightness)/5)
		}
		s.board.setColors(frame)
		return
	}
	config := s.effectConfig()
	s.board.setColors(effectPreview(s.board.keys, config, now.Sub(s.started).Seconds(), s.tapped, now.Sub(s.tappedAt)))
}

func (s *lightingStudio) effectConfig() aula.LightingConfig {
	config := s.config
	config.R, config.G, config.B = s.paint.R, s.paint.G, s.paint.B
	config.Colorful = config.Colorful || rainbowOnly(config.Mode)
	if len(directionOptions(config.Mode)) == 0 {
		config.Direction = 0
	}
	return config
}

func (s *lightingStudio) updateLoop() {
	go watchApplications(s.ctx, func(snapshot applicationSnapshot) { s.onUI(func() { s.automatic.setSnapshot(snapshot) }) })
	connections := time.NewTicker(time.Second)
	preview := time.NewTicker(time.Second / 15)
	defer connections.Stop()
	defer preview.Stop()
	checkConnection := func() {
		present := s.device.connections()
		s.onUI(func() {
			if s.connected != present {
				s.connected = present
				s.updateConnection()
			}
			s.updateRGBView()
			if due := s.status.batteryRetryAt; !due.IsZero() && !time.Now().Before(due) {
				s.pollBattery(false)
			}
			s.refreshStatus(time.Now())
		})
	}
	checkConnection()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-connections.C:
			checkConnection()
		case now := <-preview.C:
			s.onUI(func() {
				s.pollMusic()
				s.pollCustom(now)
				s.pollAutomaticProfiles(now)
				if s.custom == nil && s.lightingTab && !s.perKey && !s.liveRGB {
					s.drawPreview(now)
				}
			})
		}
	}
}

func (s *lightingStudio) onUI(update func()) {
	if s.ctx.Err() != nil {
		return
	}
	post := s.postUI
	if post == nil {
		post = fyne.Do
	}
	post(func() {
		if s.ctx.Err() == nil {
			update()
		}
	})
}

func (s *lightingStudio) updateConnection() {
	active := ""
	switch {
	case s.connected.Wired:
		active = cable
	case s.connected.Bluetooth:
		active = bluetooth
	case s.connected.Wireless:
		active = receiver
	}
	if active != s.active {
		s.stopCustom()
		if s.cancelMusic != nil {
			s.cancelMusic()
		}
		s.active = active
		s.connectionVersion++
		s.snapshot = false
		s.liveRGB = active == cable
		s.refreshTransportTabs()
		s.updateEffectInput()
		s.updateRGBView()
		s.status.batteryRetryAt = time.Time{}
		if active != "" {
			s.status.batteryRetryAt = time.Now()
			if active == receiver || active == bluetooth {
				s.status.batteryRetries = 2
			} else {
				s.status.batteryRetries = 0
			}
		}
		s.notice.SetText("")
	}
	if s.connectionLight != nil {
		s.connectionLight.FillColor = muted
		if active != "" {
			s.connectionLight.FillColor = accent
		}
		s.connectionLight.Refresh()
	}
	switch active {
	case cable:
		s.connection.SetText("USB directo")
	case receiver:
		s.connection.SetText(receiver)
	case bluetooth:
		s.connection.SetText(bluetooth)
	default:
		s.connection.SetText("Sin conexión activa")
	}
	s.refreshStatus(time.Now())
	s.updateControls()
	s.drawPreview(time.Now())
}

func (s *lightingStudio) hasConfigTransport() bool { return s.active == cable || s.active == receiver }

func (s *lightingStudio) updateActions() {
	visible(s.readButton, s.active == cable)
	visible(s.useSample, s.liveRGB && s.snapshot)
	if s.liveRGB {
		s.readButton.SetText("Ver simulación")
	} else {
		s.readButton.SetText("RGB en vivo")
	}
	setActionEnabled(s.readButton, !s.busy && s.active == cable)
	setActionEnabled(s.applyButton, !s.busy && s.hasConfigTransport() && !s.liveRGB && (!s.perKey || len(s.draft) > 0 || s.draftEdited))
	for _, update := range s.availability {
		update()
	}
}

func setActionEnabled(button *widget.Button, enabled bool) {
	if enabled && button.Disabled() {
		button.Enable()
	} else if !enabled && !button.Disabled() {
		button.Disable()
	}
}

func (s *lightingStudio) apply() {
	if s.busy || !s.hasConfigTransport() || s.liveRGB || (s.perKey && len(s.draft) == 0 && !s.draftEdited) {
		return
	}
	s.overrideAutoProfile()
	perKey := s.perKey
	config := s.effectConfig()
	saved := savedPerKey{Brightness: s.draftBrightness, Keys: make(map[string]string)}
	var colors []aula.KeyColor
	if perKey {
		for _, key := range s.board.keys {
			if value, ok := s.draft[key.LightIndex]; ok {
				colors = append(colors, aula.KeyColor{LightIndex: key.LightIndex, R: value.R, G: value.G, B: value.B})
				saved.Keys[strconv.Itoa(int(key.LightIndex))] = fmt.Sprintf("#%02x%02x%02x", value.R, value.G, value.B)
			}
		}
	}
	s.runOperation("Enviando la iluminación…", func(connection string) (string, error) {
		if perKey {
			if err := s.device.applyPerKey(connection, colors, saved.Brightness); err != nil {
				return "", err
			}
			if err := errors.Join(saveLocal(lightingFile, savedLighting{PerKey: &saved}), saveLocal(perKeyFile, saved)); err != nil {
				return "", fmt.Errorf("RGB aplicado. Error al guardar el estado local: %w", err)
			}
			return "Iluminación aplicada.", nil
		}
		if err := s.device.applyEffect(connection, config); err != nil {
			return "", err
		}
		if err := saveLocal(lightingFile, savedLighting{Effect: &config}); err != nil {
			return "", fmt.Errorf("iluminación aplicada. Error al guardar el estado local: %w", err)
		}
		s.showAppliedRGB(connection)
		return "Efecto guardado en el Aula · puedes cerrar Studio.", nil
	})
}

func (s *lightingStudio) runOperation(progress string, action func(string) (string, error)) {
	if s.busy || !s.hasConfigTransport() {
		return
	}
	connection := s.active
	connectionVersion := s.connectionVersion
	s.busy = true
	s.updateRGBView()
	rgbDone := s.rgbDone
	s.notice.SetText(progress)
	s.updateActions()
	go func() {
		if rgbDone != nil {
			<-rgbDone
		}
		message, err := action(connection)
		s.onUI(func() {
			s.busy = false
			if s.connectionVersion == connectionVersion {
				switch {
				case errors.Is(err, aula.ErrNoACK):
					s.notice.SetText(err.Error() + ". Pulsa una tecla y reintenta.")
				case err != nil:
					s.notice.SetText(err.Error())
				default:
					s.notice.SetText(message)
				}
			}
			s.updateActions()
		})
	}()
}
