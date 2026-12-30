package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

var remapMedia = []keyAction{
	{"Reproducir o pausar", "play"}, {"Detener", "stop"}, {"Pista anterior", "prev"},
	{"Pista siguiente", "next"}, {"Subir volumen", "volup"}, {"Bajar volumen", "voldown"}, {"Silenciar", "mute"},
}

var remapMouse = []keyAction{
	{"Clic izquierdo", "lclick"}, {"Clic derecho", "rclick"}, {"Clic central", "mclick"},
	{"Desplazar arriba", "scrollup"}, {"Desplazar abajo", "scrolldn"},
}

type keyAction struct{ label, code string }

func keyActionSelect(actions []keyAction) *widget.Select {
	labels := make([]string, len(actions))
	for i, action := range actions {
		labels[i] = action.label
	}
	return widget.NewSelect(labels, nil)
}

func (s *lightingStudio) keysPanel() fyne.CanvasObject {
	names := s.remappableKeys()
	byIndex := make(map[uint8]string, len(names))
	labels := make(map[uint8]string, len(names))
	for _, name := range names {
		byIndex[aula.KeyNameToIndex[name]] = name
	}
	for _, key := range s.board.keys {
		labels[key.LightIndex] = keyLegend(key)
	}

	physical := newKeyEntry(names, "Escribe el nombre de una tecla")
	board := newKeyboardPreview(s.board.keys, func(key keylayout.Key) {
		if name := byIndex[key.LightIndex]; name != "" {
			physical.SetText(name)
		}
	})
	layer := widget.NewRadioGroup([]string{"Normal", "Con Fn"}, nil)
	layer.Horizontal, layer.Required = true, true
	layer.SetSelected("Normal")

	var destinations []string
	for name := range aula.KeyNameToHID {
		destinations = append(destinations, name)
	}
	slices.Sort(destinations)
	category := widget.NewSelect([]string{"Otra tecla", "Atajo", "Multimedia", "Ratón", "Macro", "Avanzada"}, nil)
	category.SetSelectedIndex(0)
	destination := newKeyEntry(destinations, "Tecla de destino")
	modifiers := widget.NewCheckGroup([]string{"Ctrl", "Mayús", "Alt", "Super"}, nil)
	modifiers.Horizontal = true
	media := keyActionSelect(remapMedia)
	mouse := keyActionSelect(remapMouse)
	macros := widget.NewSelect(nil, nil)
	macros.PlaceHolder = "Selecciona una macro"
	playback := widget.NewSelect([]string{"Una vez", "Repetir varias veces", "Alternar inicio y fin", "Mientras se mantiene pulsada"}, nil)
	playback.SetSelectedIndex(0)
	repetitions := widget.NewEntry()
	repetitions.SetText("2")
	repeatField := widget.NewForm(widget.NewFormItem("Repeticiones (1–255)", repetitions))
	macroControls := container.NewVBox(macros, heading("Reproducción", 13, muted), playback, repeatField)
	advanced := widget.NewEntry()
	advanced.SetPlaceHolder("p. ej. macro:0:hold")
	editors := []fyne.CanvasObject{destination, modifiers, media, mouse, macroControls, advanced}

	var saved savedRemaps
	var loadErr, macroErr error
	var hasSaved, wasBusy bool
	var actual [2]map[uint8]aula.KeyRemap
	var actualVersion uint64
	assignmentTitle := heading("Último envío registrado", 13, muted)
	title := heading("Ninguna tecla", 20, foreground)
	last := wrappedLabel("")
	count := widget.NewLabel("")
	availability := wrappedLabel("")
	macroInfo := wrappedLabel("")

	targetFor := func() string {
		key := strings.ToLower(strings.TrimSpace(destination.Text))
		switch category.Selected {
		case "Otra tecla":
			return key
		case "Atajo":
			var parts []string
			for _, modifier := range modifiers.Selected {
				switch modifier {
				case "Ctrl":
					parts = append(parts, "ctrl")
				case "Mayús":
					parts = append(parts, "shift")
				case "Alt":
					parts = append(parts, "alt")
				case "Super":
					parts = append(parts, "win")
				}
			}
			if len(parts) > 0 && key != "" {
				return "combo:" + strings.Join(append(parts, key), "+")
			}
		case "Multimedia":
			if index := media.SelectedIndex(); index >= 0 {
				return "media:" + remapMedia[index].code
			}
		case "Ratón":
			if index := mouse.SelectedIndex(); index >= 0 {
				return "mouse:" + remapMouse[index].code
			}
		case "Macro":
			if index := macros.SelectedIndex(); index >= 0 {
				spec := fmt.Sprintf("macro:%d", index)
				switch playback.SelectedIndex() {
				case 1:
					return spec + ":times:" + strings.TrimSpace(repetitions.Text)
				case 2:
					return spec + ":toggle"
				case 3:
					return spec + ":hold"
				}
				return spec
			}
		case "Avanzada":
			return strings.ToLower(strings.TrimSpace(advanced.Text))
		}
		return ""
	}
	sourceFor := func() (uint8, bool) {
		name := strings.ToLower(strings.TrimSpace(physical.Text))
		index := aula.KeyNameToIndex[name]
		return index, byIndex[index] == name && name != ""
	}
	send := func(reset bool) {
		index, valid := sourceFor()
		if !s.hasConfigTransport() || s.busy || !valid || loadErr != nil {
			return
		}
		fn := layer.Selected == "Con Fn"
		spec := targetFor()
		var assignment aula.KeyRemap
		if !reset {
			var err error
			assignment, err = aula.ParseRemapTarget(index, spec)
			if err != nil {
				s.notice.SetText(err.Error())
				return
			}
		}
		actual = [2]map[uint8]aula.KeyRemap{}
		s.runOperation("Actualizando tecla…", func(connection string) (string, error) {
			var known savedRemaps
			if err := loadLocal(remapFile, &known); err != nil {
				return "", err
			}
			mapping := known.layer(fn)
			slot := strconv.Itoa(int(index))
			if connection == cable {
				if reset {
					assignment = aula.KeyRemap{SourceIndex: index}
				}
				if err := s.device.patchWiredRemaps([]aula.KeyRemap{assignment}, fn); err != nil {
					return "", err
				}
			} else if reset {
				if err := s.device.resetKey(index, fn); err != nil {
					return "", err
				}
			} else if err := s.device.remap(assignment, fn); err != nil {
				return "", err
			}
			if reset {
				delete(mapping, slot)
			} else {
				mapping[slot] = spec
			}
			if err := saveLocal(remapFile, known); err != nil {
				return "", fmt.Errorf("tecla actualizada. Error al guardar el estado local: %w", err)
			}
			if reset {
				return "Asignación borrada. La tecla recuperó su acción original.", nil
			}
			return "Tecla actualizada.", nil
		})
	}
	apply := widget.NewButton("Aplicar asignación", func() { send(false) })
	apply.Importance = widget.HighImportance
	restore := widget.NewButtonWithIcon("Borrar asignación", theme.DeleteIcon(), func() { send(true) })
	restoreAll := widget.NewButtonWithIcon("Restaurar cambios…", theme.ViewRefreshIcon(), func() {
		dialog.ShowConfirm("Restaurar asignaciones", "Se devolverán a su acción original las teclas registradas por la app en ambas capas.", func(confirmed bool) {
			if confirmed && s.hasConfigTransport() {
				actual = [2]map[uint8]aula.KeyRemap{}
				s.runOperation("Restaurando asignaciones…", s.restoreSavedKeys)
			}
		}, s.window)
	})
	restoreAll.Importance = widget.LowImportance

	readLayer := widget.NewButtonWithIcon("Leer capa USB", theme.ViewRefreshIcon(), func() {
		if s.active != cable || s.busy {
			return
		}
		fn := layer.Selected == "Con Fn"
		version := s.connectionVersion
		layerIndex := 0
		if fn {
			layerIndex = 1
		}
		s.runOperation("Leyendo asignaciones del Aula…", func(string) (string, error) {
			keys, err := s.device.readWiredRemaps(fn)
			if err != nil {
				return "", err
			}
			mapping := make(map[uint8]aula.KeyRemap)
			for _, key := range keys {
				// The normal table may include an explicit identity assignment.
				if !fn && key == aula.NewKeySwap(key.SourceIndex, aula.KeyNameToHID[byIndex[key.SourceIndex]]) {
					continue
				}
				mapping[key.SourceIndex] = key
			}
			s.onUI(func() {
				if s.connectionVersion == version {
					actual[layerIndex] = mapping
					actualVersion = version
				}
			})
			return "Capa de teclas leída y verificada.", nil
		})
	})
	refresh := func() {
		visible(repeatField, playback.SelectedIndex() == 1)
		index, valid := sourceFor()
		fn := layer.Selected == "Con Fn"
		mapping := saved.layer(fn)
		layerIndex := 0
		if fn {
			layerIndex = 1
		}
		hardware := actual[layerIndex]
		usingHardware := s.active == cable && actualVersion == s.connectionVersion && hardware != nil
		assignmentTitle.Text = "Último envío registrado"
		if usingHardware {
			assignmentTitle.Text = "Asignación actual del Aula"
		}
		assignmentTitle.Refresh()
		var colors keyColors
		for index := range byIndex {
			if (usingHardware && hardware[index].Action != aula.RemapNone) || (!usingHardware && mapping[strconv.Itoa(int(index))] != "") {
				colors[index] = rgb(0x68cbba)
			}
		}
		if valid {
			colors[index] = accent
			title.Text = labels[index]
			last.SetText("Sin cambios registrados")
			if usingHardware {
				last.SetText(describeWiredRemap(hardware[index]))
			} else if current := mapping[strconv.Itoa(int(index))]; current != "" {
				last.SetText(describeBinding(current))
			}
		} else {
			title.Text = "Ninguna tecla"
			last.SetText("Elige una tecla del mapa.")
		}
		title.Refresh()
		board.setColors(colors)
		count.SetText(fmt.Sprintf("%d cambios guardados en esta capa", len(mapping)))
		if usingHardware {
			count.SetText(fmt.Sprintf("%d asignaciones leídas de esta capa", len(hardware)))
		}
		editable := s.hasConfigTransport() && !s.busy && loadErr == nil
		setActionEnabled(readLayer, s.active == cable && !s.busy)
		visible(readLayer, s.active == cable)
		spec := targetFor()
		var targetValid bool
		if spec != "" {
			_, err := aula.ParseRemapTarget(index, spec)
			targetValid = err == nil
		}
		setActionEnabled(apply, editable && valid && targetValid)
		setActionEnabled(restore, editable && valid)
		setActionEnabled(restoreAll, editable && hasSaved)
		switch {
		case loadErr != nil:
			availability.SetText(loadErr.Error())
		case s.active == cable:
			availability.SetText("Cada cambio USB conserva y verifica las demás asignaciones de la capa.")
		case !s.hasConfigTransport():
			availability.SetText("Conecta el Aula por cable o 2.4 GHz para aplicar asignaciones.")
		default:
			availability.SetText("")
		}
		visible(availability, availability.Text != "")
		macroInfo.SetText("")
		if category.Selected == "Macro" {
			if macroErr != nil {
				macroInfo.SetText(macroErr.Error())
			} else if len(macros.Options) == 0 {
				macroInfo.SetText("Envía una macro desde la pestaña Macros.")
			}
		}
		visible(macroInfo, macroInfo.Text != "")
	}
	reload := func() {
		saved = savedRemaps{}
		loadErr = loadLocal(remapFile, &saved)
		hasSaved = len(saved.Normal)+len(saved.FN) != 0
		var state savedMacros
		macroErr = loadLocal(macroFile, &state)
		options := make([]string, len(state.Macros))
		for i, macro := range state.Macros {
			name := []rune(macro.Name)
			if len(name) > 24 {
				name = append(name[:23], '…')
			}
			options[i] = fmt.Sprintf("%02d · %s", i+1, string(name))
		}
		selected := macros.Selected
		macros.SetOptions(options)
		if !slices.Contains(options, selected) {
			macros.ClearSelected()
		}
		refresh()
	}
	s.refreshKeyEditor = reload
	s.availability = append(s.availability, func() {
		if wasBusy && !s.busy {
			reload()
		} else {
			refresh()
		}
		wasBusy = s.busy
	})

	physical.OnChanged = filterKeyEntry(physical, names, refresh)
	destination.OnChanged = filterKeyEntry(destination, destinations, refresh)
	layer.OnChanged = func(string) { refresh() }
	media.OnChanged, mouse.OnChanged, macros.OnChanged = layer.OnChanged, layer.OnChanged, layer.OnChanged
	advanced.OnChanged = layer.OnChanged
	playback.OnChanged, repetitions.OnChanged = layer.OnChanged, layer.OnChanged
	modifiers.OnChanged = func([]string) { refresh() }
	target := container.NewVBox(editors...)
	category.OnChanged = func(value string) {
		visible(destination, value == "Otra tecla" || value == "Atajo")
		visible(modifiers, value == "Atajo")
		visible(media, value == "Multimedia")
		visible(mouse, value == "Ratón")
		visible(macroControls, value == "Macro")
		visible(advanced, value == "Avanzada")
		refresh()
		target.Refresh()
	}
	category.OnChanged(category.Selected)
	reload()

	mapHeader := container.NewBorder(nil, nil,
		container.NewVBox(heading("Mapa de teclas", 18, foreground), widget.NewLabel("Selecciona una tecla en el mapa para editarla.")),
		container.NewVBox(layer, count))
	mapCard := card(container.NewBorder(mapHeader, nil, nil, nil, board), 0)
	selection := card(container.NewVBox(heading("Tecla seleccionada", 14, muted), title, physical,
		assignmentTitle, last), 0)
	destinationCard := card(container.NewVBox(heading("Nueva acción", 14, muted), category, target, macroInfo), 0)
	actions := card(container.NewVBox(heading("Cambios", 14, muted), readLayer, apply, restore, restoreAll), 0)
	inspector := container.NewVBox(availability, container.NewGridWithColumns(3, selection, destinationCard, actions))
	return container.NewBorder(nil, inspector, nil, nil, mapCard)
}

