package main

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/inferno9246/aula-studio/internal/keylayout"
)

const automaticRestoreLabel = "Restaurar luz anterior"

func (e *profileEditor) refreshAutoControls() {
	if e.globalAuto == nil || e.defaultProfile == nil {
		return
	}
	old := e.updating
	e.updating = true
	defer func() { e.updating = old }()
	e.globalAuto.SetChecked(e.library.Automatic)
	options := []string{automaticRestoreLabel}
	for _, p := range e.library.Profiles {
		options = append(options, p.Name)
	}
	e.defaultProfile.SetOptions(options)
	if slices.Contains(options, e.library.DefaultProfile) {
		e.defaultProfile.SetSelected(e.library.DefaultProfile)
	} else {
		e.defaultProfile.SetSelected(automaticRestoreLabel)
	}
	if e.loadErr != nil {
		e.globalAuto.Disable()
		e.defaultProfile.Disable()
	}
}

func (e *profileEditor) refreshDetectionStatus() {
	if e.detectionStatus == nil {
		return
	}
	a := e.s.automatic
	status := a.status
	if !a.library.Automatic {
		status = "Detección automática desactivada"
	} else if status == "" {
		status = "Esperando datos de Niri"
	}
	if e.autoStatus.Text != status {
		e.autoStatus.SetText(status)
	}
	message := "Elige una aplicación para comprobar su detección."
	if !a.snapshot.available {
		message = "Detección no disponible. Se requiere el IPC de Niri."
	} else if e.p.AppID != "" {
		running := false
		matches := false
		for _, w := range a.snapshot.windows {
			if normalizedAppID(w.AppID) == normalizedAppID(e.p.AppID) {
				running = true
				test := e.p
				test.AutoEnabled = true
				if profileMatchesWindow(test, w) {
					matches = true
				}
			}
		}
		switch {
		case matches:
			message = "Detección disponible · ventana identificada"
		case running:
			message = "Aplicación detectada · el título aún no coincide"
		default:
			message = "Niri disponible · abre la aplicación para confirmar su ID"
		}
		if !e.p.AutoEnabled {
			message += " · perfil desactivado"
		}
	}
	if e.detectionStatus.Text != message {
		e.detectionStatus.SetText(message)
	}
}

func (e *profileEditor) chooseApplication() {
	search := widget.NewEntry()
	search.SetPlaceHolder("Buscar aplicación o identificador")
	installed := readDesktopApplications()
	var choices, filtered []applicationChoice
	selected := -1
	var picker *dialog.CustomDialog
	apply := widget.NewButton("Usar aplicación", func() {
		if selected < 0 || selected >= len(filtered) || filtered[selected].id == "" {
			return
		}
		choice := filtered[selected]
		e.appID.SetText(choice.id)
		if strings.TrimSpace(e.app.Text) == "" {
			e.app.SetText(choice.name)
		}
		picker.Hide()
	})
	apply.Importance = widget.HighImportance
	apply.Disable()
	list := widget.NewList(func() int { return len(filtered) }, func() fyne.CanvasObject { return container.NewVBox(widget.NewLabel(""), heading("", 12, muted)) }, func(i widget.ListItemID, row fyne.CanvasObject) {
		item := row.(*fyne.Container)
		choice := filtered[i]
		item.Objects[0].(*widget.Label).SetText(choice.name)
		label := item.Objects[1].(*canvas.Text)
		label.Text = choice.status + " · " + choice.id
		label.Refresh()
	})
	list.OnSelected = func(i widget.ListItemID) {
		selected = i
		setActionEnabled(apply, i >= 0 && i < len(filtered) && filtered[i].id != "")
	}
	filter := func(q string) {
		q = strings.ToLower(strings.TrimSpace(q))
		filtered = nil
		for _, choice := range choices {
			if strings.Contains(strings.ToLower(choice.name+" "+choice.id+" "+choice.status), q) {
				filtered = append(filtered, choice)
			}
		}
		selected = -1
		list.UnselectAll()
		list.Refresh()
		apply.Disable()
	}
	reload := func() { choices = applicationChoices(installed, e.s.automatic.snapshot); filter(search.Text) }
	search.OnChanged = filter
	reload()
	refresh := widget.NewButton("Actualizar lista", func() { installed = readDesktopApplications(); reload() })
	picker = dialog.NewCustomWithoutButtons("Aplicaciones · Niri", container.NewBorder(container.NewBorder(nil, nil, nil, refresh, search), wrappedLabel("Las ventanas en ejecución indican si el ID está confirmado. Los identificadores de aplicaciones instaladas se confirman al abrirlas."), nil, nil, list), e.s.window)
	picker.SetButtons([]fyne.CanvasObject{widget.NewButton("Cerrar", picker.Hide), apply})
	picker.Resize(fyne.NewSize(750, 520))
	picker.Show()
}

// Seed the requested gaming profile once. Existing user profiles and deletions
// are preserved; automatic activation remains a configurable opt-in.
func ensureFortniteProfile(keys []keylayout.Key) error {
	var library profilesLibrary
	if err := loadLocal(profilesFile, &library); err != nil {
		return err
	}
	if library.FortniteSeeded {
		return nil
	}
	library.FortniteSeeded = true
	for _, p := range library.Profiles {
		if strings.EqualFold(p.Name, "Fortnite") {
			return saveLocal(profilesFile, library)
		}
	}
	doc := fortniteProfileComposition(keys)
	p := newProfile("Fortnite")
	p.Application = "Fortnite"
	p.Kind = profileCustom
	p.Custom = &doc
	p.AppID = "FortniteClient-Win64-Shipping.exe"
	p.AutoEnabled = true
	library.Profiles = append(library.Profiles, p)
	return saveLocal(profilesFile, library)
}
