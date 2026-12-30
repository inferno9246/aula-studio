package aula

import (
	"io"
	"os"
	"syscall"
	"testing"
)

// Use a simulated receiver because the physical receiver replaces all slots
// without exposing readback of the existing user library.
func TestReceiverMacroPlaybackAndUnlink(t *testing.T) {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_SEQPACKET|syscall.SOCK_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	client, server := os.NewFile(uintptr(fds[0]), "client"), os.NewFile(uintptr(fds[1]), "server")
	defer client.Close()
	defer server.Close()
	d := &WirelessDevice{f: client}
	received := make(chan [33]byte, 128)
	go func() {
		defer close(received)
		for {
			var packet [33]byte
			if _, err := io.ReadFull(server, packet[:]); err != nil {
				return
			}
			received <- packet
			if _, err := server.Write(packet[1:]); err != nil {
				return
			}
		}
	}()
	slot := KeyNameToIndex["insert"]
	for _, tc := range []struct {
		spec        string
		mode, count byte
	}{{"macro:0", 0, 0}, {"macro:0:times:3", 1, 3}, {"macro:0:toggle", 2, 0}, {"macro:0:hold", 3, 1}} {
		target, err := ParseRemapTarget(slot, tc.spec)
		if err != nil {
			t.Fatal(err)
		}
		if err := d.SetKeyRemap([]KeyRemap{target}, false); err != nil {
			t.Fatal(err)
		}
		if packet := <-received; packet != testWirelessPacket([]byte{3, 4, slot, byte(RemapMacro), 0, tc.mode, tc.count}) {
			t.Fatalf("%s: %x", tc.spec, packet)
		}
	}
	if err := d.ResetKeys([]byte{slot}, false); err != nil {
		t.Fatal(err)
	}
	if packet := <-received; packet != testWirelessPacket([]byte{3, 4, slot, 2, 0, 0x49, 0}) {
		t.Fatalf("reset Insert: %x", packet)
	}
	if err := d.SendMacros(nil); err == nil {
		t.Fatal("receiver must refuse a full unverified erase")
	}
	select {
	case <-received:
		t.Fatal("unexpected additional write")
	default:
	}
}
