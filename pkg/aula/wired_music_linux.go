//go:build linux

package aula

import (
	"fmt"
	"time"
)

const streamBlocks = 8

// StreamRGBFrame shows a temporary RGB frame over the wired configuration
// interface using the driver's 04 20 transaction.
func (d *Device) StreamRGBFrame(colors []KeyColor) error {
	if len(colors) > streamBlocks*reportSize/4 {
		return fmt.Errorf("too many RGB entries: %d", len(colors))
	}
	var data [streamBlocks * reportSize]byte
	for i, key := range colors {
		copy(data[i*4:], []byte{key.LightIndex, key.R, key.G, key.B})
	}
	if usb, ok := d.transport.(*goUSBTransport); ok {
		previous := usb.dev.ControlTimeout
		usb.dev.ControlTimeout = 120 * time.Millisecond
		defer func() { usb.dev.ControlTimeout = previous }()
	}

	if err := d.streamControl(0x20, streamBlocks); err != nil {
		return fmt.Errorf("start RGB frame: %w", err)
	}
	for offset := 0; offset < len(data); offset += reportSize {
		report := [reportSize]byte(data[offset : offset+reportSize])
		if err := d.setFeatureReport(report); err != nil {
			return fmt.Errorf("RGB frame block %d: %w", offset/reportSize+1, err)
		}
		time.Sleep(2 * time.Millisecond)
	}
	if err := d.streamControl(0x02, 0); err != nil {
		return fmt.Errorf("apply RGB frame: %w", err)
	}
	return nil
}

func (d *Device) streamControl(command, blocks byte) error {
	time.Sleep(5 * time.Millisecond)
	if err := d.setFeatureReport([reportSize]byte{0x04, command, 8: blocks}); err != nil {
		return err
	}
	time.Sleep(5 * time.Millisecond)
	ack, err := d.getFeatureReport()
	if err != nil {
		return err
	}
	if ack[0] != 0x04 || ack[1] != command || ack[3] != 1 {
		return fmt.Errorf("%w: unexpected acknowledgment %x", ErrNoACK, ack[:4])
	}
	return nil
}
