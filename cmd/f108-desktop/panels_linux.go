package main

import (
	"errors"
	"fmt"
	"sort"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/inferno9246/aula-studio/pkg/aula"
)

func panel(label string, controls ...fyne.CanvasObject) fyne.CanvasObject {
	return card(container.NewVBox(append([]fyne.CanvasObject{heading(label, 18, foreground), widget.NewSeparator()}, controls...)...), 0)
}

func (s *lightingStudio) devicePanel() fyne.CanvasObject {
	clock := widget.NewButtonWithIcon("Sincronizar reloj", clockGlyph, s.syncDeviceClock)
	battery := widget.NewButtonWithIcon("Leer batería", batteryGlyph, func() { s.pollBattery(true) })
	power := wrappedLabel("")
	setting := savedSettings{Sleep: 2, Response: 1}
	savedErr := loadLocal(settingsFile, &setting)
	if setting.Sleep > 3 || setting.Response < 1 || setting.Response > 5 {
		setting = savedSettings{Sleep: 2, Response: 1}
		savedErr = fmt.Errorf("los ajustes locales están fuera de rango")
	}
	local := widget.NewLabel("Valores iniciales del formulario")
	if setting.Known {
		local.SetText("Últimos ajustes enviados por la aplicación")
	}
	if savedErr != nil {
		local.SetText(savedErr.Error())
	}
	sleep := widget.NewSelect([]string{"Sin reposo", "1 minuto", "5 minutos", "30 minutos"}, nil)
	sleep.SetSelectedIndex(int(setting.Sleep))
	response := widget.NewSelect([]string{"Nivel 1 · Más rápido", "Nivel 2", "Nivel 3", "Nivel 4", "Nivel 5 · Más tolerante"}, nil)
	response.SetSelectedIndex(int(setting.Response) - 1)
	latency := wrappedLabel("")
	rf := [5]string{"5–6", "7–9", "10–12", "15–17", "19–21"}
	usb := [5]string{"2–3", "5–6", "8–9", "13–14", "17–18"}
	updateLatency := func(string) {
		if i := response.SelectedIndex(); i >= 0 {
			latency.SetText(fmt.Sprintf("Según AULA, aprox. %s ms por 2.4 GHz y %s ms por USB. Si aparecen pulsaciones dobles, sube de nivel.", rf[i], usb[i]))
		}
	}
	updateLatency(response.Selected)
	response.OnChanged = updateLatency
	altTab := widget.NewCheck("Bloquear Alt+Tab", nil)
	altF4 := widget.NewCheck("Bloquear Alt+F4", nil)
	win := widget.NewCheck("Bloquear tecla Super", nil)
	fn := widget.NewSelect([]string{"Mantener pulsada", "Alternar con una pulsación"}, nil)
	fn.SetSelectedIndex(0)
	wiredOptions := container.NewVBox(widget.NewSeparator(), heading("Atajos y Fn", 16, foreground), altTab, altF4, win,
		widget.NewForm(widget.NewFormItem("Modo Fn", fn)))
	var original aula.FunctionSettings
	var loaded bool
	var version uint64
	var lastConnection string
	showSettings := func(values aula.FunctionSettings) {
		sleep.SetSelectedIndex(int(values.Sleep))
		response.SetSelectedIndex(int(values.Response) - 1)
		altTab.SetChecked(values.BlockAltTab)
		altF4.SetChecked(values.BlockAltF4)
		win.SetChecked(values.BlockWin)
		if values.FnToggle {
			fn.SetSelectedIndex(1)
		} else {
			fn.SetSelectedIndex(0)
		}
	}
	read := widget.NewButton("Leer ajustes del Aula", func() {
		if s.active != cable || s.busy {
			return
		}
		currentVersion := s.connectionVersion
		loaded = false
		s.runOperation("Leyendo ajustes USB…", func(connection string) (string, error) {
			values, err := s.device.readWiredSettings()
			if err != nil {
				return "", err
			}
			s.onUI(func() {
				if s.connectionVersion == currentVersion {
					original, loaded, version = values, true, currentVersion
					showSettings(values)
					local.SetText("Ajustes actuales leídos del Aula")
				}
			})
			return "Ajustes USB leídos y verificados.", nil
		})
	})
	apply := widget.NewButton("Aplicar ajustes", func() {
		if s.busy || sleep.SelectedIndex() < 0 || response.SelectedIndex() < 0 {
			return
		}
		values := savedSettings{Sleep: uint8(sleep.SelectedIndex()), Response: uint8(response.SelectedIndex() + 1), Known: true}
		if s.active == cable && loaded && version == s.connectionVersion {
			desired := aula.FunctionSettings{Sleep: values.Sleep, Response: values.Response, BlockAltTab: altTab.Checked, BlockAltF4: altF4.Checked, BlockWin: win.Checked, FnToggle: fn.SelectedIndex() == 1}
			previous, currentVersion := original, version
			s.runOperation("Aplicando y verificando ajustes USB…", func(connection string) (string, error) {
				err := s.device.applyWiredSettings(previous, desired)
				s.onUI(func() {
					if s.connectionVersion == currentVersion {
						loaded = err == nil
						if loaded {
							original = desired
							local.SetText("Ajustes verificados en el Aula")
						} else {
							local.SetText("Vuelve a leer los ajustes del Aula")
						}
					}
				})
				if err != nil {
					return "", err
				}
				return "Ajustes aplicados y comprobados por USB.", nil
			})
			return
		}
		if s.active != receiver || savedErr != nil {
			return
		}
		s.runOperation("Enviando ajustes…", func(string) (string, error) {
			if err := s.device.settings(values.Sleep, values.Response); err != nil {
				return "", err
			}
			if err := saveLocal(settingsFile, values); err != nil {
				return "", fmt.Errorf("ajustes aplicados. Error al guardar el estado local: %w", err)
			}
			s.onUI(func() {
				setting = values
				if s.active == receiver {
					local.SetText("Últimos ajustes enviados por la aplicación")
				}
			})
			return "Ajustes aplicados.", nil
		})
	})
	apply.Importance = widget.HighImportance
	settingsPanel := panel("Ajustes del teclado", local, read, widget.NewForm(widget.NewFormItem("Reposo", sleep), widget.NewFormItem("Respuesta", response)), latency, wiredOptions, apply)
	s.availability = append(s.availability, func() {
		wired := s.active == cable
		if lastConnection != s.active {
			loaded = false
			lastConnection = s.active
			if wired {
				local.SetText("Lee los ajustes guardados en el Aula para editarlos.")
			} else {
				sleep.SetSelectedIndex(int(setting.Sleep))
				response.SetSelectedIndex(int(setting.Response) - 1)
				if savedErr != nil {
					local.SetText(savedErr.Error())
				} else if setting.Known {
					local.SetText("Últimos ajustes enviados por la aplicación")
				} else {
					local.SetText("Valores iniciales del formulario")
				}
			}
		}
		editable := !s.busy && ((wired && loaded && version == s.connectionVersion) || (s.active == receiver && savedErr == nil))
		visible(clock, s.active != bluetooth)
		setActionEnabled(clock, s.hasConfigTransport() && !s.busy)
		visible(battery, s.active != "")
		setActionEnabled(battery, s.active != "" && !s.busy)
		visible(settingsPanel, s.active != bluetooth)
		switch s.active {
		case bluetooth:
			power.SetText("Bluetooth conectado. Batería consultada directamente por GATT; carga sin señal disponible. La unidad expone un canal OTA y reportes de entrada. Usa cable o 2.4 GHz para configurar iluminación, macros y ajustes.")
		case cable:
			power.SetText("Cable directo. Se consulta la batería del propio Aula si Linux la expone. El porcentaje o estado de carga que no informe el dispositivo se mantiene como desconocido.")
		case receiver:
			power.SetText("2.4 GHz: porcentaje de batería consultado al receptor. El reloj LCD se sincroniza por este modo y por cable.")
		default:
			power.SetText("Conecta el Aula para consultar la batería o sincronizar el reloj.")
		}
		setActionEnabled(read, wired && !s.busy)
		setActionEnabled(apply, editable)
		for _, control := range []fyne.Disableable{sleep, response, altTab, altF4, win, fn} {
			if editable && control.Disabled() {
				control.Enable()
			} else if !editable && !control.Disabled() {
				control.Disable()
			}
		}
		visible(read, wired)
		visible(wiredOptions, wired)
	})
	return formPage(
		panel("Estado y reloj", container.NewHBox(clock, battery), power),
		settingsPanel,
	)
}

