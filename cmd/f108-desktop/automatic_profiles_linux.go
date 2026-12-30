package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/inferno9246/aula-studio/internal/effects"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

const autoProfileOrigin = "auto-profile"
const autoFocusDelay = 650 * time.Millisecond

type automaticProfiles struct {
	library                    profilesLibrary
	snapshot                   applicationSnapshot
	status                     string
	notify                     func()
	revision, version          uint64
	pending, attempted, manual string
	since                      time.Time
	ownsLighting, streamed     bool
}

func (a *automaticProfiles) setStatus(text string) {
	if a.status == text {
		return
	}
	a.status = text
	if a.notify != nil {
		a.notify()
	}
}
func (a *automaticProfiles) setLibrary(library profilesLibrary) {
	a.library = library
	a.revision++
	if a.notify != nil {
		a.notify()
	}
}
func (a *automaticProfiles) setSnapshot(snapshot applicationSnapshot) {
	a.snapshot = snapshot
	if a.notify != nil {
		a.notify()
	}
}

func profileMatchesWindow(p savedProfile, window detectedWindow) bool {
	if !p.AutoEnabled || normalizedAppID(p.AppID) == "" || normalizedAppID(p.AppID) != normalizedAppID(window.AppID) {
		return false
	}
	title := strings.ToLower(strings.TrimSpace(p.WindowTitle))
	return title == "" || strings.Contains(strings.ToLower(window.Title), title)
}

func (a *automaticProfiles) desired() *savedProfile {
	if !a.library.Automatic || !a.snapshot.available {
		return nil
	}
	var generic *savedProfile
	for i := range a.library.Profiles {
		p := &a.library.Profiles[i]
		if profileMatchesWindow(*p, a.snapshot.focused) {
			if strings.TrimSpace(p.WindowTitle) != "" {
				return p
			}
			if generic == nil {
				generic = p
			}
		}
	}
	if generic != nil {
		return generic
	}
	for i := range a.library.Profiles {
		if a.library.DefaultProfile != "" && a.library.Profiles[i].Name == a.library.DefaultProfile {
			return &a.library.Profiles[i]
		}
	}
	return nil
}

func (a *automaticProfiles) desiredKey(p *savedProfile) string {
	if p == nil {
		return fmt.Sprintf("restore:%d:%v", a.revision, a.snapshot.available)
	}
	return fmt.Sprintf("%d:%s", a.revision, p.Name)
}

// A manual lighting action takes priority until focus resolves to another profile.
func (s *lightingStudio) overrideAutoProfile() {
	if s.automatic == nil {
		return
	}
	a := s.automatic
	a.manual = a.desiredKey(a.desired())
	a.ownsLighting = false
	a.streamed = false
}

