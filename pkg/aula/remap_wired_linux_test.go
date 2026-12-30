//go:build linux

package aula

import (
	"os"
	"slices"
	"testing"
)

func TestHW_WiredRemapRoundTrip(t *testing.T) {
	if os.Getenv("AULA_TEST_WIRED_REMAP") != "1" {
		t.Skip("requires AULA_TEST_WIRED_REMAP=1 and a reversible Pause remap")
	}
	inputNodes := wiredInputNodes(t)
	before := inputNodes()
	dev, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Close()
	for _, fn := range []bool{false, true} {
		func() {
			original, err := dev.readRemapReport(fn)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				actual, err := dev.readRemapReport(fn)
				if err != nil || actual != original {
					if err := dev.writeRemapReport(original, fn); err != nil {
						t.Errorf("restore Fn=%v: %v", fn, err)
						return
					}
				}
				t.Logf("Fn=%v: original 576 bytes restored", fn)
			}()
			key := NewKeySwap(KeyPause, KeyNameToHID["f12"])
			if err := dev.PatchKeyRemaps([]KeyRemap{key}, fn); err != nil {
				t.Fatal(err)
			}
			t.Logf("Fn=%v: Pause -> F12 and preserved all other slots", fn)
			if !slices.Equal(before, inputNodes()) {
				t.Fatal("input interfaces changed")
			}
		}()
	}
}
