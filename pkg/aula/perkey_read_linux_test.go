//go:build linux

package aula

import (
	"strings"
	"testing"
)

type rgbReadFixture struct {
	sent  [][reportSize]byte
	reads int
	short bool
}

func (f *rgbReadFixture) SetFeatureReport(report [reportSize]byte) error {
	f.sent = append(f.sent, report)
	return nil
}

func (f *rgbReadFixture) readFeatureReport() ([reportSize]byte, int, error) {
	if len(f.sent) == 2 {
		return [reportSize]byte{0x04, 0x02, 0, 1}, reportSize, nil
	}
	call := f.reads
	f.reads++
	if call == 0 {
		return [reportSize]byte{0x04, 0xf5, 0, 1, 8: 9}, reportSize, nil
	}
	var block [reportSize]byte
	for offset := 0; offset < len(block); offset += 4 {
		index := (call-1)*reportSize/4 + offset/4
		copy(block[offset:], []byte{byte(index), 0x37, 0, 0x5f})
	}
	if f.short {
		return block, reportSize - 1, nil
	}
	return block, reportSize, nil
}

func TestReadPerKeyRGBTransaction(t *testing.T) {
	fixture := &rgbReadFixture{}
	colors, err := readPerKeyRGB(fixture)
	if err != nil {
		t.Fatal(err)
	}
	if len(colors) != 144 || colors[KeyW] != (KeyColor{LightIndex: KeyW, R: 0x37, B: 0x5f}) {
		t.Fatalf("unexpected RGB table: %v", colors)
	}
	if len(fixture.sent) != 2 || fixture.sent[0] != ([reportSize]byte{0x04, 0xf5, 8: 9}) || fixture.sent[1] != ([reportSize]byte{0x04, 0x02}) {
		t.Fatalf("unexpected reports: %x", fixture.sent)
	}
}

func TestReadPerKeyRGBRejectsPartialFrameAndCloses(t *testing.T) {
	fixture := &rgbReadFixture{short: true}
	colors, err := readPerKeyRGB(fixture)
	if err == nil || !strings.Contains(err.Error(), "63 bytes") || colors != nil {
		t.Fatalf("got colors %v and error %v", colors, err)
	}
	if len(fixture.sent) != 2 || fixture.sent[1] != ([reportSize]byte{0x04, 0x02}) {
		t.Fatalf("read not closed: %x", fixture.sent)
	}
}
