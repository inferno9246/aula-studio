package aula

import (
	"testing"

	"github.com/inferno9246/aula-studio/internal/lcdimage"
)

type fakeLCD struct {
	Transport
	last          [reportSize]byte
	pages         int
	invalidPage   int
	wrongCapacity bool
}

func (*fakeLCD) InitLCD() error { return nil }

func (t *fakeLCD) SetFeatureReport(data [reportSize]byte) error {
	t.last = data
	return nil
}

func (t *fakeLCD) GetFeatureReport() ([reportSize]byte, error) {
	ack := t.last
	ack[3] = 1
	if t.wrongCapacity && ack[1] == 0x72 {
		ack[8]++
	}
	return ack, nil
}

func (t *fakeLCD) WriteLCDPage([]byte) error {
	t.pages++
	return nil
}

func (t *fakeLCD) ReadLCDAck() ([]byte, error) {
	ack := make([]byte, reportSize)
	if t.pages != t.invalidPage {
		copy(ack, []byte{0x01, 0x5a, 0x02, 0x00})
	}
	return ack, nil
}

func TestLCDUploadRequiresPageAndHeaderAcknowledgments(t *testing.T) {
	image := make([]byte, 16*lcdimage.PageSize)
	image[0] = 1
	for _, tc := range []struct {
		name  string
		fake  fakeLCD
		pages int
		apply bool
	}{
		{"confirmed", fakeLCD{}, 16, true},
		{"wrong page count", fakeLCD{wrongCapacity: true}, 0, false},
		{"corrupt page acknowledgment", fakeLCD{invalidPage: 2}, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lcd := tc.fake
			dev := Device{transport: &lcd}
			err := dev.UploadLCDImage(image, 1, nil)
			if lcd.pages != tc.pages || (err == nil) != tc.apply || (lcd.last[1] == 2) != tc.apply {
				t.Fatalf("pages = %d, last command = %02x, err = %v", lcd.pages, lcd.last[1], err)
			}
		})
	}
}