func (s *lightingStudio) restoreSavedKeys(connection string) (string, error) {
	var saved savedRemaps
	if err := loadLocal(remapFile, &saved); err != nil {
		return "", err
	}
	known := make(map[int]bool)
	for _, name := range s.remappableKeys() {
		known[int(aula.KeyNameToIndex[name])] = true
	}
	count := 0
	for _, fn := range []bool{false, true} {
		layer := saved.layer(fn)
		var indices []int
		for value := range layer {
			if index, err := strconv.Atoi(value); err == nil && known[index] {
				indices = append(indices, index)
			}
		}
		sort.Ints(indices)
		if connection == cable && len(indices) > 0 {
			keys := make([]aula.KeyRemap, 0, len(indices))
			for _, index := range indices {
				keys = append(keys, aula.KeyRemap{SourceIndex: uint8(index)})
			}
			if err := s.device.patchWiredRemaps(keys, fn); err != nil {
				return "", fmt.Errorf("%d cambios confirmados antes del error: %w", count, err)
			}
			for _, index := range indices {
				delete(layer, strconv.Itoa(index))
			}
			count += len(indices)
			if err := saveLocal(remapFile, saved); err != nil {
				return "", err
			}
			continue
		}
		for _, index := range indices {
			if err := s.device.resetKey(uint8(index), fn); err != nil {
				if count != 0 {
					err = errors.Join(err, saveLocal(remapFile, saved))
				}
				return "", fmt.Errorf("%d asignaciones restauradas antes del error: %w", count, err)
			}
			delete(layer, strconv.Itoa(index))
			count++
		}
	}
	if count == 0 {
		return "No hay asignaciones registradas para restaurar.", nil
	}
	return fmt.Sprintf("Se restauraron %d asignaciones.", count), saveLocal(remapFile, saved)
}

func (s *lightingStudio) remappableKeys() []string {
	visible := make(map[uint8]bool, len(s.board.keys))
	for _, key := range s.board.keys {
		visible[key.LightIndex] = true
	}
	var keys []string
	for name, index := range aula.KeyNameToIndex {
		if visible[index] && name != "fn" {
			keys = append(keys, name)
		}
	}
	sort.Strings(keys)
	return keys
}
