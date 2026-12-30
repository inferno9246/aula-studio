package main

import (
	"context"
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

func TestHW_AutomaticFortniteProfileTransition(t *testing.T) {
	if os.Getenv("AULA_TEST_AUTO_FORTNITE") != "1" {
		t.Skip("requires approved test and effect 1 restoration")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	defaultEffect := aula.DefaultLightingConfig()
	if err := saveLocal(lightingFile, savedLighting{Effect: &defaultEffect}); err != nil {
		t.Fatal(err)
	}
	app := test.NewApp()
	defer app.Quit()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	w := app.NewWindow("Fortnite hardware test")
	s := newLightingStudio(ctx, w, keys, linuxKeyboard{})
	w.SetContent(s.content())
	s.showProfiles()
	s.connected = aula.Connections{Wired: true}
	s.updateConnection()
	defer func() {
		s.finishCustom()
		d, err := aula.Open()
		if err != nil {
			t.Errorf("open for restore: %v", err)
			return
		}
		defer d.Close()
		if err := d.SetLighting(defaultEffect); err != nil {
			t.Errorf("restore effect 1: %v", err)
		} else {
			t.Log("effect 1 confirmed restored")
		}
	}()
	doc := fortniteComposition(keys)
	p := newProfile("Fortnite")
	p.Kind = profileCustom
	p.Custom = &doc
	p.AppID = "FortniteClient-Win64-Shipping.exe"
	p.AutoEnabled = true
	s.automatic.setLibrary(profilesLibrary{Automatic: true, Profiles: []savedProfile{p}})
	s.automatic.setSnapshot(applicationSnapshot{available: true, focused: detectedWindow{AppID: p.AppID}})
	now := time.Now()
	s.pollAutomaticProfiles(now)
	s.pollAutomaticProfiles(now.Add(time.Second))
	session := s.custom
	if session == nil {
		t.Fatal("focus did not launch USB profile")
	}
	t.Log("START Fortnite simulated focus · WASD cyan, action keys violet, inventory amber")
	until := time.Now().Add(8 * time.Second)
	for time.Now().Before(until) {
		s.pollCustom(time.Now())
		select {
		case <-session.done:
			t.Fatalf("stream exited after %d frames: %s", session.acked.Load(), s.notice.Text)
		default:
		}
		time.Sleep(85 * time.Millisecond)
	}
	if session.acked.Load() < 40 {
		t.Fatalf("only %d frames confirmed; status %q", session.acked.Load(), s.notice.Text)
	}
	t.Logf("%d RGB frames ACKed", session.acked.Load())
	s.automatic.setSnapshot(applicationSnapshot{available: true, focused: detectedWindow{AppID: "another-application"}})
	now = time.Now()
	s.pollAutomaticProfiles(now)
	s.pollAutomaticProfiles(now.Add(time.Second))
	select {
	case <-session.done:
		t.Log("focus change stopped the stream and completed restoration")
	case <-time.After(5 * time.Second):
		t.Fatal("stream did not stop on focus change")
	}
}

// Exercise the real profile dispatcher with simulated window focus, leaving the
// user's profile library untouched. Only illumination is sent to the receiver.
func TestHW_ReceiverProfileTransitions(t *testing.T) {
	if os.Getenv("AULA_TEST_RECEIVER_PROFILES") != "1" {
		t.Skip("requires authorization to restore effect 1")
	}
	if c := aula.DetectConnections(); !c.Wireless || c.Wired || c.Bluetooth {
		t.Fatalf("expected 2.4 GHz only: %+v", c)
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := test.NewApp()
	defer app.Quit()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	w := app.NewWindow("Aula 2.4 GHz")
	s := newLightingStudio(ctx, w, keys, linuxKeyboard{})
	w.SetContent(s.content())
	s.connected = aula.DetectConnections()
	s.updateConnection()
	if s.active != receiver {
		t.Fatal(s.active)
	}
	defaults := aula.DefaultLightingConfig()
	if err := saveLocal(lightingFile, savedLighting{Effect: &defaults}); err != nil {
		t.Fatal(err)
	}
	defer func() {
		s.finishCustom()
		if s.custom != nil || s.busy {
			t.Error("operation still active")
			return
		}
		if err := s.device.applyEffect(receiver, defaults); err != nil {
			t.Errorf("restore: %v", err)
		} else {
			t.Log("effect 1 confirmed")
		}
	}()
	static := newProfile("Juego")
	static.Kind, static.AutoEnabled, static.AppID = profileCustom, true, "game"
	game := fortniteComposition(keys)
	static.Custom = &game
	bands := newProfile("Onda")
	bands.Kind, bands.AutoEnabled, bands.AppID, bands.BandPalette = profileCustom, true, "wave", 2
	wave := effectPreset("Visor turquesa", keys)
	bands.Custom = &wave
	s.automatic.setLibrary(profilesLibrary{Automatic: true, Profiles: []savedProfile{static, bands}})
	focus := func(id string) {
		s.automatic.setSnapshot(applicationSnapshot{available: true, focused: detectedWindow{AppID: id}})
		now := time.Now()
		s.pollAutomaticProfiles(now)
		s.pollAutomaticProfiles(now.Add(time.Second))
	}
	focus("game")
	deadline := time.Now().Add(5 * time.Second)
	for s.busy && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if s.busy || s.automatic.status != "Perfil automático · Juego · fotograma estático" {
		t.Fatal(s.automatic.status)
	}
	t.Log("Fortnite static confirmed")
	time.Sleep(10 * time.Second)
	focus("wave")
	session := s.custom
	if session == nil || session.bandPalette != 2 {
		t.Fatal(s.automatic.status)
	}
	start := time.Now()
	for time.Since(start) < 24*time.Second {
		select {
		case <-session.done:
			t.Fatalf("stream stopped: %s", s.notice.Text)
		default:
		}
		s.pollCustom(time.Now())
		s.pollAutomaticProfiles(time.Now())
		time.Sleep(70 * time.Millisecond)
	}
	focus("other")
	select {
	case <-session.done:
	case <-time.After(5 * time.Second):
		t.Fatal("focus did not stop animation")
	}
	t.Logf("%d band frames confirmed; %s", session.acked.Load(), s.notice.Text)
	if session.acked.Load() < 150 || s.busy || s.custom != nil {
		t.Fatal("incomplete wireless session")
	}
}
