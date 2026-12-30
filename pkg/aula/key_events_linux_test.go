//go:build linux

package aula

import "testing"

func TestAulaInputEventsOnlyPresses(t *testing.T) {
	var scan uint32
	// Typical HID keyboard events carry the key usage before EV_KEY.
	if got := decodeAulaInputEvent(4, 4, 0x7001a, &scan); got != 0 {
		t.Fatalf("scan emitted a key: %d", got)
	}
	if got := decodeAulaInputEvent(1, 17, 1, &scan); got != KeyW {
		t.Fatalf("W press = %d", got)
	}
	if got := decodeAulaInputEvent(1, 17, 2, &scan); got != 0 {
		t.Fatal("auto-repeat emitted a press")
	}
	if got := decodeAulaInputEvent(1, 17, 0, &scan); got != 0 {
		t.Fatal("release emitted a press")
	}
	if got := decodeAulaInputEvent(1, 30, 1, &scan); got != KeyA {
		t.Fatalf("fallback A press = %d", got)
	}
	decodeAulaInputEvent(4, 4, 0x7001a, &scan)
	decodeAulaInputEvent(0, 0, 0, &scan)
	if got := decodeAulaInputEvent(1, 31, 1, &scan); got != KeyS {
		t.Fatalf("old scan leaked into next event: %d", got)
	}
	if got := decodeAulaInputEvent(1, 999, 1, &scan); got != 0 {
		t.Fatal("unknown key should be ignored")
	}
}
