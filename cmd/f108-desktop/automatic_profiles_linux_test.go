package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

func TestNiriEventsUpdateFocusAndIgnoreUnrelatedEvents(t *testing.T) {
	input := `{"WindowsChanged":{"windows":[{"id":1,"app_id":"firefox","title":"Fortnite - cloud","is_focused":true},{"id":2,"app_id":"editor","is_focused":false}]}}
{"UnrelatedEvent":{}}
{"WindowFocusChanged":{"id":2}}
{"WindowOpenedOrChanged":{"window":{"id":3,"app_id":"FortniteClient-Win64-Shipping.exe","is_focused":true}}}
{"WindowClosed":{"id":3}}
{"WindowFocusChanged":{"id":null}}`
	var snapshots []applicationSnapshot
	_ = readNiriEvents(strings.NewReader(input), func(s applicationSnapshot) { snapshots = append(snapshots, s) })
	if len(snapshots) != 5 || snapshots[0].focused.AppID != "firefox" || snapshots[1].focused.AppID != "editor" || snapshots[2].focused.ID != 3 || snapshots[4].focused.ID != 0 {
		t.Fatalf("incorrect focus sequence: %+v", snapshots)
	}
}
func TestProfileMatchingUsesAppIDTitleOptInAndFallback(t *testing.T) {
	base := newProfile("Browser")
	base.AppID = "firefox"
	base.AutoEnabled = true
	game := newProfile("Fortnite")
	game.AppID = "firefox"
	game.WindowTitle = "Fortnite"
	game.AutoEnabled = true
	fallback := newProfile("Default")
	a := automaticProfiles{library: profilesLibrary{Automatic: true, DefaultProfile: fallback.Name, Profiles: []savedProfile{base, game, fallback}}, snapshot: applicationSnapshot{available: true, focused: detectedWindow{AppID: "Firefox", Title: "FORTNITE — Cloud"}}}
	if p := a.desired(); p == nil || p.Name != game.Name {
		t.Fatal("more specific title rule did not win")
	}
	a.snapshot.focused.Title = "Other tab"
	if a.desired().Name != base.Name {
		t.Fatal("browser fallback did not match")
	}
	a.library.Profiles[0].AutoEnabled = false
	if a.desired().Name != fallback.Name {
		t.Fatal("disabled app profile activated")
	}
	a.library.Automatic = false
	if a.desired() != nil {
		t.Fatal("master switch should prevent activation")
	}
}

type autoTestDevice struct {
	customTestDevice
	native chan aula.LightingConfig
}

func (d autoTestDevice) applyEffect(_ string, c aula.LightingConfig) error { d.native <- c; return nil }

func TestAutomaticFortniteReceiverFallsBackToStaticAndRestoresOnce(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := test.NewApp()
	defer app.Quit()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	device := autoTestDevice{customTestDevice: customTestDevice{recordedLighting: recordedLighting{ctx: ctx}, stream: make(chan []aula.KeyColor, 1), static: make(chan recordedWrite, 4)}, native: make(chan aula.LightingConfig, 4)}
	w := app.NewWindow("Auto")
	s := newLightingStudio(ctx, w, keys, device)
	w.SetContent(s.content())
	s.connected = aula.Connections{Wireless: true}
	s.updateConnection()
	doc := fortniteComposition(keys)
	game := newProfile("Fortnite")
	game.Kind = profileCustom
	game.Custom = &doc
	game.AppID = "fortnite.exe"
	game.AutoEnabled = true
	s.automatic.setLibrary(profilesLibrary{Automatic: true, Profiles: []savedProfile{game}})
	s.automatic.setSnapshot(applicationSnapshot{available: true, focused: detectedWindow{AppID: "FORTNITE"}})
	now := time.Now()
	s.pollAutomaticProfiles(now)
	if s.busy {
		t.Fatal("focus debounce did not delay write")
	}
	s.pollAutomaticProfiles(now.Add(autoFocusDelay + time.Millisecond))
	select {
	case write := <-device.static:
		if write.connection != receiver || len(write.colors) != len(keys) {
			t.Fatalf("invalid static write %v", write)
		}
	case <-time.After(time.Second):
		t.Fatal("profile did not apply")
	}
	deadline := time.Now().Add(time.Second)
	for s.busy && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	s.pollAutomaticProfiles(now.Add(2 * time.Second))
	select {
	case <-device.static:
		t.Fatal("same focus wrote twice")
	default:
	}
	s.automatic.setSnapshot(applicationSnapshot{available: true, focused: detectedWindow{AppID: "another-app"}})
	s.pollAutomaticProfiles(now.Add(3 * time.Second))
	s.pollAutomaticProfiles(now.Add(4 * time.Second))
	select {
	case c := <-device.native:
		if c != aula.DefaultLightingConfig() {
			t.Fatal("wrong restore config")
		}
	case <-time.After(time.Second):
		t.Fatal("manual lighting not restored")
	}
	deadline = time.Now().Add(time.Second)
	for s.busy && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	s.pollAutomaticProfiles(now.Add(5 * time.Second))
	select {
	case <-device.native:
		t.Fatal("restoration repeated")
	default:
	}
}

