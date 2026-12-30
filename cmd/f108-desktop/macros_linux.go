package main

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

func (s *lightingStudio) macrosPanel() fyne.CanvasObject {
	var state savedMacros
	loadErr := loadLocal(macroFile, &state)
	// The hardware library is authoritative after a USB read. The local file
	// retains friendly names and the last confirmed snapshot for Profiles.
	var previous [][]aula.MacroEvent
	var loaded bool
	var actualBindings []macroBinding
	var version uint64
	lastConnection := ""
	baseline := savedMacros{Macros: append([]savedMacro(nil), state.Macros...)}
	selected := -1
	var macroList *widget.List
	count := widget.NewLabel("")
	assignment := wrappedLabel("")
	bindings := widget.NewSelect(nil, nil)
	bindings.PlaceHolder = "Tecla asignada"
	var selectedBindings []macroBinding
	var unassign *widget.Button
	name := widget.NewEntry()
	name.SetPlaceHolder("Nombre")
	events := &macroRecorder{Entry: widget.Entry{MultiLine: true}}
	events.ExtendBaseWidget(events)
	events.SetMinRowsVisible(4)
	events.SetPlaceHolder("Los pasos grabados aparecerán aquí")
	record := widget.NewButtonWithIcon("Grabar pulsaciones", theme.MediaPlayIcon(), nil)
	record.Importance = widget.HighImportance
	recordTiming := widget.NewSelect([]string{"Pausas reales", "Pausa fija de 50 ms", "Sin pausas"}, nil)
	recordTiming.SetSelectedIndex(0)
	advanced := widget.NewCheck("Editar comandos", nil)
	summary := widget.NewLabel("")
	capture := wrappedLabel("")
	steps := widget.NewList(nil, nil, nil)
	stepIndex := -1
	var lines []string
	steps.Length = func() int { return len(lines) }
	steps.CreateItem = func() fyne.CanvasObject { return widget.NewLabel("") }
	steps.UpdateItem = func(i widget.ListItemID, row fyne.CanvasObject) {
		row.(*widget.Label).SetText(fmt.Sprintf("%02d   %s", i+1, macroSummary(lines[i])))
	}
	stepType := widget.NewSelect([]string{"Pulsar y soltar", "Pulsar", "Soltar", "Esperar (ms)", "Escribir texto"}, nil)
	stepType.SetSelectedIndex(0)
	stepValue := widget.NewEntry()
	stepValue.SetPlaceHolder("Tecla (w, enter, f1…)")
	chooseKey := widget.NewButton("Elegir tecla…", func() {
		if selected < 0 || s.busy || events.held != nil {
			return
		}
		names := make(map[uint8]string)
		for _, name := range s.remappableKeys() {
			if _, ok := aula.KeyNameToHID[name]; ok {
				names[aula.KeyNameToIndex[name]] = name
			}
		}
		var picker dialog.Dialog
		board := newKeyboardPreview(s.board.keys, func(key keylayout.Key) {
			if name := names[key.LightIndex]; name != "" {
				stepValue.SetText(name)
				picker.Hide()
			}
		})
		picker = dialog.NewCustom("Elegir tecla para la macro", "Cancelar", board, s.window)
		picker.Resize(fyne.NewSize(850, 330))
		picker.Show()
	})
	stepType.OnChanged = func(value string) {
		visible(chooseKey, stepType.SelectedIndex() < 3)
		switch value {
		case "Esperar (ms)":
			stepValue.SetPlaceHolder("100")
		case "Escribir texto":
			stepValue.SetPlaceHolder("Texto")
		default:
			stepValue.SetPlaceHolder("Tecla (w, enter, f1…)")
		}
	}
	stepKinds := []string{"tap", "down", "up", "delay", "text"}
	steps.OnSelected = func(i widget.ListItemID) {
		stepIndex = i
		if i >= 0 && i < len(lines) {
			kind, value, ok := strings.Cut(lines[i], ":")
			if index := slices.Index(stepKinds, kind); ok && index >= 0 {
				stepType.SetSelectedIndex(index)
				stepValue.SetText(value)
			}
		}
	}
	setLines := func(next []string, index int) {
		events.SetText(strings.Join(next, "\n"))
		steps.UnselectAll()
		stepIndex = -1
		if index >= 0 && index < len(lines) {
			steps.Select(index)
		}
	}
	editStep := func(replace bool) {
		if selected < 0 || s.busy || events.held != nil {
			return
		}
		if replace && (stepIndex < 0 || stepIndex >= len(lines)) {
			s.notice.SetText("Selecciona un paso para editarlo.")
			return
		}
		kind := stepKinds[stepType.SelectedIndex()]
		command := kind + ":" + strings.TrimSpace(stepValue.Text)
		if _, err := aula.ParseMacroEvents([]string{command}); err != nil {
			s.notice.SetText(err.Error())
			return
		}
		if replace {
			next := slices.Clone(lines)
			next[stepIndex] = command
			setLines(next, stepIndex)
			return
		}
		index := len(lines)
		if stepIndex >= 0 {
			index = stepIndex + 1
		}
		setLines(slices.Insert(slices.Clone(lines), index, command), index)
		stepValue.SetText("")
	}
	addStep := widget.NewButtonWithIcon("Añadir paso", theme.ContentAddIcon(), func() { editStep(false) })
	changeStep := widget.NewButton("Actualizar paso", func() { editStep(true) })
	moveStep := func(delta int) {
		if s.busy || events.held != nil || stepIndex < 0 || stepIndex+delta < 0 || stepIndex+delta >= len(lines) {
			return
		}
		next := slices.Clone(lines)
		next[stepIndex], next[stepIndex+delta] = next[stepIndex+delta], next[stepIndex]
		setLines(next, stepIndex+delta)
	}
	deleteStep := widget.NewButtonWithIcon("Quitar paso", theme.DeleteIcon(), func() {
		if s.busy || events.held != nil || stepIndex < 0 || stepIndex >= len(lines) {
			return
		}
		setLines(slices.Delete(slices.Clone(lines), stepIndex, stepIndex+1), stepIndex-1)
	})
	updateSteps := func() {
		lines = nil
		for _, line := range strings.Split(events.Text, "\n") {
			if trimmed := strings.TrimSpace(line); trimmed != "" {
				lines = append(lines, trimmed)
			}
		}
		if stepIndex >= len(lines) {
			stepIndex = -1
			steps.UnselectAll()
		}
		steps.Refresh()
		visible(events, events.held != nil || advanced.Checked)
		visible(capture, events.held != nil)
		if len(lines) == 0 {
			summary.SetText("Graba pulsaciones o añade un paso para comenzar.")
		} else if parsed, err := aula.ParseMacroEvents(lines); err != nil {
			summary.SetText(err.Error())
		} else {
			wait := 0
			for _, event := range parsed {
				if event[3] == 0x50 {
					wait += int(binary.LittleEndian.Uint16(event[:2]))
				}
			}
			summary.SetText(fmt.Sprintf("%d pasos · %d eventos HID · %d ms de pausa", len(lines), len(parsed), wait))
		}
	}
	events.OnChanged = func(string) { updateSteps() }
	advanced.OnChanged = func(bool) { updateSteps() }
	capture.SetText("Grabando. Pulsa las teclas en orden y termina con el botón Detener.")
	stopRecording := func() {
		events.stop()
		recordTiming.Enable()
		record.SetText("Grabar pulsaciones")
		record.SetIcon(theme.MediaPlayIcon())
		updateSteps()
	}
	record.OnTapped = func() {
		if events.held != nil {
			stopRecording()
			return
		}
		events.held = make(map[string]bool)
		events.last = time.Time{}
		events.timing = recordTiming.SelectedIndex()
		recordTiming.Disable()
		record.SetText("Detener grabación")
		record.SetIcon(theme.MediaStopIcon())
		updateSteps()
		s.window.Canvas().Focus(events)
	}
	commitDraft := func() {
		if selected < 0 {
			return
		}
		stopRecording()
		var lines []string
		for _, line := range strings.Split(events.Text, "\n") {
			if line = strings.TrimSpace(line); line != "" {
				lines = append(lines, line)
			}
		}
		state.Macros[selected] = savedMacro{Name: strings.TrimSpace(name.Text), Events: lines}
	}
	var render func()
	choose := func(index widget.ListItemID) {
		if s.busy || index < 0 || index >= len(state.Macros) || index == selected {
			return
		}
		commitDraft()
		selected = index
		render()
	}
	macroList = widget.NewList(func() int { return len(state.Macros) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(index widget.ListItemID, row fyne.CanvasObject) {
			macro := state.Macros[index]
			row.(*widget.Label).SetText(fmt.Sprintf("%02d  %s  ·  %d pasos", index+1, macro.Name, len(macro.Events)))
		})
	macroList.OnSelected = choose
	add := widget.NewButtonWithIcon("Nueva macro", theme.ContentAddIcon(), func() {
		if s.busy {
			return
		}
		commitDraft()
		if len(state.Macros) >= 100 {
			s.notice.SetText("Máximo 100 macros.")
			return
		}
		selected = len(state.Macros)
		state.Macros = append(state.Macros, savedMacro{Name: fmt.Sprintf("Macro %02d", selected+1)})
		render()
	})
	remove := widget.NewButton("Eliminar macro del borrador", func() {
		if selected < 0 {
			return
		}
		var remaps savedRemaps
		if err := loadLocal(remapFile, &remaps); err != nil {
			s.notice.SetText(err.Error())
			return
		}
		referenced := remaps.usesMacroFrom(selected)
		if s.active == cable && loaded && version == s.connectionVersion {
			referenced = false
			for _, binding := range actualBindings {
				if binding.slot >= selected {
					referenced = true
					break
				}
			}
		}
		if referenced {
			s.notice.SetText("Desvincula primero las teclas de esta macro y de las ranuras posteriores que se desplazarían.")
			return
		}
		commitDraft()
		state.Macros = append(state.Macros[:selected], state.Macros[selected+1:]...)
		selected = min(selected, len(state.Macros)-1)
		render()
	})
	unassign = widget.NewButtonWithIcon("Desvincular tecla", theme.DeleteIcon(), func() {
		index := bindings.SelectedIndex()
		if index < 0 || index >= len(selectedBindings) || s.busy || !s.hasConfigTransport() {
			return
		}
		binding := selectedBindings[index]
		currentVersion := s.connectionVersion
		s.runOperation("Desvinculando "+binding.label+"…", func(connection string) (string, error) {
			if err := unlinkMacroBinding(s.device, connection, binding); err != nil {
				return "", err
			}
			s.onUI(func() {
				if s.connectionVersion == currentVersion {
					actualBindings = slices.DeleteFunc(actualBindings, func(b macroBinding) bool { return b.index == binding.index && b.fn == binding.fn })
					bindings.ClearSelected()
				}
			})
			return binding.label + " recuperó su acción original. Puedes eliminar la macro del borrador y guardar.", nil
		})
	})
	bindings.OnChanged = func(string) {
		setActionEnabled(unassign, bindings.SelectedIndex() >= 0 && !s.busy && s.hasConfigTransport())
	}
	read := widget.NewButtonWithIcon("Leer biblioteca USB", theme.ViewRefreshIcon(), func() {
		if s.active != cable || s.busy {
			return
		}
		commitDraft()
		begin := func() {
			if s.active != cable || s.busy {
				return
			}
			currentVersion := s.connectionVersion
			local := baseline
			s.runOperation("Leyendo biblioteca del Aula…", func(string) (string, error) {
				stored, err := s.device.readWiredMacros()
				if err != nil {
					return "", err
				}
				var readBindings []macroBinding
				for _, fn := range []bool{false, true} {
					keys, err := s.device.readWiredRemaps(fn)
					if err != nil {
						return "", err
					}
					for _, k := range keys {
						if k.Action == aula.RemapMacro {
							readBindings = append(readBindings, s.makeMacroBinding(k.SourceIndex, fn, int(k.Param1)))
						}
					}
				}
				imported, err := importWiredMacros(stored, local)
				if err != nil {
					return "", err
				}
				if err := saveLocal(macroFile, imported); err != nil {
					return "", err
				}
				s.onUI(func() {
					if s.connectionVersion == currentVersion {
						previous, loaded, version = stored, true, currentVersion
						actualBindings = readBindings
						state = imported
						baseline = savedMacros{Macros: append([]savedMacro(nil), imported.Macros...)}
						loadErr = nil
						selected = -1
						if len(state.Macros) > 0 {
							selected = 0
						}
						render()
					}
				})
				return fmt.Sprintf("%d macros leídas y verificadas por USB.", len(stored)), nil
			})
		}
		if !reflect.DeepEqual(state, baseline) {
			dialog.ShowConfirm("Leer biblioteca USB", "Se abrirá la biblioteca guardada en el Aula y se sustituirá el borrador actual.", func(ok bool) {
				if ok {
					begin()
				}
			}, s.window)
		} else {
			begin()
		}
	})
	send := widget.NewButton("Guardar biblioteca en el Aula", func() {
		if !s.hasConfigTransport() || s.busy || loadErr != nil || (s.active == cable && (!loaded || version != s.connectionVersion)) || (s.active == receiver && len(state.Macros) == 0) {
			return
		}
		commitDraft()
		render()
		snapshot := savedMacros{Macros: append([]savedMacro(nil), state.Macros...)}
		parsed, err := parseMacros(snapshot)
		if err != nil {
			s.notice.SetText(err.Error())
			return
		}
		old, currentVersion := previous, version
		s.runOperation("Enviando macros…", func(connection string) (string, error) {
			var err error
			if connection == cable {
				err = s.device.applyWiredMacros(old, parsed)
			} else {
				err = s.device.macros(parsed)
			}
			if err != nil {
				if connection == cable {
					s.onUI(func() {
						if s.connectionVersion == currentVersion {
							loaded = false
						}
					})
				}
				return "", err
			}
			if err := saveLocal(macroFile, snapshot); err != nil {
				return "", fmt.Errorf("macros enviadas. Error al guardar el estado local: %w", err)
			}
			s.onUI(func() {
				baseline = savedMacros{Macros: append([]savedMacro(nil), snapshot.Macros...)}
				if connection == cable && s.connectionVersion == currentVersion {
					previous = parsed
				}
			})
			return "Tabla de macros enviada. Puedes asignarlas en Teclas.", nil
		})
	})
	availability := wrappedLabel("")
	update := func() {
		if s.active != lastConnection {
			lastConnection = s.active
			loaded = false
		}
		wired := s.active == cable
		setActionEnabled(read, wired && !s.busy && events.held == nil)
		visible(read, wired)
		setActionEnabled(send, !s.busy && loadErr == nil && events.held == nil && ((wired && loaded && version == s.connectionVersion) || (s.active == receiver && len(state.Macros) != 0)))
		setActionEnabled(add, !s.busy)
		setActionEnabled(remove, selected >= 0 && !s.busy)
		if selected >= 0 && !s.busy {
			name.Enable()
			events.Enable()
		} else {
			name.Disable()
			events.Disable()
		}
		setActionEnabled(record, selected >= 0 && !s.busy)
		if selected >= 0 && !s.busy && events.held == nil {
			recordTiming.Enable()
		} else {
			recordTiming.Disable()
		}
		setActionEnabled(chooseKey, selected >= 0 && !s.busy && events.held == nil)
		selectedBindings = nil
		if selected >= 0 {
			if wired && loaded && version == s.connectionVersion {
				for _, binding := range actualBindings {
					if binding.slot == selected {
						selectedBindings = append(selectedBindings, binding)
					}
				}
				if len(selectedBindings) == 0 {
					assignment.SetText("Sin asignaciones USB")
				} else {
					assignment.SetText("Asignaciones USB verificadas")
				}
			} else {
				selectedBindings = s.localMacroBindings(selected)
				assignment.SetText(s.macroAssignments(selected))
			}
		} else {
			assignment.SetText("")
		}
		labels := make([]string, 0, len(selectedBindings))
		for _, binding := range selectedBindings {
			labels = append(labels, binding.label)
		}
		oldBinding := bindings.Selected
		bindings.SetOptions(labels)
		if slices.Contains(labels, oldBinding) {
			bindings.SetSelected(oldBinding)
		} else if len(labels) == 1 {
			bindings.SetSelectedIndex(0)
		} else {
			bindings.ClearSelected()
		}
		visible(bindings, len(labels) > 0)
		visible(unassign, len(labels) > 0)
		setActionEnabled(unassign, len(labels) > 0 && bindings.SelectedIndex() >= 0 && s.hasConfigTransport() && !s.busy && (!wired || loaded))
		setActionEnabled(addStep, selected >= 0 && !s.busy && events.held == nil)
		setActionEnabled(deleteStep, selected >= 0 && !s.busy && events.held == nil)
		setActionEnabled(changeStep, selected >= 0 && !s.busy && events.held == nil)
		if loadErr != nil {
			availability.SetText(loadErr.Error())
		} else if s.active == cable {
			if loaded {
				availability.SetText("Biblioteca USB leída. El envío comprueba las referencias y cada macro almacenada.")
			} else {
				availability.SetText("Lee la biblioteca del Aula antes de editarla por cable.")
			}
		} else if s.active == receiver && len(state.Macros) == 0 {
			availability.SetText("Puedes desvincular teclas por 2.4 GHz. Para vaciar la biblioteca física, utiliza USB.")
		} else {
			availability.SetText("")
		}
	}
	render = func() {
		macroList.OnSelected = nil
		macroList.UnselectAll()
		macroList.Refresh()
		steps.UnselectAll()
		stepIndex = -1
		stepValue.SetText("")
		count.SetText(fmt.Sprintf("%d macros", len(state.Macros)))
		if len(state.Macros) == 1 {
			count.SetText("1 macro")
		}
		if selected >= 0 {
			macroList.Select(selected)
			name.Enable()
			events.Enable()
			name.SetText(state.Macros[selected].Name)
			events.SetText(strings.Join(state.Macros[selected].Events, "\n"))
		} else {
			count.SetText("Biblioteca vacía · crea una macro para empezar")
			name.SetText("")
			events.SetText("")
			name.Disable()
			events.Disable()
		}
		macroList.OnSelected = choose
		update()
	}
	if len(state.Macros) > 0 {
		selected = 0
	}
	originalTap := record.OnTapped
	record.OnTapped = func() { originalTap(); update() }
	s.availability = append(s.availability, update)
	s.endRecording = func() { stopRecording(); update() }
	s.refreshMacros = func() {
		if s.busy {
			return
		}
		commitDraft()
		if !reflect.DeepEqual(state, baseline) {
			return
		}
		var fresh savedMacros
		if err := loadLocal(macroFile, &fresh); err != nil {
			loadErr = err
			update()
			return
		}
		if reflect.DeepEqual(fresh, baseline) {
			return
		}
		state = fresh
		baseline = savedMacros{Macros: append([]savedMacro(nil), fresh.Macros...)}
		loaded = false
		selected = -1
		if len(state.Macros) > 0 {
			selected = 0
		}
		render()
	}
	render()
	library := card(container.NewBorder(
		container.NewVBox(heading("Biblioteca de macros", 18, foreground), widget.NewSeparator(), add, count),
		container.NewVBox(assignment, bindings, unassign, remove), nil, nil, macroList,
	), 315)
	editorHeader := container.NewVBox(heading("Editor de macro", 18, foreground), widget.NewSeparator(), widget.NewForm(widget.NewFormItem("Nombre", name)), container.NewBorder(nil, nil, record, advanced, recordTiming), capture,
		container.NewBorder(nil, nil, heading("Secuencia de acciones", 15, foreground), summary))
	editorFooter := container.NewVBox(widget.NewSeparator(),
		container.NewBorder(nil, nil, container.NewHBox(widget.NewButtonWithIcon("Subir", theme.MoveUpIcon(), func() { moveStep(-1) }), widget.NewButtonWithIcon("Bajar", theme.MoveDownIcon(), func() { moveStep(1) }), deleteStep), container.NewHBox(addStep, changeStep)),
		container.NewBorder(nil, nil, container.NewGridWrap(fyne.NewSize(185, 36), stepType), chooseKey, stepValue), events)
	editor := card(container.NewBorder(editorHeader, editorFooter, nil, nil, steps), 0)
	send.Importance = widget.HighImportance
	transfer := card(container.NewVBox(container.NewBorder(nil, nil, heading("Biblioteca del Aula", 16, foreground), container.NewHBox(read, send)), availability), 0)
	return container.NewBorder(nil, transfer, library, nil, editor)
}

type macroBinding struct {
	index uint8
	fn    bool
	slot  int
	label string
}

// Restore exactly the selected macro binding, verifying its slot before USB writes.
func unlinkMacroBinding(device lightingDevice, connection string, binding macroBinding) error {
	var known savedRemaps
	if err := loadLocal(remapFile, &known); err != nil {
		return err
	}
	if connection == cable {
		keys, err := device.readWiredRemaps(binding.fn)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(keys, func(k aula.KeyRemap) bool {
			return k.SourceIndex == binding.index && k.Action == aula.RemapMacro && int(k.Param1) == binding.slot
		}) {
			return fmt.Errorf("la asignación cambió; vuelve a leer la biblioteca USB")
		}
		if err := device.patchWiredRemaps([]aula.KeyRemap{{SourceIndex: binding.index}}, binding.fn); err != nil {
			return err
		}
	} else if connection == receiver {
		if macroSlot(known.layer(binding.fn)[strconv.Itoa(int(binding.index))]) != binding.slot {
			return fmt.Errorf("la asignación registrada cambió")
		}
		if err := device.resetKey(binding.index, binding.fn); err != nil {
			return err
		}
	} else {
		return fmt.Errorf("Aula desconectado")
	}
	delete(known.layer(binding.fn), strconv.Itoa(int(binding.index)))
	if err := saveLocal(remapFile, known); err != nil {
		return fmt.Errorf("tecla restaurada; error de estado local: %w", err)
	}
	return nil
}

func macroSlot(spec string) int {
	reference, ok := strings.CutPrefix(strings.ToLower(spec), "macro:")
	if !ok {
		return -1
	}
	index, _, _ := strings.Cut(reference, ":")
	slot, err := strconv.Atoi(index)
	if err != nil {
		return -1
	}
	return slot
}

func (s *lightingStudio) makeMacroBinding(index uint8, fn bool, slot int) macroBinding {
	label := fmt.Sprintf("Tecla %d", index)
	for _, key := range s.board.keys {
		if key.LightIndex == index {
			label = keyLegend(key)
			switch key.ID {
			case "INSERT":
				label = "Insert"
			case "LCTRL", "LSHIFT", "LALT":
				label += " izq."
			case "RCTRL", "RSHIFT", "RALT":
				label += " der."
			default:
				if strings.HasPrefix(key.ID, "KP_") {
					label = "Num " + label
				}
			}
			break
		}
	}
	if fn {
		label = "Fn + " + label
	}
	return macroBinding{index, fn, slot, label}
}

func (s *lightingStudio) localMacroBindings(slot int) []macroBinding {
	var known savedRemaps
	if loadLocal(remapFile, &known) != nil {
		return nil
	}
	var result []macroBinding
	for _, fn := range []bool{false, true} {
		for key, spec := range known.layer(fn) {
			index, err := strconv.ParseUint(key, 10, 8)
			if err == nil && macroSlot(spec) == slot {
				result = append(result, s.makeMacroBinding(uint8(index), fn, slot))
			}
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].label < result[j].label })
	return result
}