func (s *lightingStudio) pollAutomaticProfiles(now time.Time) {
	a := s.automatic
	if a == nil {
		return
	}
	if a.version != s.connectionVersion {
		a.version = s.connectionVersion
		a.pending, a.attempted, a.manual = "", "", ""
		a.streamed = false
	}
	target := a.desired()
	key := a.desiredKey(target)
	if a.pending != key {
		a.pending = key
		a.since = now
		if a.manual != key {
			a.manual = ""
		}
		return
	}
	if now.Sub(a.since) < autoFocusDelay {
		return
	}
	if !s.hasConfigTransport() {
		if s.active == bluetooth {
			a.setStatus("Bluetooth · iluminación local")
		} else {
			a.setStatus("Esperando conexión del Aula")
		}
		return
	}
	if a.manual == key && a.library.Automatic {
		a.setStatus("Control manual hasta el próximo perfil")
		return
	}
	if s.custom != nil {
		if s.custom.origin == autoProfileOrigin && a.attempted != key {
			s.stopCustom()
		}
		return
	}
	if s.busy {
		return
	}
	if a.attempted == key {
		return
	}
	a.attempted = key
	if target == nil {
		status := "Detección automática desactivada"
		if a.library.Automatic {
			if a.snapshot.available {
				status = "Sin perfil para la aplicación activa"
			} else {
				status = "Detección no disponible · Niri"
			}
		}
		if !a.ownsLighting || a.streamed {
			a.ownsLighting, a.streamed = false, false
			a.setStatus(status)
			return
		}
		// Static/native automated profiles never replace the last manual history.
		a.ownsLighting = false
		version := s.connectionVersion
		s.runOperation("Restaurando iluminación anterior…", func(connection string) (string, error) {
			err := s.restoreManualLighting(connection)
			s.onUI(func() {
				if version == s.connectionVersion {
					if err != nil {
						a.setStatus("Error al restaurar: " + err.Error())
					} else {
						a.setStatus(status)
					}
				}
			})
			return "Iluminación anterior restaurada.", err
		})
		return
	}
	p := target.clone()
	if err := s.validateProfile(p); err != nil {
		a.setStatus("Perfil inválido: " + err.Error())
		return
	}
	if p.Kind == profileCustom && p.Custom.Animated() && (s.active == cable || p.BandPalette != 0) {
		var palette byte
		status := "Perfil automático · " + p.Name
		if s.active == receiver {
			palette = p.BandPalette
			status += " · 21 bandas"
		}
		s.startCustomPlayback(*p.Custom, autoProfileOrigin, palette)
		if s.custom != nil {
			a.ownsLighting, a.streamed = true, true
			a.setStatus(status)
		} else {
			a.setStatus("No se pudo iniciar " + p.Name)
		}
		return
	}
	a.ownsLighting, a.streamed = true, false
	version := s.connectionVersion
	s.runOperation("Activando perfil «"+p.Name+"»…", func(connection string) (string, error) {
		var err error
		switch p.Kind {
		case profileNative:
			err = s.device.applyEffect(connection, p.Native)
		case profileStatic:
			var colors []aula.KeyColor
			colors, err = s.profileColors(p.Static)
			if err == nil {
				err = s.device.applyPerKey(connection, colors, p.Static.Brightness)
			}
		case profileCustom:
			err = s.device.applyPerKey(connection, effects.Render(*p.Custom, s.board.keys, 0, nil).KeyColors(s.board.keys), 5)
		}
		s.onUI(func() {
			if version == s.connectionVersion && a.attempted == key {
				if err != nil {
					a.setStatus("No se pudo aplicar " + p.Name + ": " + err.Error())
				} else {
					label := "Perfil automático · " + p.Name
					if p.Kind == profileCustom && connection == receiver && p.Custom.Animated() {
						label += " · fotograma estático"
					}
					a.setStatus(label)
				}
			}
		})
		return "Perfil automático «" + p.Name + "» aplicado.", err
	})
}

// Restore saved manual lighting without changing that history or key assignments.
func (s *lightingStudio) restoreManualLighting(connection string) error {
	var previous savedLighting
	if err := loadLocal(lightingFile, &previous); err != nil {
		return err
	}
	if previous.PerKey != nil {
		colors, err := s.profileColors(*previous.PerKey)
		if err != nil {
			return err
		}
		return s.device.applyPerKey(connection, colors, previous.PerKey.Brightness)
	}
	config := aula.DefaultLightingConfig()
	if previous.Effect != nil {
		config = *previous.Effect
	}
	return s.device.applyEffect(connection, config)
}

func (s *lightingStudio) finishAutomaticProfiles() {
	a := s.automatic
	if a == nil || !a.ownsLighting || a.streamed || s.busy || !s.hasConfigTransport() {
		return
	}
	// The canceled UI context also cancels RGB sampling. Wait for its interface
	// to be released, and avoid writing if the physical transport has changed.
	if s.rgbDone != nil {
		select {
		case <-s.rgbDone:
		case <-time.After(3 * time.Second):
			return
		}
	}
	present := s.device.connections()
	if (s.active == cable && !present.Wired) || (s.active == receiver && (present.Wired || present.Bluetooth || !present.Wireless)) {
		return
	}
	if err := s.restoreManualLighting(s.active); err != nil {
		log.Printf("Restaurar iluminación automática: %v", err)
	}
}