func TestFortniteSeedPreservesLibraryAndHonorsDeletion(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	keys, err := keylayout.Keys()
	if err != nil {
		t.Fatal(err)
	}
	existing := newProfile("My RGB")
	if err := saveLocal(profilesFile, profilesLibrary{Profiles: []savedProfile{existing}}); err != nil {
		t.Fatal(err)
	}
	if err := ensureFortniteProfile(keys); err != nil {
		t.Fatal(err)
	}
	var lib profilesLibrary
	if err := loadLocal(profilesFile, &lib); err != nil {
		t.Fatal(err)
	}
	if len(lib.Profiles) != 2 || lib.Profiles[0].Name != existing.Name || lib.Profiles[1].Name != "Fortnite" || lib.Automatic || !lib.FortniteSeeded {
		t.Fatalf("unexpected library %+v", lib)
	}
	if err := lib.Profiles[1].Custom.Validate(keys); err != nil {
		t.Fatal(err)
	}
	lib.Profiles = lib.Profiles[:1]
	if err := saveLocal(profilesFile, lib); err != nil {
		t.Fatal(err)
	}
	if err := ensureFortniteProfile(keys); err != nil {
		t.Fatal(err)
	}
	if err := loadLocal(profilesFile, &lib); err != nil || len(lib.Profiles) != 1 {
		t.Fatal("deleted profile was recreated")
	}
}

func TestInstalledApplicationStatusDistinguishesObservedAndEstimatedIDs(t *testing.T) {
	installed := []desktopApplication{{"Editor", "org.editor", "EditorClass"}, {"Another", "org.another", ""}}
	windows := []detectedWindow{{ID: 1, AppID: "EditorClass"}, {ID: 2, AppID: "FortniteClient-Win64-Shipping.exe"}, {ID: 3, AppID: ""}}
	choices := applicationChoices(installed, applicationSnapshot{available: true, windows: windows})
	if len(choices) != 4 {
		t.Fatalf("expected installed, running, and unidentified windows: %+v", choices)
	}
	byName := map[string]applicationChoice{}
	for _, choice := range choices {
		byName[choice.name] = choice
	}
	if !byName["Editor"].detected || byName["Editor"].id != "EditorClass" || byName["Another"].detected || !byName["FortniteClient-Win64-Shipping.exe"].detected || byName["Ventana sin identificador"].id != "" {
		t.Fatalf("bad detection indicators: %+v", choices)
	}
}

func TestFocusChurnKeepsReceiverPaletteAndFallback(t *testing.T) {
	animated := newProfile("Game")
	animated.AppID = "game"
	animated.AutoEnabled = true
	animated.BandPalette = 2
	fallback := newProfile("Default")
	a := automaticProfiles{library: profilesLibrary{Automatic: true, DefaultProfile: fallback.Name, Profiles: []savedProfile{animated, fallback}}}
	var events strings.Builder
	events.WriteString(`{"WindowsChanged":{"windows":[{"id":1,"app_id":"game","is_focused":true},{"id":2,"app_id":"editor"}]}}` + "\n")
	for i := 0; i < 500; i++ {
		events.WriteString(`{"WindowFocusChanged":{"id":2}}` + "\n")
		events.WriteString(`{"WindowFocusChanged":{"id":1}}` + "\n")
	}
	count := 0
	_ = readNiriEvents(strings.NewReader(events.String()), func(snapshot applicationSnapshot) {
		a.setSnapshot(snapshot)
		p := a.desired()
		if p == nil || (count%2 == 0 && (p.Name != "Game" || p.BandPalette != 2)) || (count%2 != 0 && p.Name != "Default") {
			t.Fatalf("unexpected profile after %d events", count)
		}
		count++
	})
	if count != 1001 {
		t.Fatal(count)
	}
}
