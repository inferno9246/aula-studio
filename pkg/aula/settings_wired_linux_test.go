//go:build linux

package aula

import (
	"os"
	"slices"
	"testing"
)

func TestWiredSettingsPreserveReservedBytes(t *testing.T) {
	original := [reportSize]byte{0, 1, 1, 0, 1, 0, 1, 7: 0x39, 8: 1, 14: 0xaa, 0x55, 62: 0xaa, 0x55}
	initial, err := decodeFunctionSettings(original)
	if err != nil || !initial.BlockAltTab || !initial.BlockWin || initial.BlockAltF4 || initial.FnToggle {
		t.Fatalf("decode %+v: %v", initial, err)
	}
	initial.Response = 2
	want := original
	want[8] = 2
	if actual := initial.report(original); actual != want {
		t.Fatalf("unexpected settings report: %x", actual)
	}
}

func TestHW_WiredSettingsRoundTrip(t *testing.T) {
	if os.Getenv("AULA_TEST_WIRED_SETTINGS") != "1" {
		t.Skip("requires AULA_TEST_WIRED_SETTINGS=1 and consent for a reversible settings change")
	}
	inputNodes := wiredInputNodes(t)
	before := inputNodes()
	dev, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Close()
	original, err := dev.readSettingsReport()
	if err != nil {
		t.Fatal(err)
	}
	current, err := decodeFunctionSettings(original)
	if err != nil {
		t.Fatal(err)
	}
	desired := current
	desired.Response = current.Response%5 + 1
	desired.Sleep = (current.Sleep + 1) % 4
	desired.BlockAltTab = !current.BlockAltTab
	desired.BlockAltF4 = !current.BlockAltF4
	desired.BlockWin = !current.BlockWin
	desired.FnToggle = !current.FnToggle
	t.Cleanup(func() {
		// This cleanup runs after deferred Close, so open a new connection.
		restore, err := Open()
		if err != nil {
			t.Errorf("restore open: %v", err)
			return
		}
		defer restore.Close()
		actual, err := restore.readSettingsReport()
		if err != nil || actual != original {
			if err := restore.writeSettingsReport(original); err != nil {
				t.Errorf("restore: %v", err)
				return
			}
		}
		t.Logf("restored original settings: response %d, sleep %d", current.Response, current.Sleep)
	})
	if err := dev.SetFunctionSettings(current, desired); err != nil {
		t.Fatal(err)
	}
	t.Logf("all six fields verified by full report: %+v", desired)
	if err := dev.SetFunctionSettings(desired, current); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(inputNodes(), before) {
		t.Fatal("input device count changed")
	}
}
