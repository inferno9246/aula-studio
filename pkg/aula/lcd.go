package aula

import (
	"bytes"
	"fmt"
	"time"

	"github.com/inferno9246/aula-studio/internal/lcdimage"
)

const (
	lcdInterfaceID = 2 // Interface 2: LCD data (usage page 0xFF68).
	lcdOutEP       = 3 // EP 3 OUT: interrupt OUT for data pages.
	lcdInEP        = 4 // EP 4 IN: interrupt IN for acknowledgments.
)

// UploadLCDImage uploads a raw LCD image buffer to the keyboard.
//
// The buffer must be pre-built in the keyboard's native format:
//   - 256-byte header (byte[0]=frame count, byte[1..N]=per-frame delay, rest 0xFF)
//   - RGB565 pixel data (240x135x2 = 64800 bytes per frame)
//   - Padded to a multiple of 4096 bytes
//
// Use cmd/mkimage to generate test images, or build the buffer programmatically.
//
// The F108 Pro supports only image slot 1.
//
// If progress is non-nil, it is called after each page with (pagesSent, totalPages).
func (d *Device) UploadLCDImage(buf []byte, imageNumber uint8, progress func(sent, total int)) error {
	if err := lcdimage.Validate(buf); err != nil {
		return err
	}
	if imageNumber != 1 {
		return fmt.Errorf("LCD image slot %d is invalid for the F108 Pro, expected 1", imageNumber)
	}

	if err := d.transport.InitLCD(); err != nil {
		return fmt.Errorf("LCD init: %w", err)
	}

	pageCount := len(buf) / lcdimage.PageSize

	// Step 1: Begin (Feature Report on interface 3).
	if err := d.lcdControl([]byte{0x04, 0x18}); err != nil {
		return fmt.Errorf("begin: %w", err)
	}

	// Step 2: Image header 04 72 (Feature Report on interface 3).
	hdr := make([]byte, 64)
	hdr[0] = 0x04
	hdr[1] = 0x72
	hdr[2] = imageNumber
	hdr[8] = byte(pageCount & 0xFF)
	hdr[9] = byte((pageCount >> 8) & 0xFF)
	if err := d.lcdControl(hdr); err != nil {
		return fmt.Errorf("image header: %w", err)
	}

	// Step 3: Send data pages via the LCD data interface.
	for i := 0; i < pageCount; i++ {
		page := buf[i*lcdimage.PageSize : (i+1)*lcdimage.PageSize]

		if err := d.transport.WriteLCDPage(page); err != nil {
			return fmt.Errorf("page %d/%d write: %w", i+1, pageCount, err)
		}

		ack, err := d.transport.ReadLCDAck()
		if err != nil {
			return fmt.Errorf("page %d/%d acknowledgment: %w", i+1, pageCount, err)
		}
		if len(ack) != reportSize || !bytes.HasPrefix(ack, []byte{0x01, 0x5a, 0x02, 0x00}) {
			return fmt.Errorf("page %d/%d: unexpected acknowledgment (%d bytes)", i+1, pageCount, len(ack))
		}

		if progress != nil {
			progress(i+1, pageCount)
		}
	}

	// Step 4: Apply (Feature Report on interface 3).
	if err := d.lcdControl([]byte{0x04, 0x02}); err != nil {
		return fmt.Errorf("apply: %w", err)
	}

	return nil
}

func (d *Device) lcdControl(payload []byte) error {
	if err := d.sendCommand(payload, false); err != nil {
		return err
	}
	ack, err := d.getFeatureReport()
	if err != nil {
		return err
	}
	if ack[0] != payload[0] || ack[1] != payload[1] || ack[3] != 1 {
		return fmt.Errorf("unexpected LCD control acknowledgment: %x", ack[:4])
	}
	if payload[1] == 0x72 && (ack[2] != payload[2] || !bytes.Equal(ack[8:10], payload[8:10])) {
		return fmt.Errorf("the keyboard acknowledged a different LCD slot or page count")
	}
	time.Sleep(cmdDelay)
	return nil
}