func newKeyEntry(names []string, placeholder string) *widget.SelectEntry {
	entry := widget.NewSelectEntry(names[:min(len(names), 10)])
	entry.SetPlaceHolder(placeholder)
	return entry
}

func filterKeyEntry(entry *widget.SelectEntry, names []string, refresh func()) func(string) {
	return func(text string) {
		prefix := strings.ToLower(strings.TrimSpace(text))
		options := make([]string, 0, 10)
		for _, name := range names {
			if strings.HasPrefix(name, prefix) {
				options = append(options, name)
				if len(options) == cap(options) {
					break
				}
			}
		}
		entry.SetOptions(options)
		refresh()
	}
}

func describeBinding(spec string) string {
	prefix, value, found := strings.Cut(spec, ":")
	if !found {
		return "Tecla " + strings.ToUpper(spec)
	}
	switch prefix {
	case "media", "mouse":
		options := remapMedia
		if prefix == "mouse" {
			options = remapMouse
		}
		for _, action := range options {
			if action.code == value {
				return action.label
			}
		}
	case "combo":
		return strings.ToUpper(strings.ReplaceAll(value, "+", " + "))
	case "macro":
		slot, mode, _ := strings.Cut(value, ":")
		if index, err := strconv.Atoi(slot); err == nil {
			label := fmt.Sprintf("Macro %02d", index+1)
			switch {
			case mode == "hold":
				return label + " · mantener"
			case mode == "toggle":
				return label + " · alternar"
			case strings.HasPrefix(mode, "times:"):
				return label + " · " + strings.TrimPrefix(mode, "times:") + " repeticiones"
			}
			return label
		}
	}
	return spec
}

