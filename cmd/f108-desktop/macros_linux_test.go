package main

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

func TestMacroLibraryShowsExistingMacroAndAssignment(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := saveLocal(macroFile, savedMacros{Macros: []savedMacro{{Name: "W capturada", Events: []string{"down:w", "up:w"}}}}); err != nil {
		t.Fatal(err)
	}
	if err := saveLocal(remapFile, savedRemaps{Normal: map[string]string{"116": "macro:0"}}); err != nil {
		t.Fatal(err)
	}
	app := test.NewApp()
	t.Cleanup(app.Quit)
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	window := app.NewWindow("Macros")
	studio := newLightingStudio(context.Background(), window, keys, recordedLighting{ctx: context.Background()})
	window.SetContent(studio.content())
	window.Resize(fyne.NewSize(1180, 690))
	for _, object := range test.LaidOutObjects(window.Content()) {
		if tabs, ok := object.(*container.AppTabs); ok {
			tabs.SelectIndex(5)
			break
		}
	}
	var library, assignment bool
	for _, object := range test.LaidOutObjects(window.Content()) {
		if label, ok := object.(*widget.Label); ok {
			library = library || strings.Contains(label.Text, "W capturada")
			assignment = assignment || strings.Contains(label.Text, "Asignación registrada · Insert")
		}
	}
	if !library || !assignment {
		t.Fatal("saved macro and its Insert assignment must be visible in the library")
	}
}

func TestImportWiredMacrosPreservesMatchingNames(t *testing.T) {
	local := savedMacros{Macros: []savedMacro{{Name: "W capturada", Events: []string{"tap:w"}}}}
	events, err := aula.ParseMacroEvents(local.Macros[0].Events)
	if err != nil {
		t.Fatal(err)
	}
	result, err := importWiredMacros([][]aula.MacroEvent{events, {aula.MacroKeyDown(0x45), aula.MacroKeyUp(0x45)}}, local)
	if err != nil || len(result.Macros) != 2 || result.Macros[0].Name != "W capturada" || result.Macros[1].Name != "Macro 02" || result.Macros[1].Events[0] != "down:f12" {
		t.Fatalf("unexpected imported macros: %+v, %v", result, err)
	}
}

type unassignMacroDevice struct {
	linuxKeyboard
	normal, fn []aula.KeyRemap
	writes     int
}

func (d *unassignMacroDevice) readWiredRemaps(fn bool) ([]aula.KeyRemap, error) {
	if fn {
		return d.fn, nil
	}
	return d.normal, nil
}
func (d *unassignMacroDevice) patchWiredRemaps(patch []aula.KeyRemap, fn bool) error {
	d.writes++
	if fn || len(patch) != 1 || patch[0] != (aula.KeyRemap{SourceIndex: aula.KeyInsert}) {
		return fmt.Errorf("unexpected reset: %v", patch)
	}
	d.normal = slices.DeleteFunc(d.normal, func(k aula.KeyRemap) bool { return k.SourceIndex == aula.KeyInsert })
	return nil
}
func TestUnlinkMacroVerifiesCurrentSlotAndPreservesOtherMappings(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	local := savedRemaps{Normal: map[string]string{"116": "macro:0", "37": "macro:1"}, FN: map[string]string{"116": "macro:0"}}
	if err := saveLocal(remapFile, local); err != nil {
		t.Fatal(err)
	}
	device := &unassignMacroDevice{normal: []aula.KeyRemap{{SourceIndex: aula.KeyInsert, Action: aula.RemapMacro}, {SourceIndex: 37, Action: aula.RemapMacro, Param1: 1}}}
	if err := unlinkMacroBinding(device, cable, macroBinding{index: aula.KeyInsert, slot: 1}); err == nil || device.writes != 0 {
		t.Fatal("stale reference should not write")
	}
	if err := unlinkMacroBinding(device, cable, macroBinding{index: aula.KeyInsert, slot: 0}); err != nil {
		t.Fatal(err)
	}
	var result savedRemaps
	if err := loadLocal(remapFile, &result); err != nil {
		t.Fatal(err)
	}
	if result.Normal["116"] != "" || result.Normal["37"] != "macro:1" || result.FN["116"] != "macro:0" || device.writes != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
}
