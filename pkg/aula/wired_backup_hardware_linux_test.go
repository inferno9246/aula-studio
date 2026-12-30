//go:build linux

package aula

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestHW_WiredConfigurationBackup(t *testing.T) {
	path := os.Getenv("AULA_WIRED_BACKUP")
	if path == "" {
		t.Skip("set AULA_WIRED_BACKUP to a new, private backup file")
	}
	if !DetectConnections().Wired {
		t.Fatal("USB keyboard is absent")
	}
	if power, err := ReadWiredPower(); errors.Is(err, ErrPowerUnavailable) {
		t.Log("USB battery unavailable")
	} else if err != nil {
		t.Fatal(err)
	} else {
		t.Logf("USB battery %+v", power)
	}
	nodes := wiredInputNodes(t)
	before := nodes()
	dev, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Close()
	data, err := dev.ReadWiredConfiguration()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(before, nodes()) {
		t.Fatal("input nodes changed")
	}
	var buf bytes.Buffer
	if err := binary.Write(&buf, binary.LittleEndian, data); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := f.Write(buf.Bytes())
	if err := errors.Join(writeErr, f.Close()); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, buf.Bytes()) {
		t.Fatalf("backup verification failed: %v", err)
	}
	macros, err := decodeWiredMacros(data.Macros[:])
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d bytes, %d macros, %d input nodes preserved, SHA256 %x", len(got), len(macros), len(before), sha256.Sum256(got))
}

// The saved snapshot is mandatory. Only a verified W macro is eligible and
// only the Pause slot is changed; the macro library is never uploaded.
func TestHW_WiredPauseRepeat(t *testing.T) {
	mode := os.Getenv("AULA_TEST_PAUSE_MODE")
	if mode != "once" && mode != "three" {
		t.Skip("explicit authorization and fresh USB backup required")
	}
	backup := readPauseBackup(t)
	dev, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Close()
	initial, err := dev.ReadWiredConfiguration()
	if err != nil || initial != backup {
		t.Fatalf("configuration differs from backup: %v", err)
	}
	desired := initial.NormalRemap
	spec := "macro:0"
	if mode == "three" {
		spec += ":times:3"
	}
	binding, err := ParseRemapTarget(KeyPause, spec)
	if err != nil {
		t.Fatal(err)
	}
	copy(desired[int(KeyPause)*4:], []byte{byte(binding.Action), binding.Param1, binding.Param2, binding.Param3})
	defer func() {
		if err := dev.writeRemapReport(initial.NormalRemap, false); err != nil {
			t.Errorf("restore: %v", err)
			return
		}
		t.Log("Pause restored and verified")
		current, err := dev.ReadWiredConfiguration()
		if err != nil || current != backup {
			t.Errorf("full comparison: %v", err)
			return
		}
		t.Log("all 4288 bytes match the original")
	}()
	if err := dev.writeRemapReport(desired, false); err != nil {
		t.Fatal(err)
	}
	t.Log("READY: press Pause once within 60 seconds")
	time.Sleep(60 * time.Second)
}

func readPauseBackup(t *testing.T) WiredConfiguration {
	t.Helper()
	raw, err := os.ReadFile(os.Getenv("AULA_WIRED_BACKUP"))
	if err != nil {
		t.Fatal(err)
	}
	var backup WiredConfiguration
	if len(raw) != binary.Size(backup) {
		t.Fatal("wrong backup size")
	}
	if err := binary.Read(bytes.NewReader(raw), binary.LittleEndian, &backup); err != nil {
		t.Fatal(err)
	}
	macros, err := decodeWiredMacros(backup.Macros[:])
	if err != nil || len(macros) != 1 || len(macros[0]) != 4 {
		t.Fatal("expected a single W macro")
	}
	m := macros[0]
	if m[0] != MacroKeyDown(0x1a) || m[2] != MacroKeyUp(0x1a) {
		t.Fatal("unexpected key")
	}
	for _, evt := range []MacroEvent{m[1], m[3]} {
		if evt[3] != 0x50 || binary.LittleEndian.Uint16(evt[:2]) > 1000 {
			t.Fatal("unexpected pause")
		}
	}

	return backup
}

// Requires a receiver paired with the same keyboard as the USB snapshot.
// Only use where the original Pause slot is explicitly the HID Pause key.
func TestHW_ReceiverPauseThree(t *testing.T) {
	if os.Getenv("AULA_TEST_RECEIVER_PAUSE") != "1" {
		t.Skip("requires permission to patch and reset Pause")
	}
	backup := readPauseBackup(t)
	slot := int(KeyPause) * 4
	if !bytes.Equal(backup.NormalRemap[slot:slot+4], []byte{2, 0, 0x48, 0}) {
		t.Fatal("Pause is not the default key")
	}
	if c := DetectConnections(); !c.Wireless || c.Wired || c.Bluetooth {
		t.Fatal("expected 2.4 GHz")
	}
	d, err := OpenWireless()
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if _, err := d.Battery(); err != nil {
		t.Fatal(err)
	}
	binding, err := ParseRemapTarget(KeyPause, "macro:0:times:3")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := d.ResetKeys([]uint8{KeyPause}, false); err != nil {
			t.Errorf("restore Pause: %v", err)
			return
		}
		t.Log("receiver confirmed reset of Pause")
	}()
	if err := d.SetKeyRemap([]KeyRemap{binding}, false); err != nil {
		t.Fatal(err)
	}
	t.Log("READY: press Pause once within 60 seconds")
	time.Sleep(60 * time.Second)
}

func TestHW_VerifyUSBBackup(t *testing.T) {
	path := os.Getenv("AULA_VERIFY_USB_BACKUP")
	if path == "" {
		t.Skip("set AULA_VERIFY_USB_BACKUP for read-only comparison")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != binary.Size(WiredConfiguration{}) {
		t.Fatal("invalid backup size")
	}
	nodes := wiredInputNodes(t)
	before := nodes()
	dev, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Close()
	current, err := dev.ReadWiredConfiguration()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := binary.Write(&buf, binary.LittleEndian, current); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(before, nodes()) {
		t.Fatal("input changed")
	}
	if !bytes.Equal(buf.Bytes(), raw) {
		for i, b := range raw {
			if b != buf.Bytes()[i] {
				t.Fatalf("first mismatch at offset %d", i)
			}
		}
	}
	t.Logf("all %d bytes and %d input nodes match", len(raw), len(before))
}
