package main

import (
	"fmt"
	"image/color"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/inferno9246/aula-studio/internal/effects"
	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/internal/music"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

const profilesFile = "gui-profiles.json"
const profileNative = "Efecto del Aula"
const profileStatic = "Mapa RGB por tecla"
const profileCustom = "Efecto propio"

type savedProfile struct {
	Name        string               `json:"name"`
	Application string               `json:"application"`
	AppID       string               `json:"app_id,omitempty"`
	WindowTitle string               `json:"window_title,omitempty"`
	AutoEnabled bool                 `json:"auto_enabled,omitempty"`
	BandPalette byte                 `json:"band_palette,omitempty"`
	Kind        string               `json:"kind"`
	Native      aula.LightingConfig  `json:"native"`
	Static      savedPerKey          `json:"static"`
	Custom      *effects.Composition `json:"custom,omitempty"`
	Bindings    savedRemaps          `json:"bindings"`
	Macros      savedMacros          `json:"macros"`
}
type profilesLibrary struct {
	Profiles       []savedProfile `json:"profiles"`
	Automatic      bool           `json:"automatic,omitempty"`
	DefaultProfile string         `json:"default_profile,omitempty"`
	FortniteSeeded bool           `json:"fortnite_seeded,omitempty"`
}

func newProfile(name string) savedProfile {
	return savedProfile{Name: name, Kind: profileNative, Native: aula.DefaultLightingConfig()}
}
func (p savedProfile) clone() savedProfile {
	copy := p
	if p.Static.Keys != nil {
		copy.Static.Keys = cloneMap(p.Static.Keys)
	}
	copy.Bindings = savedRemaps{Normal: cloneMap(p.Bindings.Normal), FN: cloneMap(p.Bindings.FN)}
	copy.Macros.Macros = slices.Clone(p.Macros.Macros)
	for i := range copy.Macros.Macros {
		copy.Macros.Macros[i].Events = slices.Clone(copy.Macros.Macros[i].Events)
	}
	if p.Custom != nil {
		doc := p.Custom.Clone()
		copy.Custom = &doc
	}
	return copy
}
func cloneMap(input map[string]string) map[string]string {
	result := make(map[string]string, len(input))
	for k, v := range input {
		result[k] = v
	}
	return result
}

func (s *lightingStudio) validateProfile(p savedProfile) error {
	if len(strings.TrimSpace(p.Name)) == 0 || len([]rune(p.Name)) > 64 {
		return fmt.Errorf("escribe un nombre de perfil de hasta 64 caracteres")
	}
	switch p.Kind {
	case profileNative:
		if p.Native.Mode < 0 || p.Native.Mode > 19 || p.Native.Brightness > 5 || p.Native.Speed > 5 || p.Native.Direction > 1 {
			return fmt.Errorf("configuración de iluminación inválida")
		}
	case profileStatic:
		if p.Static.Keys == nil || p.Static.Brightness > 5 {
			return fmt.Errorf("captura un mapa RGB por tecla desde Iluminación")
		}
		if _, err := s.profileColors(p.Static); err != nil {
			return err
		}
	case profileCustom:
		if int(p.BandPalette) > len(music.ForegroundNames()) {
			return fmt.Errorf("paleta inalámbrica inválida")
		}
		if p.Custom == nil {
			return fmt.Errorf("selecciona un efecto propio guardado")
		}
		if err := p.Custom.Validate(s.board.keys); err != nil {
			return err
		}
	default:
		return fmt.Errorf("tipo de iluminación inválido")
	}
	return nil
}
func (s *lightingStudio) profileColors(p savedPerKey) ([]aula.KeyColor, error) {
	var colors []aula.KeyColor
	for _, k := range s.board.keys {
		if value, ok := p.Keys[strconv.Itoa(int(k.LightIndex))]; ok {
			c, err := parsePaint(value)
			if err != nil {
				return nil, err
			}
			colors = append(colors, aula.KeyColor{LightIndex: k.LightIndex, R: c.R, G: c.G, B: c.B})
		}
	}
	return colors, nil
}

func (s *lightingStudio) activateProfile(p savedProfile) {
	if s.busy || !s.hasConfigTransport() {
		return
	}
	if err := s.validateProfile(p); err != nil {
		s.notice.SetText(err.Error())
		return
	}
	p = p.clone()
	if p.Kind == profileCustom {
		if p.Custom.Animated() {
			if s.active == receiver {
				s.chooseBandPlayback(*p.Custom, "profile")
				return
			}
			s.startCustom(*p.Custom, "profile")
			return
		}
		s.applyCustomFrame(effects.Render(*p.Custom, s.board.keys, 0, nil))
		return
	}
	s.overrideAutoProfile()
	version := s.connectionVersion
	s.runOperation("Aplicando perfil «"+p.Name+"»…", func(connection string) (string, error) {
		last := savedLighting{}
		if p.Kind == profileNative {
			if err := s.device.applyEffect(connection, p.Native); err != nil {
				return "", err
			}
			last.Effect = &p.Native
		} else {
			colors, err := s.profileColors(p.Static)
			if err != nil {
				return "", err
			}
			if err = s.device.applyPerKey(connection, colors, p.Static.Brightness); err != nil {
				return "", err
			}
			last.PerKey = &p.Static
			if err := saveLocal(perKeyFile, p.Static); err != nil {
				return "", err
			}
		}
		if err := saveLocal(lightingFile, last); err != nil {
			return "", err
		}
		if p.Kind == profileNative {
			s.onUI(func() {
				if s.connectionVersion == version && s.syncNativeControls != nil {
					s.syncNativeControls(p.Native)
				}
			})
			return "Guardado en el Aula · " + effectNames[p.Native.Mode] + " · puedes cerrar Studio.", nil
		}
		return "Perfil «" + p.Name + "» aplicado.", nil
	})
}

// Resolve macro references against the uploaded global library. Profiles keep
// their own copy of referenced definitions so renaming/reordering slots never
// silently assigns a different macro.
func resolveProfileBindings(p savedProfile, current savedMacros) (savedRemaps, error) {
	result := savedRemaps{}
	for _, fn := range []bool{false, true} {
		for index, target := range p.Bindings.layer(fn) {
			if ref, ok := strings.CutPrefix(strings.ToLower(target), "macro:"); ok {
				slot, suffix, hasSuffix := strings.Cut(ref, ":")
				n, err := strconv.Atoi(slot)
				if err != nil || n < 0 || n >= len(p.Macros.Macros) {
					return result, fmt.Errorf("referencia a macro inválida en tecla %s", index)
				}
				wanted := p.Macros.Macros[n]
				resolved := -1
				for i, m := range current.Macros {
					if reflect.DeepEqual(m, wanted) {
						resolved = i
						break
					}
				}
				if resolved < 0 {
					return result, fmt.Errorf("la macro «%s» no está en la biblioteca enviada. Revísala en Macros.", wanted.Name)
				}
				target = fmt.Sprintf("macro:%d", resolved)
				if hasSuffix {
					target += ":" + suffix
				}
			}
			result.layer(fn)[index] = target
		}
	}
	return result, nil
}

// profileMacroSlots validates the references and returns the ordered profile slots
// used by its assignments.
func profileMacroSlots(p savedProfile) (map[int]bool, error) {
	slots := make(map[int]bool)
	for _, fn := range []bool{false, true} {
		for index, target := range p.Bindings.layer(fn) {
			if ref, ok := strings.CutPrefix(strings.ToLower(target), "macro:"); ok {
				slot, _, _ := strings.Cut(ref, ":")
				n, err := strconv.Atoi(slot)
				if err != nil || n < 0 || n >= len(p.Macros.Macros) {
					return nil, fmt.Errorf("referencia a macro inválida en tecla %s", index)
				}
				slots[n] = true
			}
		}
	}
	return slots, nil
}

func extendProfileMacros(p savedProfile, current savedMacros, slots map[int]bool) savedMacros {
	result := savedMacros{Macros: slices.Clone(current.Macros)}
	for i, wanted := range p.Macros.Macros {
		if !slots[i] {
			continue
		}
		if !slices.ContainsFunc(result.Macros, func(m savedMacro) bool { return reflect.DeepEqual(m, wanted) }) {
			result.Macros = append(result.Macros, wanted)
		}
	}
	return result
}

func (s *lightingStudio) applyProfileBindings(p savedProfile, connection string) (string, error) {
	var current savedMacros
	var known savedRemaps
	if err := loadLocal(macroFile, &current); err != nil {
		return "", err
	}
	if err := loadLocal(remapFile, &known); err != nil {
		return "", err
	}
	var actualMacros, desiredMacros [][]aula.MacroEvent
	var syncMacros bool
	if connection == cable {
		slots, err := profileMacroSlots(p)
		if err != nil {
			return "", err
		}
		if len(slots) > 0 {
			actualMacros, err = s.device.readWiredMacros()
			if err != nil {
				return "", err
			}
			current, err = importWiredMacros(actualMacros, current)
			if err != nil {
				return "", err
			}
			current = extendProfileMacros(p, current, slots)
			desiredMacros, err = parseMacros(current)
			if err != nil {
				return "", err
			}
			syncMacros = true
		}
	}
	desired, err := resolveProfileBindings(p, current)
	if err != nil {
		return "", err
	}
	valid := map[uint8]bool{}
	for _, name := range s.remappableKeys() {
		valid[aula.KeyNameToIndex[name]] = true
	}
	type change struct {
		index  uint8
		fn     bool
		target string
		remap  aula.KeyRemap
	}
	var changes []change
	for _, fn := range []bool{false, true} {
		old, next := known.layer(fn), desired.layer(fn)
		indices := map[string]bool{}
		for index := range old {
			indices[index] = true
		}
		for index := range next {
			indices[index] = true
		}
		var sorted []string
		for index := range indices {
			sorted = append(sorted, index)
		}
		sort.Strings(sorted)
		for _, raw := range sorted {
			if old[raw] == next[raw] && (connection != cable || next[raw] == "") {
				continue
			}
			index, err := strconv.ParseUint(raw, 10, 8)
			if err != nil || !valid[uint8(index)] {
				return "", fmt.Errorf("tecla desconocida %s", raw)
			}
			c := change{index: uint8(index), fn: fn, target: next[raw]}
			if c.target != "" {
				c.remap, err = aula.ParseRemapTarget(c.index, c.target)
				if err != nil {
					return "", err
				}
			}
			changes = append(changes, c)
		}
	}
	if connection == cable {
		if syncMacros {
			if !slices.EqualFunc(actualMacros, desiredMacros, slices.Equal[[]aula.MacroEvent]) {
				if err := s.device.applyWiredMacros(actualMacros, desiredMacros); err != nil {
					return "", err
				}
			}
			if err := saveLocal(macroFile, current); err != nil {
				return "", err
			}
		}
		confirmed := 0
		for _, fn := range []bool{false, true} {
			var patch []aula.KeyRemap
			for _, change := range changes {
				if change.fn != fn {
					continue
				}
				key := change.remap
				if change.target == "" {
					key = aula.KeyRemap{SourceIndex: change.index}
				}
				patch = append(patch, key)
			}
			if len(patch) == 0 {
				continue
			}
			if err := s.device.patchWiredRemaps(patch, fn); err != nil {
				return "", fmt.Errorf("%d cambios confirmados antes del error: %w", confirmed, err)
			}
			for _, change := range changes {
				if change.fn != fn {
					continue
				}
				index := strconv.Itoa(int(change.index))
				if change.target == "" {
					delete(known.layer(fn), index)
				} else {
					known.layer(fn)[index] = change.target
				}
			}
			confirmed += len(patch)
			if err := saveLocal(remapFile, known); err != nil {
				return "", err
			}
		}
		return fmt.Sprintf("Asignaciones USB verificadas · %d teclas.", confirmed), nil
	}
	for i, c := range changes {
		if c.target == "" {
			err = s.device.resetKey(c.index, c.fn)
		} else {
			err = s.device.remap(c.remap, c.fn)
		}
		if err != nil {
			return "", fmt.Errorf("%d cambios confirmados antes del error: %w", i, err)
		}
		mapping := known.layer(c.fn)
		index := strconv.Itoa(int(c.index))
		if c.target == "" {
			delete(mapping, index)
		} else {
			mapping[index] = c.target
		}
		if err := saveLocal(remapFile, known); err != nil {
			return "", fmt.Errorf("tecla actualizada; no se pudo guardar el registro: %w", err)
		}
	}
	return fmt.Sprintf("Asignaciones del perfil aplicadas · %d cambios.", len(changes)), nil
}

type profileEditor struct {
	s                                                      *lightingStudio
	library                                                profilesLibrary
	loadErr                                                error
	selected                                               int
	p                                                      savedProfile
	updating, dirty                                        bool
	effects                                                effectsLibrary
	list                                                   *widget.List
	name, app, appID, windowTitle                          *widget.Entry
	profileAuto, globalAuto                                *widget.Check
	defaultProfile                                         *widget.Select
	autoStatus, detectionStatus                            *widget.Label
	kind, nativeMode, customSelect                         *widget.Select
	wirelessPlayback                                       *widget.Select
	bright, speed                                          *widget.Slider
	multicolor, reverse                                    *widget.Check
	color                                                  *widget.Button
	nativePanel, staticPanel, customPanel                  *fyne.Container
	staticInfo, status, bindingsInfo, count                *widget.Label
	board                                                  *keyboardPreview
	latestCustom                                           effects.Frame
	activate, staticFrame, applyBindings, stop, editEffect *widget.Button
	macroSelect, keySelect, layerSelect, bindingSelect     *widget.Select
	target                                                 *widget.Entry
	bindingRows                                            []profileBinding
	started                                                time.Time
}
type profileBinding struct {
	index  string
	fn     bool
	target string
}

func (s *lightingStudio) profilesPanel() fyne.CanvasObject {
	e := &profileEditor{s: s, selected: -1, p: newProfile("Mi perfil"), started: time.Now()}
	e.loadErr = loadLocal(profilesFile, &e.library)
	s.automatic.setLibrary(e.library)
	e.board = newKeyboardPreview(s.board.keys, nil)
	e.board.minWidth = 400
	e.status = wrappedLabel("Activa la iluminación o configura la detección por aplicación.")
	e.count = widget.NewLabel("")
	e.list = widget.NewList(func() int { return len(e.library.Profiles) }, func() fyne.CanvasObject { return widget.NewLabel("") }, func(i widget.ListItemID, row fyne.CanvasObject) {
		p := e.library.Profiles[i]
		label := p.Name
		if p.Application != "" {
			label += " · " + p.Application
		}
		if p.AutoEnabled {
			label += " · Auto"
		}
		row.(*widget.Label).SetText(label)
	})
	e.list.OnSelected = func(i widget.ListItemID) {
		if !e.updating && i >= 0 && i < len(e.library.Profiles) {
			e.selectProfile(i)
		}
	}
	add := widget.NewButtonWithIcon("Nuevo perfil", theme.ContentAddIcon(), func() { e.switchProfile(-1, newProfile("Mi perfil")) })
	remove := widget.NewButton("Eliminar perfil…", func() {
		if e.selected < 0 {
			return
		}
		i := e.selected
		dialog.NewConfirm("Eliminar perfil", "¿Eliminar «"+e.library.Profiles[i].Name+"» de la biblioteca local?", func(ok bool) {
			if !ok {
				return
			}
			next := e.library
			next.Profiles = slices.Delete(slices.Clone(e.library.Profiles), i, i+1)
			if next.DefaultProfile == e.library.Profiles[i].Name {
				next.DefaultProfile = ""
			}
			if err := saveLocal(profilesFile, next); err != nil {
				e.status.SetText(err.Error())
				return
			}
			e.library = next
			s.automatic.setLibrary(e.library)
			e.selected = -1
			e.p = newProfile("Mi perfil")
			e.dirty = false
			e.refresh()
		}, s.window).Show()
	})
	save := widget.NewButtonWithIcon("Guardar perfil", theme.DocumentSaveIcon(), e.saveProfile)
	save.Importance = widget.HighImportance
	e.autoStatus = wrappedLabel("Detección automática desactivada")
	e.globalAuto = widget.NewCheck("Detección automática", func(value bool) {
		if e.updating || e.loadErr != nil {
			return
		}
		next := e.library
		next.Automatic = value
		if err := saveLocal(profilesFile, next); err != nil {
			e.status.SetText(err.Error())
			e.refreshAutoControls()
			return
		}
		e.library = next
		s.automatic.setLibrary(next)
		e.refreshAutoControls()
	})
	e.defaultProfile = widget.NewSelect(nil, func(value string) {
		if e.updating || value == "" || e.loadErr != nil {
			return
		}
		next := e.library
		next.DefaultProfile = value
		if value == automaticRestoreLabel {
			next.DefaultProfile = ""
		}
		if err := saveLocal(profilesFile, next); err != nil {
			e.status.SetText(err.Error())
			e.refreshAutoControls()
			return
		}
		e.library = next
		s.automatic.setLibrary(next)
	})
	left := card(container.NewBorder(container.NewVBox(heading("Perfiles", 18, foreground), widget.NewSeparator(), e.globalAuto, e.autoStatus, heading("Perfil predeterminado", 13, muted), e.defaultProfile, widget.NewSeparator(), add, e.count), container.NewVBox(save, remove), nil, nil, e.list), 255)
	e.name = widget.NewEntry()
	e.name.SetPlaceHolder("Nombre del perfil")
	e.app = widget.NewEntry()
	e.app.SetPlaceHolder("Ej. Counter-Strike")
	e.name.OnChanged = func(v string) {
		if !e.updating {
			e.p.Name = v
			e.dirty = true
		}
	}
	e.app.OnChanged = func(v string) {
		if !e.updating {
			e.p.Application = v
			e.dirty = true
		}
	}
	e.appID = widget.NewEntry()
	e.appID.SetPlaceHolder("Identificador exacto de Niri")
	e.appID.OnChanged = func(v string) {
		if !e.updating {
			e.p.AppID = strings.TrimSpace(v)
			e.dirty = true
			e.refreshDetectionStatus()
		}
	}
	e.windowTitle = widget.NewEntry()
	e.windowTitle.SetPlaceHolder("Opcional, ej. Fortnite")
	e.windowTitle.OnChanged = func(v string) {
		if !e.updating {
			e.p.WindowTitle = v
			e.dirty = true
			e.refreshDetectionStatus()
		}
	}
	e.profileAuto = widget.NewCheck("Activar iluminación automáticamente", func(v bool) {
		if !e.updating {
			e.p.AutoEnabled = v
			e.dirty = true
			e.refreshDetectionStatus()
		}
	})
	e.detectionStatus = wrappedLabel("")
	chooseApp := widget.NewButtonWithIcon("Elegir aplicación…", theme.SearchIcon(), e.chooseApplication)
	detection := panel("Detección por aplicación", chooseApp, widget.NewForm(widget.NewFormItem("ID de aplicación", e.appID), widget.NewFormItem("Título contiene", e.windowTitle)), e.profileAuto, e.detectionStatus, wrappedLabel("Guarda el perfil para aplicar sus reglas. Los cambios de teclas y macros se confirman manualmente."))
	e.kind = widget.NewSelect([]string{profileNative, profileStatic, profileCustom}, func(v string) {
		if !e.updating {
			e.p.Kind = v
			e.dirty = true
			e.refreshLighting()
		}
	})
	e.nativeMode = widget.NewSelect(effectNames, func(v string) {
		if !e.updating {
			if i := slices.Index(effectNames, v); i >= 0 {
				e.p.Native.Mode = aula.LightingMode(i)
				e.dirty = true
			}
		}
	})
	e.bright = widget.NewSlider(0, 5)
	e.bright.OnChanged = func(v float64) {
		if !e.updating {
			e.p.Native.Brightness = uint8(v)
			e.dirty = true
		}
	}
	e.speed = widget.NewSlider(0, 5)
	e.speed.OnChanged = func(v float64) {
		if !e.updating {
			e.p.Native.Speed = uint8(v)
			e.dirty = true
		}
	}
	e.multicolor = widget.NewCheck("Multicolor", func(v bool) {
		if !e.updating {
			e.p.Native.Colorful = v
			e.dirty = true
		}
	})
	e.reverse = widget.NewCheck("Dirección invertida", func(v bool) {
		if !e.updating {
			e.p.Native.Direction = 0
			if v {
				e.p.Native.Direction = 1
			}
			e.dirty = true
		}
	})
	e.color = widget.NewButtonWithIcon("Color", theme.ColorPaletteIcon(), func() {
		v := rgb(uint32(e.p.Native.R)<<16 | uint32(e.p.Native.G)<<8 | uint32(e.p.Native.B))
		showPaintDialog(s.window, v, func(c color.NRGBA) {
			e.p.Native.R, e.p.Native.G, e.p.Native.B = c.R, c.G, c.B
			e.color.SetText(paintHex(c))
			e.dirty = true
		})
	})
	e.nativePanel = container.NewVBox(e.nativeMode, container.NewGridWithColumns(2, e.multicolor, e.reverse), e.color, container.NewBorder(nil, nil, heading("Brillo", 13, muted), nil, e.bright), container.NewBorder(nil, nil, heading("Velocidad", 13, muted), nil, e.speed))
	e.staticInfo = wrappedLabel("")
	e.staticPanel = container.NewVBox(e.staticInfo, widget.NewButton("Capturar mapa por tecla guardado", func() {
		var mapState savedPerKey
		if err := loadLocal(perKeyFile, &mapState); err != nil {
			e.status.SetText(err.Error())
			return
		}
		if mapState.Keys == nil {
			e.status.SetText("Aún no hay un mapa por tecla guardado.")
			return
		}
		e.p.Static = mapState
		e.p.Kind = profileStatic
		e.dirty = true
		e.refresh()
	}))
	e.customSelect = widget.NewSelect(nil, func(v string) {
		if e.updating {
			return
		}
		if i := e.customSelect.SelectedIndex(); i >= 0 && i < len(e.effects.Effects) {
			doc := e.effects.Effects[i].Clone()
			e.p.Custom = &doc
			e.dirty = true
			e.refreshLighting()
		}
	})
	e.customSelect.PlaceHolder = "Selecciona un efecto guardado en Crear"
	e.editEffect = widget.NewButton("Editar efecto en Crear", e.editCustomEffect)
	e.editEffect.Importance = widget.HighImportance
	modes := []string{"Fotograma RGB estático"}
	for _, palette := range music.ForegroundNames() {
		modes = append(modes, "Bandas · "+palette)
	}
	e.wirelessPlayback = widget.NewSelect(modes, func(string) {
		if !e.updating && e.wirelessPlayback.SelectedIndex() >= 0 {
			e.p.BandPalette = byte(e.wirelessPlayback.SelectedIndex())
			e.dirty = true
			e.availability()
		}
	})
	e.customPanel = container.NewVBox(e.customSelect, e.editEffect, heading("Al detectar la aplicación · 2.4 GHz", 13, muted), e.wirelessPlayback, wrappedLabel("Las bandas convierten el brillo en 21 columnas animadas. Por cable se reproduce el RGB original por tecla."))
	capture := widget.NewButton("Usar iluminación aplicada", func() {
		var last savedLighting
		if err := loadLocal(lightingFile, &last); err != nil {
			e.status.SetText(err.Error())
			return
		}
		switch {
		case last.Effect != nil:
			e.p.Kind = profileNative
			e.p.Native = *last.Effect
		case last.PerKey != nil:
			e.p.Kind = profileStatic
			e.p.Static = *last.PerKey
		default:
			e.p.Kind = profileNative
			e.p.Native = s.effectConfig()
		}
		e.dirty = true
		e.refresh()
	})
	backgroundCheck, backgroundStatus := s.backgroundInputControls()
	lighting := panel("Iluminación del perfil", e.kind, capture, e.nativePanel, e.staticPanel, e.customPanel, backgroundCheck, backgroundStatus)
	e.bindingsInfo = wrappedLabel("")
	e.keySelect = widget.NewSelect(s.remappableKeys(), nil)
	e.keySelect.PlaceHolder = "Tecla"
	e.layerSelect = widget.NewSelect([]string{"Normal", "Con Fn"}, nil)
	e.layerSelect.SetSelectedIndex(0)
	e.macroSelect = widget.NewSelect(nil, nil)
	e.macroSelect.PlaceHolder = "Macro del perfil"
	e.target = widget.NewEntry()
	e.target.SetPlaceHolder("Acción (p. ej. combo:ctrl+c)")
	e.macroSelect.OnChanged = func(string) {
		if !e.updating && e.macroSelect.SelectedIndex() >= 0 {
			e.target.SetText(fmt.Sprintf("macro:%d", e.macroSelect.SelectedIndex()))
		}
	}
	captureKeys := widget.NewButton("Capturar teclas y macros", func() {
		var remaps savedRemaps
		var macros savedMacros
		if err := loadLocal(remapFile, &remaps); err != nil {
			e.status.SetText(err.Error())
			return
		}
		if err := loadLocal(macroFile, &macros); err != nil {
			e.status.SetText(err.Error())
			return
		}
		e.p.Bindings, e.p.Macros = remaps, macros
		e.dirty = true
		e.refreshBindings()
	})
	loadMacros := widget.NewButton("Añadir macros guardadas", func() {
		var current savedMacros
		if err := loadLocal(macroFile, &current); err != nil {
			e.status.SetText(err.Error())
			return
		}
		for _, m := range current.Macros {
			found := false
			for _, old := range e.p.Macros.Macros {
				if reflect.DeepEqual(old, m) {
					found = true
					break
				}
			}
			if !found {
				e.p.Macros.Macros = append(e.p.Macros.Macros, m)
			}
		}
		e.dirty = true
		e.refreshBindings()
	})
	addBinding := widget.NewButton("Añadir asignación", func() {
		index := aula.KeyNameToIndex[e.keySelect.Selected]
		target := strings.TrimSpace(e.target.Text)
		if index == 0 || target == "" {
			e.status.SetText("Selecciona una tecla y una acción.")
			return
		}
		if _, err := aula.ParseRemapTarget(index, target); err != nil {
			e.status.SetText(err.Error())
			return
		}
		if ref, ok := strings.CutPrefix(strings.ToLower(target), "macro:"); ok {
			slot, _, _ := strings.Cut(ref, ":")
			n, _ := strconv.Atoi(slot)
			if n < 0 || n >= len(e.p.Macros.Macros) {
				e.status.SetText("Selecciona una macro de la biblioteca del perfil.")
				return
			}
		}
		e.p.Bindings.layer(e.layerSelect.SelectedIndex() == 1)[strconv.Itoa(int(index))] = target
		e.dirty = true
		e.refreshBindings()
	})
	e.bindingSelect = widget.NewSelect(nil, nil)
	e.bindingSelect.PlaceHolder = "Asignaciones guardadas"
	removeBinding := widget.NewButton("Quitar", func() {
		if i := e.bindingSelect.SelectedIndex(); i >= 0 && i < len(e.bindingRows) {
			row := e.bindingRows[i]
			delete(e.p.Bindings.layer(row.fn), row.index)
			e.dirty = true
			e.refreshBindings()
		}
	})
	e.applyBindings = widget.NewButton("Aplicar teclas del perfil…", func() {
		if !s.hasConfigTransport() || s.busy {
			return
		}
		p := e.p.clone()
		dialog.ShowConfirm("Aplicar asignaciones", "Se aplicarán las asignaciones del perfil y se restaurarán las demás teclas registradas por la app. Por USB se añadirán a la biblioteca las macros del perfil que falten, conservando las existentes.", func(ok bool) {
			if ok && s.hasConfigTransport() {
				s.runOperation("Aplicando asignaciones del perfil…", func(connection string) (string, error) { return s.applyProfileBindings(p, connection) })
			}
		}, s.window)
	})
	bindings := panel("Teclas y macros", e.bindingsInfo, captureKeys, loadMacros, container.NewGridWithColumns(2, e.keySelect, e.layerSelect), e.macroSelect, e.target, addBinding, container.NewBorder(nil, nil, nil, removeBinding, e.bindingSelect), e.applyBindings, wrappedLabel("Aplica las asignaciones por USB o 2.4 GHz. La iluminación del perfil se activa de forma independiente."))
	e.activate = widget.NewButtonWithIcon("Activar iluminación", theme.MediaPlayIcon(), func() { s.activateProfile(e.p) })
	e.activate.Importance = widget.HighImportance
	e.staticFrame = widget.NewButton("Aplicar fotograma estático", func() {
		if e.p.Kind == profileCustom && e.p.Custom != nil {
			s.applyCustomFrame(e.latestCustom)
		}
	})
	e.stop = widget.NewButtonWithIcon("Detener efecto", theme.MediaStopIcon(), s.stopCustomManually)
	preview := card(container.NewBorder(heading("Vista previa", 17, foreground), e.status, nil, nil, e.board), 0)
	identity := panel("Perfil", widget.NewForm(widget.NewFormItem("Nombre", e.name), widget.NewFormItem("Aplicación / juego", e.app)))
	editTabs := container.NewAppTabs(container.NewTabItem("Luz", container.NewVScroll(lighting)), container.NewTabItem("Teclas y macros", container.NewVScroll(bindings)), container.NewTabItem("Detección", container.NewVScroll(detection)))
	forms := container.NewBorder(identity, nil, nil, nil, editTabs)
	workspace := container.NewBorder(nil, container.NewGridWithColumns(3, e.activate, e.staticFrame, e.stop), nil, card(forms, 320), preview)
	if len(e.library.Profiles) > 0 {
		e.selected = 0
		e.p = e.library.Profiles[0].clone()
	}
	s.automatic.notify = func() { e.refreshDetectionStatus() }
	s.refreshProfiles = func() {
		e.reloadEffects()
		e.refreshBindings()
		e.refreshLighting()
		e.refreshAutoControls()
		e.refreshDetectionStatus()
	}
	s.createEffectProfile = func(doc effects.Composition) {
		p := newProfile(doc.Name)
		p.Kind = profileCustom
		p.Custom = &doc
		e.switchProfile(-1, p)
	}
	s.pollProfiles = func(now time.Time) {
		if !s.profilesTab {
			return
		}
		e.draw(now)
	}
	s.availability = append(s.availability, func() { e.availability() })
	e.reloadEffects()
	e.refresh()
	return container.NewBorder(nil, nil, left, nil, workspace)
}

func (e *profileEditor) selectProfile(index int) { e.switchProfile(index, e.library.Profiles[index]) }
func (e *profileEditor) switchProfile(index int, p savedProfile) {
	load := func() {
		e.selected = index
		e.p = p.clone()
		e.dirty = index < 0 && p.Custom != nil
		e.started = time.Now()
		e.refresh()
	}
	if e.dirty {
		dialog.ShowConfirm("Cambiar perfil", "Hay cambios sin guardar. ¿Abrir otro perfil?", func(ok bool) {
			if ok {
				load()
			} else {
				e.refreshList()
			}
		}, e.s.window)
	} else {
		load()
	}
}
func (e *profileEditor) refreshList() {
	e.updating = true
	e.list.UnselectAll()
	e.list.Refresh()
	if len(e.library.Profiles) == 0 {
		e.count.SetText("Sin perfiles guardados")
	} else {
		e.count.SetText(fmt.Sprintf("%d guardados", len(e.library.Profiles)))
	}
	if e.selected >= 0 {
		e.list.Select(e.selected)
	}
	e.updating = false
}
func (e *profileEditor) refresh() {
	e.updating = true
	e.name.SetText(e.p.Name)
	e.app.SetText(e.p.Application)
	e.appID.SetText(e.p.AppID)
	e.windowTitle.SetText(e.p.WindowTitle)
	e.profileAuto.SetChecked(e.p.AutoEnabled)
	e.kind.SetSelected(e.p.Kind)
	if e.p.Native.Mode >= 0 && int(e.p.Native.Mode) < len(effectNames) {
		e.nativeMode.SetSelectedIndex(int(e.p.Native.Mode))
	}
	e.bright.SetValue(float64(e.p.Native.Brightness))
	e.speed.SetValue(float64(e.p.Native.Speed))
	e.multicolor.SetChecked(e.p.Native.Colorful)
	e.reverse.SetChecked(e.p.Native.Direction == 1)
	e.color.SetText(fmt.Sprintf("#%02X%02X%02X", e.p.Native.R, e.p.Native.G, e.p.Native.B))
	e.updating = false
	e.refreshList()
	e.refreshLighting()
	e.refreshAutoControls()
	e.refreshDetectionStatus()
	e.refreshBindings()
	if e.loadErr != nil {
		e.status.SetText(e.loadErr.Error())
	}
}
func (e *profileEditor) reloadEffects() {
	var library effectsLibrary
	if err := loadLocal(effectsFile, &library); err != nil {
		e.status.SetText(err.Error())
		return
	}
	e.effects = library
	names := make([]string, len(library.Effects))
	for i, doc := range library.Effects {
		names[i] = doc.Name
	}
	e.updating = true
	e.customSelect.SetOptions(names)
	e.updating = false
}
func (e *profileEditor) refreshLighting() {
	visible(e.nativePanel, e.p.Kind == profileNative)
	visible(e.staticPanel, e.p.Kind == profileStatic)
	visible(e.customPanel, e.p.Kind == profileCustom)
	e.staticInfo.SetText(fmt.Sprintf("%d teclas guardadas · brillo %d", len(e.p.Static.Keys), e.p.Static.Brightness))
	e.updating = true
	e.wirelessPlayback.SetSelectedIndex(int(e.p.BandPalette))
	e.customSelect.ClearSelected()
	if e.p.Custom != nil {
		e.customSelect.SetSelected(e.p.Custom.Name)
		if e.customSelect.Selected == "" {
			e.customSelect.PlaceHolder = "Copia del efecto: " + e.p.Custom.Name
		}
	}
	e.updating = false
	e.availability()
	e.draw(time.Now())
}
func (e *profileEditor) refreshBindings() {
	e.updating = true
	names := make([]string, len(e.p.Macros.Macros))
	for i, m := range e.p.Macros.Macros {
		names[i] = fmt.Sprintf("%02d · %s", i+1, m.Name)
	}
	e.macroSelect.SetOptions(names)
	e.macroSelect.ClearSelected()
	e.bindingRows = nil
	for _, fn := range []bool{false, true} {
		for index, target := range e.p.Bindings.layer(fn) {
			e.bindingRows = append(e.bindingRows, profileBinding{index, fn, target})
		}
	}
	sort.Slice(e.bindingRows, func(i, j int) bool {
		a, b := e.bindingRows[i], e.bindingRows[j]
		if a.fn != b.fn {
			return !a.fn
		}
		return a.index < b.index
	})
	labels := make([]string, len(e.bindingRows))
	for i, row := range e.bindingRows {
		index, _ := strconv.Atoi(row.index)
		name := row.index
		for _, k := range e.board.keys {
			if int(k.LightIndex) == index {
				name = keyLegend(k)
				break
			}
		}
		if row.fn {
			name = "Fn + " + name
		}
		target := describeBinding(row.target)
		if ref, ok := strings.CutPrefix(strings.ToLower(row.target), "macro:"); ok {
			slot, _, _ := strings.Cut(ref, ":")
			n, err := strconv.Atoi(slot)
			if err == nil && n >= 0 && n < len(e.p.Macros.Macros) {
				target = e.p.Macros.Macros[n].Name
			}
		}
		labels[i] = name + " → " + target
	}
	e.bindingSelect.SetOptions(labels)
	e.bindingSelect.ClearSelected()
	e.bindingsInfo.SetText(fmt.Sprintf("%d asignaciones · %d macros disponibles", len(labels), len(names)))
	e.updating = false
	e.availability()
}
func (e *profileEditor) availability() {
	if e.activate == nil {
		return
	}
	s := e.s
	customAnimated := e.p.Kind == profileCustom && e.p.Custom != nil && e.p.Custom.Animated()
	visible(e.activate, s.active != bluetooth)
	setActionEnabled(e.activate, !s.busy && s.hasConfigTransport())
	if customAnimated && s.active == receiver {
		e.activate.SetText("Reproducir · 2.4 GHz")
	} else {
		e.activate.SetText("Activar iluminación")
	}
	visible(e.staticFrame, customAnimated && s.active == receiver)
	setActionEnabled(e.staticFrame, !s.busy && s.active == receiver && customAnimated)
	visible(e.stop, s.hasConfigTransport() && s.custom != nil)
	setActionEnabled(e.stop, s.custom != nil)
	visible(e.applyBindings, s.active != bluetooth)
	setActionEnabled(e.applyBindings, !s.busy && s.hasConfigTransport())
	setActionEnabled(e.editEffect, e.p.Kind == profileCustom && e.p.Custom != nil && e.loadErr == nil)
	if customAnimated && s.active == receiver && s.custom == nil {
		e.status.SetText("2.4 GHz · reproducción automática al guardar: " + e.wirelessPlayback.Selected)
	}
}
func (e *profileEditor) draw(now time.Time) {
	if e.s.custom == nil && (strings.HasPrefix(e.status.Text, "En directo") || strings.HasPrefix(e.status.Text, "Vista estimada de bandas")) {
		e.status.SetText("Vista previa del perfil.")
	}
	var frame keyColors
	switch e.p.Kind {
	case profileNative:
		frame = effectPreview(e.board.keys, e.p.Native, now.Sub(e.started).Seconds(), keylayout.Key{}, 0)
	case profileStatic:
		for _, key := range e.board.keys {
			if value, ok := e.p.Static.Keys[strconv.Itoa(int(key.LightIndex))]; ok {
				if c, err := parsePaint(value); err == nil {
					frame[key.LightIndex] = dim(c, float64(e.p.Static.Brightness)/5)
				}
			}
		}
	case profileCustom:
		if e.p.Custom != nil {
			e.latestCustom = effects.Render(*e.p.Custom, e.board.keys, now.Sub(e.started).Seconds(), nil)
			if session := e.s.custom; session != nil && (session.origin == "profile" || session.origin == autoProfileOrigin && session.composition.Name == e.p.Custom.Name) {
				e.latestCustom = session.frame
				label := "En directo"
				if session.bandPalette != 0 {
					label = "Vista estimada de bandas"
				}
				e.status.SetText(fmt.Sprintf("%s · %d fotogramas confirmados", label, session.acked.Load()))
			}
			frame = visualFrame(e.latestCustom)
		}
	}
	e.board.setColors(frame)
}
func (e *profileEditor) saveProfile() {
	if e.loadErr != nil {
		e.status.SetText(e.loadErr.Error())
		return
	}
	if err := e.s.validateProfile(e.p); err != nil {
		e.status.SetText(err.Error())
		return
	}
	if e.p.AutoEnabled && normalizedAppID(e.p.AppID) == "" {
		e.status.SetText("Elige una aplicación o escribe su ID para activar la detección.")
		return
	}
	library := e.library
	library.Profiles = slices.Clone(e.library.Profiles)
	for i, p := range library.Profiles {
		if i != e.selected && p.AutoEnabled && e.p.AutoEnabled && normalizedAppID(p.AppID) == normalizedAppID(e.p.AppID) && strings.EqualFold(strings.TrimSpace(p.WindowTitle), strings.TrimSpace(e.p.WindowTitle)) {
			e.status.SetText("Ya existe un perfil automático para esa aplicación y título.")
			return
		}
		if i != e.selected && strings.EqualFold(p.Name, e.p.Name) {
			e.status.SetText("Ya existe un perfil con ese nombre.")
			return
		}
	}
	if e.selected >= 0 {
		if library.DefaultProfile == library.Profiles[e.selected].Name {
			library.DefaultProfile = e.p.Name
		}
		library.Profiles[e.selected] = e.p.clone()
	} else {
		library.Profiles = append(library.Profiles, e.p.clone())
	}
	if err := saveLocal(profilesFile, library); err != nil {
		e.status.SetText(err.Error())
		return
	}
	if e.selected < 0 {
		e.selected = len(library.Profiles) - 1
	}
	e.library = library
	e.s.automatic.setLibrary(library)
	e.refreshAutoControls()
	e.refreshDetectionStatus()
	e.dirty = false
	e.refreshList()
	e.status.SetText("Perfil guardado.")
}