func (s *lightingStudio) macroAssignments(slot int) string {
	bindings := s.localMacroBindings(slot)
	if len(bindings) == 0 {
		return "Sin asignaciones registradas"
	}
	assigned := make([]string, 0, len(bindings))
	for _, binding := range bindings {
		assigned = append(assigned, binding.label)
	}
	return "Asignación registrada · " + strings.Join(assigned, ", ")
}

func macroSummary(text string) string {
	var steps []string
	for _, line := range strings.Split(text, "\n") {
		action, value, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		switch action {
		case "down":
			steps = append(steps, "Pulsar "+strings.ToUpper(value))
		case "up":
			steps = append(steps, "Soltar "+strings.ToUpper(value))
		case "delay":
			steps = append(steps, "Esperar "+value+" ms")
		case "tap":
			key, duration, hasDuration := strings.Cut(value, ":")
			label := "Pulsar y soltar " + strings.ToUpper(key)
			if hasDuration {
				label += " · " + duration + " ms"
			}
			steps = append(steps, label)
		case "text":
			steps = append(steps, "Escribir «"+value+"»")
		default:
			steps = append(steps, line)
		}
	}
	if len(steps) == 0 {
		return "Graba las teclas que quieres repetir."
	}
	const previewLimit = 7
	preview := strings.Join(steps[:min(len(steps), previewLimit)], "  ›  ")
	if len(steps) > previewLimit {
		preview += fmt.Sprintf("  ·  %d pasos más", len(steps)-previewLimit)
	}
	return preview
}

