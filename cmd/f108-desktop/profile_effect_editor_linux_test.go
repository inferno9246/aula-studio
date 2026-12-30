package main

import (
	"context"
	"reflect"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/inferno9246/aula-studio/internal/effects"
	"github.com/inferno9246/aula-studio/internal/keylayout"
)

func TestEditProfileEffectSavesCopyAndKeepsAutomaticRules(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	doc := fortniteComposition(keys)
	profile := newProfile("Fortnite")
	profile.Kind = profileCustom
	profile.Custom = &doc
	profile.Application = "Fortnite"
	profile.AppID = "example-game"
	profile.WindowTitle = "Game"
	profile.AutoEnabled = true
	profile.BandPalette = 5
	profile.Bindings = savedRemaps{Normal: map[string]string{"116": "macro:0"}}
	profile.Macros = savedMacros{Macros: []savedMacro{{Name: "Ejemplo", Events: []string{"tap:w"}}}}
	library := profilesLibrary{Automatic: true, DefaultProfile: profile.Name, Profiles: []savedProfile{profile}}
	if err := saveLocal(profilesFile, library); err != nil {
		t.Fatal(err)
	}
	// A separately saved effect with the same name must not be overwritten.
	if err := saveLocal(effectsFile, effectsLibrary{Effects: []effects.Composition{doc}}); err != nil {
		t.Fatal(err)
	}
	app := test.NewApp()
	defer app.Quit()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := app.NewWindow("Profile effect")
	s := newLightingStudio(ctx, w, keys, recordedLighting{ctx: ctx})
	w.SetContent(s.content())
	w.Resize(fyne.NewSize(1280, 800))
	var tabs *container.AppTabs
	for _, o := range test.LaidOutObjects(w.Content()) {
		if v, ok := o.(*container.AppTabs); ok {
			tabs = v
			break
		}
	}
	if tabs == nil {
		t.Fatal("missing tabs")
	}
	findButton := func(name string) *widget.Button {
		t.Helper()
		for _, o := range test.LaidOutObjects(tabs.Selected().Content) {
			if b, ok := o.(*widget.Button); ok && b.Text == name && b.Visible() {
				return b
			}
		}
		t.Fatalf("missing %s", name)
		return nil
	}
	s.showProfiles()
	test.Tap(findButton("Editar efecto en Crear"))
	if tabs.Selected().Text != "Crear" {
		t.Fatal("profile edit did not open Create")
	}
	var visibility *widget.Check
	for _, o := range test.LaidOutObjects(tabs.Selected().Content) {
		if c, ok := o.(*widget.Check); ok && c.Text == "Capa visible" {
			visibility = c
			break
		}
	}
	if visibility == nil || !visibility.Checked {
		t.Fatal("ambient layer not selected")
	}
	visibility.SetChecked(false)
	test.Tap(findButton("Guardar en perfil"))
	if tabs.Selected().Text != "Perfiles" {
		t.Fatal("save did not return to profile")
	}
	var stored profilesLibrary
	if err := loadLocal(profilesFile, &stored); err != nil {
		t.Fatal(err)
	}
	if len(stored.Profiles) != 1 || !stored.Automatic || stored.DefaultProfile != profile.Name {
		t.Fatalf("changed automatic configuration: %+v", stored)
	}
	result := stored.Profiles[0]
	if result.BandPalette != 5 {
		t.Fatal("editing an effect lost the automatic receiver palette")
	}
	if result.Custom == nil || result.Custom.Layers[0].Visible || result.Custom.Animated() {
		t.Fatal("ambient layer was not disabled")
	}
	result.Custom = profile.Custom
	if !reflect.DeepEqual(result.clone(), profile.clone()) {
		t.Fatal("editing effect changed unrelated profile configuration")
	}
	var global effectsLibrary
	if err := loadLocal(effectsFile, &global); err != nil || len(global.Effects) != 1 || !global.Effects[0].Layers[0].Visible {
		t.Fatal("profile editing overwrote shared effect")
	}
}

func TestFortniteProfileIlluminatesOnlyGameKeys(t *testing.T) {
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	doc := fortniteProfileComposition(keys)
	frame := effects.Render(doc, keys, 0, nil)
	if doc.Animated() {
		t.Fatal("disabled ambient should permit a static profile")
	}
	for _, k := range keys {
		wanted := false
		for _, layer := range doc.Layers {
			if layer.Visible && layer.Contains(k.LightIndex) {
				wanted = true
				break
			}
		}
		if wanted == (frame[k.LightIndex] == (effects.RGB{})) {
			t.Fatalf("unexpected color on %s: %v", k.ID, frame[k.LightIndex])
		}
	}
}
