package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/inferno9246/aula-studio/pkg/aula"
)

const (
	remapFile    = "gui-state.json"
	macroFile    = "gui-macros.json"
	settingsFile = "gui-settings.json"
	clockFile    = "gui-clock.json"
	batteryFile  = "gui-battery.json"
	lightingFile = "gui-lighting.json"
	perKeyFile   = "gui-perkey.json"
)

type savedRemaps struct {
	Normal map[string]string `json:"normal"`
	FN     map[string]string `json:"fn"`
}

func (r *savedRemaps) layer(fn bool) map[string]string {
	target := &r.Normal
	if fn {
		target = &r.FN
	}
	if *target == nil {
		*target = make(map[string]string)
	}
	return *target
}

func (r savedRemaps) usesMacroFrom(slot int) bool {
	for _, layer := range []map[string]string{r.Normal, r.FN} {
		for _, target := range layer {
			if reference, ok := strings.CutPrefix(strings.ToLower(target), "macro:"); ok {
				index, _, _ := strings.Cut(reference, ":")
				if n, err := strconv.Atoi(index); err == nil && n >= slot {
					return true
				}
			}
		}
	}
	return false
}

type savedBattery struct {
	Level  int       `json:"level"`
	ReadAt time.Time `json:"read_at"`
	Source string    `json:"source,omitempty"`
	Charge string    `json:"charge,omitempty"`
}

type savedClock struct {
	SyncedAt time.Time `json:"synced_at"`
}

type savedSettings struct {
	Sleep    uint8 `json:"sleep"`
	Response uint8 `json:"response"`
	Known    bool  `json:"known"`
}

type savedMacro struct {
	Name   string   `json:"name"`
	Events []string `json:"events"`
}

type savedMacros struct {
	Macros []savedMacro `json:"macros"`
}

type savedLighting struct {
	Effect *aula.LightingConfig `json:"effect,omitempty"`
	PerKey *savedPerKey         `json:"per_key,omitempty"`
}

type savedPerKey struct {
	Brightness uint8             `json:"brightness"`
	Keys       map[string]string `json:"keys"`
}

func loadLocal(name string, target any) error {
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(dir, "f108-pro", name))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("estado local %s inválido: %w", name, err)
	}
	return nil
}

func saveLocal(name string, value any) error {
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(config, "f108-pro")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "."+name+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encode := json.NewEncoder(file)
	encode.SetIndent("", "  ")
	if err := errors.Join(encode.Encode(value), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(dir, name))
}
