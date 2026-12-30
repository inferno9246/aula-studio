//go:build linux

package aula

import (
	"os"
	"slices"
	"testing"
)

func TestWiredMacroPayload(t *testing.T) {
	macros := [][]MacroEvent{{MacroKeyDown(0x1a), MacroKeyUp(0x1a)}}
	payload, err := wiredMacroPayload(macros)
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) != 512 || payload[len(payload)-2] != 0xaa || payload[len(payload)-1] != 0x55 {
		t.Fatalf("invalid wire length or marker: %d", len(payload))
	}
	decoded, err := decodeWiredMacros(payload)
	if err != nil || !slices.EqualFunc(decoded, macros, slices.Equal[[]MacroEvent]) {
		t.Fatalf("decoded: %v: %v", decoded, err)
	}
}

func TestHW_WiredMacrosRoundTrip(t *testing.T) {
	if os.Getenv("AULA_TEST_WIRED_MACROS") != "1" {
		t.Skip("requires AULA_TEST_WIRED_MACROS=1 and a reversible macro append")
	}
	inputNodes := wiredInputNodes(t)
	before := inputNodes()
	dev, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Close()
	original, err := dev.ReadWiredMacros()
	if err != nil {
		t.Fatal(err)
	}
	originalPayload, err := wiredMacroPayload(original)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		current, err := dev.ReadWiredMacros()
		if err != nil || !slices.EqualFunc(current, original, slices.Equal[[]MacroEvent]) {
			if err := dev.writeWiredMacroPayload(originalPayload); err != nil {
				t.Errorf("restore: %v", err)
				return
			}
			got, err := dev.ReadWiredMacros()
			if err != nil || !slices.EqualFunc(got, original, slices.Equal[[]MacroEvent]) {
				t.Errorf("restore readback: %v", err)
				return
			}
		}
		t.Logf("restored all %d original macros", len(original))
	}()
	desired := append(slices.Clone(original), []MacroEvent{MacroKeyDown(0x45), MacroKeyUp(0x45)})
	if err := dev.SetWiredMacros(original, desired); err != nil {
		t.Fatal(err)
	}
	t.Logf("preserved %d macros and read back an appended unused macro", len(original))
	if !slices.Equal(before, inputNodes()) {
		t.Fatal("input interfaces changed")
	}
}