func parseMacros(state savedMacros) ([][]aula.MacroEvent, error) {
	parsed := make([][]aula.MacroEvent, len(state.Macros))
	for i, macro := range state.Macros {
		if utf8.RuneCountInString(macro.Name) > 40 {
			return nil, fmt.Errorf("el nombre de la macro %d supera 40 caracteres", i)
		}
		var err error
		parsed[i], err = aula.ParseMacroEvents(macro.Events)
		if err != nil {
			return nil, fmt.Errorf("macro %d: %w", i, err)
		}
	}
	_, err := aula.BuildMacroTable(parsed)
	return parsed, err
}

type macroRecorder struct {
	widget.Entry
	held   map[string]bool
	last   time.Time
	timing int
}

func (r *macroRecorder) KeyDown(event *fyne.KeyEvent) {
	if r.held == nil {
		r.Entry.KeyDown(event)
		return
	}
	key := macroKey(event.Name)
	if key != "" && !r.held[key] {
		r.held[key] = true
		r.appendEvent("down:" + key)
	}
}

func (r *macroRecorder) KeyUp(event *fyne.KeyEvent) {
	if r.held == nil {
		r.Entry.KeyUp(event)
		return
	}
	key := macroKey(event.Name)
	if r.held[key] {
		delete(r.held, key)
		r.appendEvent("up:" + key)
	}
}

