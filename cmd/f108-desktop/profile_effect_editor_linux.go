package main

import (
	"fmt"
	"reflect"
	"slices"
	"time"

	"github.com/inferno9246/aula-studio/internal/effects"
)

// The profile owns its composition independently of effects saved in Create.
// Editing the copy must leave its app rules, assignments and macros intact.
func (e *profileEditor) editCustomEffect() {
	if e.p.Kind != profileCustom || e.p.Custom == nil || e.s.editProfileEffect == nil || e.loadErr != nil {
		return
	}
	if err := e.p.Custom.Validate(e.s.board.keys); err != nil {
		e.status.SetText(err.Error())
		return
	}
	original := e.p.Custom.Clone()
	savedName := ""
	if e.selected >= 0 {
		savedName = e.library.Profiles[e.selected].Name
	}
	target := &profileEffectTarget{name: e.p.Name}
	target.save = func(doc effects.Composition) error {
		// Avoid applying an old editor session to a different profile or effect.
		if e.p.Kind != profileCustom || e.p.Custom == nil || !reflect.DeepEqual(e.p.Custom.Clone(), original) {
			return fmt.Errorf("el efecto del perfil cambió; vuelve a abrirlo desde Perfiles")
		}
		if savedName == "" {
			if e.selected >= 0 || e.p.Name != target.name {
				return fmt.Errorf("cambió el borrador del perfil; vuelve a abrirlo desde Perfiles")
			}
			copy := doc.Clone()
			e.p.Custom = &copy
			e.dirty = true
			original = doc.Clone()
			e.started = time.Now()
			e.refreshLighting()
			e.status.SetText("Efecto actualizado. Guarda el nuevo perfil cuando esté listo.")
			return nil
		}
		if e.selected < 0 || e.selected >= len(e.library.Profiles) || e.library.Profiles[e.selected].Name != savedName {
			return fmt.Errorf("selecciona de nuevo el perfil original antes de guardar")
		}
		updated := e.library
		updated.Profiles = slices.Clone(e.library.Profiles)
		record := updated.Profiles[e.selected].clone()
		copy := doc.Clone()
		record.Kind = profileCustom
		record.Custom = &copy
		updated.Profiles[e.selected] = record
		if err := saveLocal(profilesFile, updated); err != nil {
			return err
		}
		e.library = updated
		draft := doc.Clone()
		e.p.Custom = &draft
		e.dirty = !reflect.DeepEqual(e.p.clone(), record.clone())
		original = doc.Clone()
		e.started = time.Now()
		e.s.automatic.setLibrary(updated)
		e.refreshLighting()
		e.refreshList()
		e.status.SetText("Efecto del perfil guardado. Tus reglas y asignaciones se conservan.")
		return nil
	}
	e.s.editProfileEffect(original, target)
}
