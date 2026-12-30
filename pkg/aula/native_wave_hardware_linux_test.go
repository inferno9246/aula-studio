//go:build linux

package aula

import (
	"os"
	"testing"
)

// Opt-in. Send one native preset, then close the HID handle. Observation
// continues on the keyboard alone. No background frame producer is started.
func TestHW_ReceiverCenterOut(t *testing.T) {
	if os.Getenv("AULA_TEST_CENTER_OUT") != "1" {
		t.Skip("requires visual confirmation and approval to leave the effect running")
	}
	if c := DetectConnections(); !c.Wireless || c.Wired || c.Bluetooth {
		t.Fatalf("expected receiver: %+v", c)
	}
	d, err := OpenWireless()
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	cfg := DefaultLightingConfig()
	cfg.Mode = ModeOutward
	if err = d.SetLighting(cfg); err != nil {
		t.Fatal(err)
	}
	t.Logf("native mode %d, multicolor %t, brightness %d, speed %d acknowledged", cfg.Mode, cfg.Colorful, cfg.Brightness, cfg.Speed)
}