func (r *macroRecorder) TypedKey(event *fyne.KeyEvent) {
	if r.held == nil {
		r.Entry.TypedKey(event)
	}
}

func (r *macroRecorder) TypedRune(value rune) {
	if r.held == nil {
		r.Entry.TypedRune(value)
	}
}

func (r *macroRecorder) appendEvent(event string) {
	now := time.Now()
	text := strings.TrimRight(r.Text, "\n")
	if text != "" {
		text += "\n"
	}
	if !r.last.IsZero() && r.timing != 2 {
		delay := min(65535, max(10, now.Sub(r.last).Milliseconds()))
		if r.timing == 1 {
			delay = 50
		}
		text += fmt.Sprintf("delay:%d\n", delay)
	}
	r.SetText(text + event)
	r.last = now
}

func (r *macroRecorder) stop() {
	var keys []string
	for key := range r.held {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		r.appendEvent("up:" + key)
	}
	r.held = nil
}

var macroKeys = map[fyne.KeyName]string{
	fyne.KeyEscape: "esc", fyne.KeyReturn: "enter", fyne.KeyEnter: "numenter", fyne.KeyPageUp: "pageup", fyne.KeyPageDown: "pagedown",
	desktop.KeyControlLeft: "lctrl", desktop.KeyControlRight: "rctrl", desktop.KeyShiftLeft: "lshift", desktop.KeyShiftRight: "rshift",
	desktop.KeyAltLeft: "lalt", desktop.KeyAltRight: "ralt", desktop.KeySuperLeft: "lwin", desktop.KeySuperRight: "rwin",
	" ": "space", "`": "grave", "-": "minus", "=": "equal", "[": "lbracket", "]": "rbracket", "\\": "backslash",
	";": "semicolon", "'": "quote", ",": "comma", ".": "dot", "/": "slash", "*": "numstar", "+": "numplus",
}

