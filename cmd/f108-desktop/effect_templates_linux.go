package main

import (
	"image/color"
	"slices"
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

type effectTemplate struct {
	name, description     string
	kind                  effects.Kind
	primary, secondary    effects.RGB
	speed, width, density float64
	direction             string
}

var effectTemplates = []effectTemplate{
	{"Aurora boreal", "Ambiente · bandas luminosas que se cruzan", effects.Aurora, effects.RGB{18, 110, 153}, effects.RGB{97, 55, 166}, .25, 0, 0, "right"},
	{"Halo interactivo", "Interactivo · luz difusa alrededor de tus pulsaciones", effects.Halo, effects.RGB{60, 175, 220}, effects.RGB{22, 38, 125}, .25, .45, 0, "right"},
	{"WASD animado", "Juego · movimiento solo en WASD sobre un fondo tenue", effects.Wave, effects.RGB{32, 155, 224}, effects.RGB{127, 72, 213}, .25, 0, 0, "right"},
	{"Visor turquesa", "Barrido · banda curva de luz con fondo profundo", effects.Sweep, effects.RGB{45, 220, 202}, effects.RGB{7, 28, 49}, .27, .42, 0, "right"},
	{"Prisma espectral", "Espectro · todos los matices cruzan el teclado", effects.Spectrum, effects.RGB{}, effects.RGB{}, .20, 0, 1.1, "diagonal"},
	{"Espiral galáctica", "Espectro · hélice giratoria con color progresivo", effects.Spiral, effects.RGB{}, effects.RGB{}, .17, 0, 1.5, "right"},
	{"Lluvia de neón", "Ambiente · gotas cian descendentes a diferentes alturas", effects.Rain, effects.RGB{44, 202, 216}, effects.RGB{12, 28, 62}, .30, .36, 1.4, "down"},
	{"Pulso de ámbar", "Ambiente · respiración cálida y gradual", effects.Breathe, effects.RGB{240, 148, 47}, effects.RGB{42, 15, 15}, .16, 0, 0, "right"},
	{"Cristal en movimiento", "Degradado · hielo y azul desplazándose suavemente", effects.GradientScroll, effects.RGB{35, 94, 194}, effects.RGB{146, 230, 246}, .18, 0, .8, "left"},
	{"Anillos oceánicos", "Radial · ondas profundas que nacen del centro", effects.Ripple, effects.RGB{41, 172, 228}, effects.RGB{8, 24, 54}, .24, .48, 1.2, "right"},
	{"Olas al teclear", "Interactivo · anillos que se expanden desde cada tecla", effects.ReactiveRipple, effects.RGB{74, 215, 247}, effects.RGB{93, 55, 185}, .40, .42, 0, "right"},
	{"Tecla iluminada", "Interactivo · cada tecla cambia y se desvanece", effects.Reactive, effects.RGB{250, 180, 70}, effects.RGB{112, 65, 34}, .25, .35, 0, "right"},
	{"Cometa índigo", "Interactivo · tus pulsaciones dejan una estela violeta", effects.Trail, effects.RGB{168, 125, 253}, effects.RGB{42, 145, 224}, .34, .5, 0, "right"},
	{"Cobre y violeta", "Ambiente · alternancia cromática de transición lenta", effects.ColorShift, effects.RGB{204, 117, 62}, effects.RGB{125, 71, 185}, .12, 0, 0, "right"},
	{"Marea esmeralda", "Ambiente · ola diagonal verde y azul", effects.Wave, effects.RGB{13, 53, 94}, effects.RGB{32, 187, 134}, .20, .6, 1.3, "diagonal"},
	{"Nebulosa rosa", "Ambiente · nubes púrpuras y magenta apagado", effects.Aurora, effects.RGB{70, 44, 137}, effects.RGB{221, 106, 155}, .19, 0, 0, "left"},
	{"Brasas de cobre", "Ambiente · llama cálida que ondula de abajo hacia arriba", effects.Fire, effects.RGB{240, 113, 34}, effects.RGB{45, 8, 28}, .17, 0, 1.2, "up"},
	{"Costa de medianoche", "Ambiente · mareas profundas con crestas aqua", effects.Ocean, effects.RGB{78, 218, 199}, effects.RGB{6, 20, 74}, .15, 0, 1.2, "diagonal"},
	{"Cielo estrellado", "Ambiente · luces individuales con brillo gradual", effects.Stars, effects.RGB{167, 204, 245}, effects.RGB{8, 12, 36}, .13, 0, 1.1, "right"},
	{"Cometa solar", "Barrido · haz dorado que viaja de ida y vuelta", effects.Comet, effects.RGB{255, 182, 67}, effects.RGB{40, 13, 31}, .18, .36, 0, "right"},
	{"Vórtice violeta", "Radial · bandas que giran alrededor del centro", effects.Vortex, effects.RGB{185, 116, 244}, effects.RGB{20, 37, 90}, .16, 0, 1.5, "right"},
	{"Interferencia cristalina", "Ambiente · dos ondas cruzadas sobre toda la distribución", effects.CrossWave, effects.RGB{111, 237, 236}, effects.RGB{30, 49, 101}, .17, .55, 0, "diagonal"},
	{"Niebla polar", "Ambiente · nubes de luz pastel en movimiento lento", effects.Mist, effects.RGB{132, 185, 232}, effects.RGB{77, 49, 140}, .12, 0, 1.3, "right"},
	{"Órbita lunar", "Radial · círculo de luz que recorre la superficie", effects.Orbit, effects.RGB{177, 224, 255}, effects.RGB{10, 16, 54}, .15, .36, 0, "right"},
	{"Cyberpunk nocturno", "Composición · aurora violeta y estelas cian sin fondo", effects.Comet, effects.RGB{51, 235, 218}, effects.RGB{}, .19, .32, 0, "right"},
	{"Arena táctica", "Juego · fondo oceánico con WASD fijas y onda reactiva", effects.ReactiveRipple, effects.RGB{104, 229, 255}, effects.RGB{53, 88, 192}, .32, .45, 0, "right"},
	{"Jardín bioluminiscente", "Composición · niebla verde y destellos suaves transparentes", effects.Stars, effects.RGB{194, 250, 133}, effects.RGB{}, .13, 0, 1.4, "right"},
	{"Observatorio", "Composición · órbita azul sobre un fondo estrellado", effects.Orbit, effects.RGB{139, 211, 255}, effects.RGB{}, .14, .33, 0, "right"},
	{"Aurora arcoíris", "Multicolor · aurora de espectro completo", effects.Aurora, effects.RGB{}, effects.RGB{12, 16, 48}, .19, 0, 0, "diagonal"},
	{"Lluvia prisma", "Multicolor · gotas de distintos tonos", effects.Rain, effects.RGB{}, effects.RGB{9, 15, 33}, .24, .38, 1.4, "down"},
	{"Constelación cromática", "Multicolor · estrellas con respiración suave", effects.Stars, effects.RGB{}, effects.RGB{9, 12, 30}, .14, 0, 1, "right"},
	{"Cometa arcoíris", "Multicolor · barrido oscilante de espectro completo", effects.Comet, effects.RGB{}, effects.RGB{13, 14, 38}, .18, .4, 0, "right"},
	{"Halo prismático", "Interactivo · halos de colores alrededor de cada pulsación", effects.Halo, effects.RGB{}, effects.RGB{65, 85, 160}, .25, .48, 0, "right"},
	{"Fortnite · zonas de juego", "Juego · movimiento suave multicolor, WASD y zonas de acción", effects.Aurora, effects.RGB{}, effects.RGB{}, .16, 0, 0, "diagonal"},
}

func effectPreset(name string, keys []keylayout.Key) effects.Composition {
	if name == "Fortnite · zonas de juego" {
		return fortniteComposition(keys)
	}
	doc := effects.New(name)
	for _, template := range effectTemplates {
		if template.name != name {
			continue
		}
		layer := effects.NewLayer(template.kind)
		layer.Name = template.kind.Label()
		layer.Primary, layer.Secondary = template.primary, template.secondary
		layer.Speed, layer.Width, layer.Density, layer.Direction = template.speed, template.width, template.density, template.direction
		if slices.Contains([]string{"Aurora arcoíris", "Lluvia prisma", "Constelación cromática", "Cometa arcoíris", "Halo prismático"}, name) {
			layer.ColorMode = effects.ColorRainbow
		}
		switch name {
		case "Cyberpunk nocturno", "Jardín bioluminiscente", "Observatorio", "Arena táctica":
			base := effects.NewLayer(effects.Aurora)
			base.Name = "Ambiente"
			base.Speed = .13
			base.Primary, base.Secondary = effects.RGB{51, 21, 100}, effects.RGB{15, 30, 66}
			if name == "Jardín bioluminiscente" {
				base.Kind = effects.Mist
				base.Primary, base.Secondary = effects.RGB{14, 81, 69}, effects.RGB{11, 33, 45}
			}
			if name == "Observatorio" {
				base.Kind = effects.Stars
				base.Primary, base.Secondary = effects.RGB{89, 97, 154}, effects.RGB{9, 12, 35}
			}
			if name == "Arena táctica" {
				base.Kind = effects.Ocean
				base.Primary, base.Secondary = effects.RGB{10, 75, 105}, effects.RGB{8, 22, 46}
			}
			layer.NoBackground = true
			layer.Blend = "screen"
			doc.Layers = []effects.Layer{base, layer}
			if name == "Arena táctica" {
				accent := effects.NewLayer(effects.Solid)
				accent.Name, accent.Primary, accent.All = "WASD", effects.RGB{92, 207, 139}, false
				for _, key := range keys {
					if regionContains("WASD", key) {
						accent.Keys = append(accent.Keys, key.LightIndex)
					}
				}
				doc.Layers = []effects.Layer{base, accent, layer}
			}
			return doc
		}
		if template.kind.Reactive() || name == "WASD animado" {
			base := effects.NewLayer(effects.Solid)
			base.Name = "Fondo"
			base.Primary = effects.RGB{10, 18, 37}
			if template.kind.Reactive() {
				layer.Blend = "add"
			} else {
				layer.All = false
				layer.Name = "Movimiento WASD"
				for _, key := range keys {
					if regionContains("WASD", key) {
						layer.Keys = append(layer.Keys, key.LightIndex)
					}
				}
			}
			doc.Layers = []effects.Layer{base, layer}
		} else {
			doc.Layers = []effects.Layer{layer}
		}
		return doc
	}
	return doc
}

func fortniteComposition(keys []keylayout.Key) effects.Composition {
	doc := effects.New("Fortnite · zonas de juego")
	base := effects.NewLayer(effects.Aurora)
	base.Name = "Ambiente cromático"
	base.ColorMode = effects.ColorPalette
	base.Palette = []effects.RGB{{100, 55, 190}, {30, 135, 205}, {203, 63, 170}, {65, 180, 187}}
	base.Secondary = effects.RGB{9, 13, 30}
	base.Speed = .15
	base.Opacity = .45
	zone := func(name string, ids []string, rgb effects.RGB) effects.Layer {
		l := effects.NewLayer(effects.Solid)
		l.Name, l.Primary, l.All = name, rgb, false
		for _, key := range keys {
			if slices.Contains(ids, key.ID) {
				l.Keys = append(l.Keys, key.LightIndex)
			}
		}
		return l
	}
	doc.Layers = []effects.Layer{base, zone("Movimiento", []string{"W", "A", "S", "D", "SPACE", "LSHIFT"}, effects.RGB{31, 222, 194}), zone("Interacción y construcción", []string{"Q", "E", "R", "F", "G", "Z", "X", "C", "V", "LCTRL"}, effects.RGB{217, 91, 235}), zone("Inventario", []string{"1", "2", "3", "4", "5", "6"}, effects.RGB{252, 182, 66})}
	return doc
}

// The gaming profile keeps the optional ambient layer disabled so only the
// manually selected game keys are illuminated. The library template remains animated.
func fortniteProfileComposition(keys []keylayout.Key) effects.Composition {
	doc := fortniteComposition(keys)
	doc.Layers[0].Visible = false
	return doc
}

func (e *customEditor) showEffectLibrary() {
	type entry struct {
		name, description string
		doc               effects.Composition
	}
	var entries []entry
	for _, template := range effectTemplates {
		entries = append(entries, entry{template.name, template.description, effectPreset(template.name, e.board.keys)})
	}
	for _, doc := range e.library.Effects {
		entries = append(entries, entry{doc.Name, "Proyecto guardado", doc.Clone()})
	}
	var filtered []int
	selected := -1
	var doc effects.Composition
	var current effects.Frame
	preview := newKeyboardPreview(e.board.keys, nil)
	preview.minWidth = 400
	name := heading("Biblioteca de efectos", 19, foreground)
	description := wrappedLabel("Selecciona un efecto para explorar su movimiento.")
	search := widget.NewEntry()
	search.SetPlaceHolder("Buscar por nombre o tipo")
	colors := widget.NewSelect([]string{"Paleta del efecto", "Arcoíris", "Paleta multicolor"}, nil)
	colors.SetSelectedIndex(0)
	var list *widget.List
	var picker *dialog.CustomDialog
	start := time.Now()
	prepare := func() {
		if selected < 0 {
			return
		}
		doc = entries[selected].doc.Clone()
		for i := range doc.Layers {
			l := &doc.Layers[i]
			if !l.Kind.Motion() {
				continue
			}
			switch colors.Selected {
			case "Arcoíris":
				l.ColorMode = effects.ColorRainbow
			case "Paleta multicolor":
				l.ColorMode = effects.ColorPalette
				l.Palette = defaultMulticolorPalette()
			}
		}
		start = time.Now()
		current = effects.Render(doc, e.board.keys, 0, nil)
		preview.setColors(visualFrame(current))
	}
	colors.OnChanged = func(string) { prepare() }
	use := widget.NewButton("Abrir en Crear", func() {
		if selected >= 0 {
			picker.Hide()
			e.studio.showCreator()
			e.replace(doc.Clone())
		}
	})
	apply := widget.NewButton("Guardar fotograma en el Aula", func() {
		s := e.studio
		if selected < 0 || s.busy || !s.hasConfigTransport() {
			return
		}
		picker.Hide()

		if s.active == receiver && s.lightingTab {
			s.draft = make(map[uint8]color.NRGBA, len(e.board.keys))
			for _, k := range e.board.keys {
				s.draft[k.LightIndex] = toNRGBA(current[k.LightIndex])
			}
			s.draftBrightness = 5
			s.draftEdited = true
			s.selectEditor(true)
		}
		s.applyCustomFrame(current)
	})
	palette := widget.NewSelect(music.ForegroundNames(), nil)
	palette.SetSelectedIndex(1)
	paletteRow := widget.NewForm(widget.NewFormItem("Paleta de bandas", palette))
	playbackInfo := wrappedLabel("")
	native := widget.NewCheck("Usar animación del teclado", nil)
	modes := []string{"Automático según la plantilla"}
	modes = append(modes, effectNames[aula.ModeSingleOn:]...)
	nativeSelect := widget.NewSelect(modes, nil)
	nativeSelect.SetSelectedIndex(0)
	nativeConfig := func() (aula.LightingConfig, bool) {
		suggested, supported := receiverAlternative(doc)
		if !supported {
			return aula.LightingConfig{}, false
		}
		if i := nativeSelect.SelectedIndex(); i > 0 {
			cfg := aula.DefaultLightingConfig()
			cfg.Mode = aula.ModeSingleOn + aula.LightingMode(i-1)
			return cfg, true
		}
		return suggested, true
	}
	play := widget.NewButtonWithIcon("Reproducir en el Aula", theme.MediaPlayIcon(), func() {
		s := e.studio
		if selected < 0 || !doc.Animated() || !s.hasConfigTransport() || s.busy {
			return
		}
		if cfg, ok := nativeConfig(); ok && native.Checked {
			picker.Hide()
			s.playReceiverAlternative(cfg)
			return
		}
		var bands byte
		if s.active == receiver {
			bands = byte(palette.SelectedIndex() + 1)
		}
		picker.Hide()
		s.startCustomPlayback(doc.Clone(), "library", bands)
	})
	play.Importance = widget.HighImportance
	use.Disable()
	apply.Disable()
	updateActions := func() {
		s := e.studio
		animated := selected >= 0 && doc.Animated()
		enabled := selected >= 0 && s.hasConfigTransport() && !s.busy
		setActionEnabled(use, selected >= 0)
		setActionEnabled(apply, enabled)
		setActionEnabled(play, enabled && animated)
		visible(play, animated && s.hasConfigTransport())
		cfg, canAdapt := nativeConfig()
		showNative := animated && s.hasConfigTransport() && canAdapt && native.Checked
		visible(apply, s.active != bluetooth && !showNative)
		visible(native, animated && s.hasConfigTransport() && canAdapt)
		visible(nativeSelect, showNative)
		if selected >= 0 {
			title, detail := entries[selected].name, entries[selected].description
			if showNative {
				title = effectNames[cfg.Mode]
				detail = "Versión del teclado para «" + entries[selected].name + "» · ocupa todo el teclado."
			}
			if name.Text != title {
				name.Text = title
				name.Refresh()
			}
			if description.Text != detail {
				description.SetText(detail)
			}
		}
		visible(paletteRow, animated && s.active == receiver && !showNative)
		importance := widget.HighImportance
		info := "Este efecto es estático. Puedes guardar los colores de cada tecla."
		buttonText := "Reproducir en el Aula"
		switch {
		case !s.hasConfigTransport():
			info = "Conecta el cable o el receptor para enviar la iluminación."
		case animated:
			importance = widget.MediumImportance
			info = "USB · RGB animado por tecla. Mantén Studio abierto o en la bandeja durante la reproducción."
			if showNative {
				buttonText = "Guardar efecto en el Aula"
				info = "El Aula conserva el efecto al cerrar Studio. Sustituye la iluminación activa. Las capas y zonas se guardan en tu proyecto."
				switch cfg.Mode {
				case aula.ModeOutward:
					info = "Modo 9 · del centro a los lados. Se conserva al apagar y encender en 2.4 GHz. Sustituye el efecto activo."
				case aula.ModeExplode, aula.ModeLaunch, aula.ModeSingleOn, aula.ModeSingleOff, aula.ModeRipples:
					info = "La vista simula pulsaciones. El Aula reacciona al teclear incluso con Studio cerrado. Sustituye el efecto activo."
				}
			} else if s.active == receiver {
				buttonText = "Reproducir por bandas"
				info = "Vista estimada de 21 bandas. El RGB animado por tecla requiere cable."
			}
		}
		if apply.Importance != importance {
			apply.Importance = importance
			apply.Refresh()
		}
		if play.Text != buttonText {
			play.SetText(buttonText)
		}
		if playbackInfo.Text != info {
			playbackInfo.SetText(info)
		}
	}
	restartPreview := func() {
		start = time.Now()
		if e.libraryPreview != nil {
			e.libraryPreview(start)
		} else {
			updateActions()
		}
	}
	native.OnChanged = func(bool) { restartPreview() }
	nativeSelect.OnChanged = func(string) { restartPreview() }
	selectPreset := func(index int) {
		selected = index
		prepare()
		_, supported := receiverAlternative(doc)
		nativeSelect.SetSelectedIndex(0)
		native.SetChecked(supported && e.studio.active == receiver)
		restartPreview()
	}
	list = widget.NewList(func() int { return len(filtered) }, func() fyne.CanvasObject { return widget.NewLabel("") }, func(i widget.ListItemID, row fyne.CanvasObject) {
		if i < len(filtered) {
			row.(*widget.Label).SetText(entries[filtered[i]].name)
		}
	})
	list.OnSelected = func(index widget.ListItemID) {
		if index >= 0 && index < len(filtered) {
			selectPreset(filtered[index])
		}
	}
	search.OnChanged = func(q string) {
		filtered = nil
		q = strings.ToLower(strings.TrimSpace(q))
		for i, entry := range entries {
			if strings.Contains(strings.ToLower(entry.name+" "+entry.description), q) {
				filtered = append(filtered, i)
			}
		}
		list.UnselectAll()
		list.Refresh()
		selected = -1
		updateActions()
		if len(filtered) > 0 {
			list.Select(0)
		} else {
			name.Text = "Sin coincidencias"
			name.Refresh()
			preview.setColors(keyColors{})
			description.SetText("Prueba otra búsqueda.")
		}
	}
	search.OnChanged("")
	left := card(container.NewBorder(search, nil, nil, nil, list), 250)
	right := card(container.NewBorder(container.NewVBox(name, description, colors), container.NewVBox(native, nativeSelect, paletteRow, playbackInfo), nil, nil, preview), 0)
	picker = dialog.NewCustomWithoutButtons("Biblioteca de efectos", container.NewBorder(nil, nil, left, nil, right), e.studio.window)
	picker.SetButtons([]fyne.CanvasObject{widget.NewButton("Cerrar", picker.Hide), use, apply, play})
	e.libraryPreview = func(now time.Time) {
		updateActions()
		if selected < 0 {
			return
		}
		elapsed := max(0, now.Sub(start))
		seconds := elapsed.Seconds()
		if cfg, ok := nativeConfig(); e.studio.hasConfigTransport() && ok && native.Checked {
			tapped := e.board.keys[int(seconds/2)%len(e.board.keys)]
			preview.setColors(effectPreview(e.board.keys, cfg, seconds, tapped, elapsed%(2*time.Second)))
			return
		}
		presses := map[uint8]float64{}
		for i, key := range []uint8{aula.KeyW, aula.KeyD, aula.KeyEnter} {
			at := float64(int(seconds/6))*6 + float64(i)*1.4
			if seconds >= at {
				presses[key] = at
			}
		}
		current = effects.Render(doc, e.board.keys, seconds, presses)
		if e.studio.active == receiver && doc.Animated() {
			levels := music.BandLevels(e.board.keys, current.KeyColors(e.board.keys))
			var bands keyColors
			for _, key := range music.KeyFrame(e.board.keys, music.Config{Fore: palette.SelectedIndex() + 1, Back: 0, Bright: 100}, levels, now.Sub(start)) {
				bands[key.LightIndex] = color.NRGBA{R: key.R, G: key.G, B: key.B, A: 255}
			}
			preview.setColors(bands)
		} else {
			preview.setColors(visualFrame(current))
		}
	}
	picker.SetOnClosed(func() { e.libraryPreview = nil })
	e.libraryPreview(time.Now())
	picker.Resize(fyne.NewSize(950, 510))
	picker.Show()
}