func describeWiredRemap(key aula.KeyRemap) string {
	if key.Action == aula.RemapNone {
		return "Acción original"
	}
	if key.Action == aula.RemapMacro {
		spec := fmt.Sprintf("macro:%d", key.Param1)
		switch key.Param2 {
		case 1:
			spec += fmt.Sprintf(":times:%d", key.Param3)
		case 2:
			spec += ":toggle"
		case 3:
			spec += ":hold"
		}
		return describeBinding(spec)
	}
	if key.Action == aula.RemapKey {
		for name, hid := range aula.KeyNameToHID {
			if key == aula.NewKeySwap(key.SourceIndex, hid) {
				return describeBinding(name)
			}
		}
	}
	if key.Action == aula.RemapConsumer {
		for name, code := range aula.ConsumerNameToCode {
			if key == aula.NewConsumerRemap(key.SourceIndex, code) {
				return describeBinding("media:" + name)
			}
		}
	}
	if key.Action == aula.RemapMouse {
		for name, params := range aula.MouseNameToParams {
			if key == aula.NewMouseRemap(key.SourceIndex, params[0], params[1], params[2]) {
				return describeBinding("mouse:" + name)
			}
		}
	}
	return fmt.Sprintf("Acción %02X · %02X %02X %02X", byte(key.Action), key.Param1, key.Param2, key.Param3)
}
