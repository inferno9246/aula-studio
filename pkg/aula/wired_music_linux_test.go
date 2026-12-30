//go:build linux

package aula

import "testing"

type musicReports struct {
	recordingWiredReports
	reject bool
}

func (r *musicReports) GetFeatureReport() ([reportSize]byte, error) {
	r.readAt = append(r.readAt, len(r.sent))
	if r.reject {
		return [reportSize]byte{}, nil
	}
	return [reportSize]byte{4, r.sent[len(r.sent)-1][1], 0, 1}, nil
}

func TestWiredMusicFramesUseExactRGBAndRequireStartACK(t *testing.T) {
	keys := []KeyColor{{1, 0x29, 0x6b, 0xdf}, {KeyW, 0xc8, 0x50, 0x03}}
	recorder := &musicReports{}
	dev := &Device{transport: recorder}
	if err := dev.StreamRGBFrame(keys); err != nil {
		t.Fatal(err)
	}
	want := make([][reportSize]byte, 10)
	want[0] = [reportSize]byte{4, 0x20, 8: 8}
	want[1] = [reportSize]byte{1, 0x29, 0x6b, 0xdf, KeyW, 0xc8, 0x50, 0x03}
	want[9] = [reportSize]byte{4, 2}
	checkWiredReports(t, &recorder.recordingWiredReports, want, []int{1, 10})

	rejected := &musicReports{reject: true}
	dev.transport = rejected
	if err := dev.StreamRGBFrame(keys); err == nil {
		t.Fatal("accepted a missing start acknowledgment")
	}
	checkWiredReports(t, &rejected.recordingWiredReports, want[:1], []int{1})
}
