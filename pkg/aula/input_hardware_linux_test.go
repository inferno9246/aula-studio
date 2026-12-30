//go:build linux

package aula

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestHW_WiredRGBPreservesInput(t *testing.T) {
	if os.Getenv("AULA_TEST_WIRED_INPUT") != "1" {
		t.Skip("requires AULA_TEST_WIRED_INPUT=1 and one wired F108 Pro")
	}
	inputNodes := wiredInputNodes(t)
	before := inputNodes()
	func() {
		dev, err := Open()
		if err != nil {
			t.Fatal(err)
		}
		defer dev.Close()
		if during := inputNodes(); !slices.Equal(before, during) {
			t.Fatalf("input event devices changed on open: %v -> %v", before, during)
		}
		colors, err := dev.ReadPerKeyRGB()
		if err != nil || len(colors) != 144 {
			t.Fatalf("RGB read returned %d slots, want 144 (error: %v)", len(colors), err)
		}
	}()
	if after := inputNodes(); !slices.Equal(before, after) {
		t.Fatalf("input event devices changed after RGB read and close: %v -> %v", before, after)
	}
	t.Logf("read 144 RGB slots and preserved all %d input event devices", len(before))
}

func wiredInputNodes(t *testing.T) func() []string {
	t.Helper()
	paths, err := filepath.Glob("/sys/bus/usb/devices/*/idVendor")
	if err != nil {
		t.Fatal(err)
	}
	var keyboards []string
	for _, path := range paths {
		vendor, _ := os.ReadFile(path)
		if strings.TrimSpace(string(vendor)) != fmt.Sprintf("%04x", VendorID) {
			continue
		}
		dir := filepath.Dir(path)
		product, _ := os.ReadFile(filepath.Join(dir, "idProduct"))
		if strings.TrimSpace(string(product)) == fmt.Sprintf("%04x", ProductID) {
			keyboards = append(keyboards, dir)
		}
	}
	if len(keyboards) != 1 {
		t.Fatalf("found %d wired keyboards, want 1", len(keyboards))
	}

	return func() []string {
		t.Helper()
		var nodes []string
		for _, iface := range []string{":1.0", ":1.1"} {
			path := keyboards[0] + iface
			driver, err := os.Readlink(filepath.Join(path, "driver"))
			if err != nil || filepath.Base(driver) != "usbhid" {
				t.Fatalf("%s driver = %q, want usbhid (error: %v)", path, driver, err)
			}
			events, err := filepath.Glob(filepath.Join(path, "*", "input", "input*", "event*"))
			if err != nil || len(events) == 0 {
				t.Fatalf("%s has no input event devices (error: %v)", path, err)
			}
			nodes = append(nodes, events...)
		}
		return nodes
	}
}

// Test the complete configuration read against the same input interfaces that
// previously disappeared when libusb claimed the keyboard.
func TestHW_WiredConfigurationPreservesInput(t *testing.T) {
	if os.Getenv("AULA_TEST_WIRED_INPUT") != "1" {
		t.Skip("requires AULA_TEST_WIRED_INPUT=1 and one wired F108 Pro")
	}
	inputNodes := wiredInputNodes(t)
	before := inputNodes()
	func() {
		dev, err := Open()
		if err != nil {
			t.Fatal(err)
		}
		defer dev.Close()
		if during := inputNodes(); !slices.Equal(before, during) {
			t.Fatalf("input events changed on open: %v -> %v", before, during)
		}
		config, err := dev.ReadWiredConfiguration()
		if err != nil {
			t.Fatal(err)
		}
		if during := inputNodes(); !slices.Equal(before, during) {
			t.Fatalf("input events changed during configuration read: %v -> %v", before, during)
		}
		t.Logf("read %d bytes of configuration; all checksums verified", len(config.Settings)+len(config.NormalRemap)+len(config.FnRemap)+len(config.Macros))
	}()
	if after := inputNodes(); !slices.Equal(before, after) {
		t.Fatalf("input events changed after close: %v -> %v", before, after)
	}
	t.Logf("preserved all %d input event devices", len(before))
}