func macroKey(name fyne.KeyName) string {
	if mapped := macroKeys[name]; mapped != "" {
		return mapped
	}
	key := strings.ToLower(string(name))
	if digit, ok := strings.CutPrefix(key, "kp_"); ok {
		key = "num" + digit
	}
	if _, ok := aula.KeyNameToHID[key]; ok && key != "fn" {
		return key
	}
	return ""
}

// Keep existing names if the ordered hardware slot contains the same events.
func importWiredMacros(stored [][]aula.MacroEvent, local savedMacros) (savedMacros, error) {
	result := savedMacros{Macros: make([]savedMacro, len(stored))}
	for i, events := range stored {
		if i < len(local.Macros) {
			candidate := local.Macros[i]
			parsed, err := aula.ParseMacroEvents(candidate.Events)
			if err == nil && slices.Equal(parsed, events) {
				result.Macros[i] = candidate
				continue
			}
		}
		macro := savedMacro{Name: fmt.Sprintf("Macro %02d", i+1)}
		for _, event := range events {
			switch event[3] {
			case 0x50:
				macro.Events = append(macro.Events, fmt.Sprintf("delay:%d", binary.LittleEndian.Uint16(event[:2])))
			case 0xb0, 0x30:
				key := ""
				for name, hid := range aula.KeyNameToHID {
					if hid == event[2] {
						key = name
						break
					}
				}
				if key == "" {
					return savedMacros{}, fmt.Errorf("tecla de macro desconocida: %02x", event[2])
				}
				kind := "up"
				if event[3] == 0xb0 {
					kind = "down"
				}
				macro.Events = append(macro.Events, kind+":"+key)
			default:
				return savedMacros{}, fmt.Errorf("evento de macro desconocido: %02x", event[3])
			}
		}
		result.Macros[i] = macro
	}
	return result, nil
}
