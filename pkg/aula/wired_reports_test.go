package aula

import (
	"slices"
	"testing"
	"time"
)

type recordingWiredReports struct {
	Transport
	sent   [][reportSize]byte
	readAt []int
}

func (r *recordingWiredReports) SetFeatureReport(report [reportSize]byte) error {
	r.sent = append(r.sent, report)
	return nil
}

func (r *recordingWiredReports) GetFeatureReport() ([reportSize]byte, error) {
	r.readAt = append(r.readAt, len(r.sent))
	return [reportSize]byte{}, nil
}

func checkWiredReports(t *testing.T, recorder *recordingWiredReports, expected [][reportSize]byte, readAt []int) {
	t.Helper()
	if len(recorder.sent) != len(expected) {
		t.Fatalf("sent %d reports, want %d", len(recorder.sent), len(expected))
	}
	for index, report := range recorder.sent {
		if report != expected[index] {
			t.Errorf("report %d: got %x, want %x", index+1, report, expected[index])
		}
	}
	if !slices.Equal(recorder.readAt, readAt) {
		t.Errorf("readbacks at %v, want %v", recorder.readAt, readAt)
	}
}

func TestWiredClockReports(t *testing.T) {
	recorder := &recordingWiredReports{}
	device := &Device{transport: recorder}
	if err := device.SyncClock(time.Date(2026, 12, 17, 10, 23, 13, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	checkWiredReports(t, recorder, [][reportSize]byte{
		{0x04, 0x18}, {0x04, 0x28, 8: 1},
		{0, 1, 0x5a, 26, 12, 17, 10, 23, 13, 0, 4, 62: 0xaa, 0x55},
		{0x04, 0x02},
	}, []int{1, 2, 3, 4})
}

func TestWiredLightingReports(t *testing.T) {
	recorder := &recordingWiredReports{}
	device := &Device{transport: recorder}
	cfg := LightingConfig{Mode: ModeScrolling, R: 0x10, G: 0x20, B: 0x30, Brightness: 4, Speed: 2, Direction: 1, Colorful: true}
	if err := device.SetLighting(cfg); err != nil {
		t.Fatal(err)
	}
	checkWiredReports(t, recorder, [][reportSize]byte{
		{0x04, 0x18}, {0x04, 0x13, 8: 1},
		{10, 0x10, 0x20, 0x30, 8: 1, 4, 2, 1, 14: 0xaa, 0x55},
		{0x04, 0x02}, {0x04, 0xf0},
	}, []int{1, 2, 4})
}

func TestWiredPerKeyReports(t *testing.T) {
	recorder := &recordingWiredReports{}
	device := &Device{transport: recorder}
	if err := device.SetPerKeyRGB([]KeyColor{{LightIndex: KeyEsc, R: 0x80, G: 0x21, B: 0x53}}, 5); err != nil {
		t.Fatal(err)
	}
	checkWiredReports(t, recorder, [][reportSize]byte{
		{0x04, 0x18}, {0x04, 0x13, 8: 1}, {0x80, 9: 5, 14: 0xaa, 0x55},
		{0x04, 0x02}, {0x04, 0xf0},
		{0x04, 0x18}, {0x04, 0x23, 8: 9},
		{4: 1, 0x80, 0x21, 0x53}, {}, {}, {}, {}, {}, {}, {}, {62: 0xaa, 0x55},
		{0x04, 0x02}, {0x04, 0xf0},
	}, []int{1, 2, 4, 6, 7, 16, 17, 18})
}
