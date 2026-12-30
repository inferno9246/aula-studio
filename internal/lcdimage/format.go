// Package lcdimage defines the native image format of the F108 Pro TFT.
package lcdimage

import "fmt"

const (
	Width      = 240
	Height     = 135
	FrameSize  = Width * Height * 2 // RGB565
	HeaderSize = 256
	PageSize   = 4096
	MaxFrames  = 141 // The next region of flash contains the built-in menu graphics.
)

// GIFDelayTicks converts GIF centiseconds into the TFT's 2 ms delay units.
// The single-byte field represents delays between 2 and 510 milliseconds.
func GIFDelayTicks(centiseconds int) byte {
	return byte(max(1, min(51, max(0, centiseconds))*5))
}

// Validate checks the frame count and the exact page count before any USB transfer.
func Validate(data []byte) error {
	if len(data) < HeaderSize {
		return fmt.Errorf("LCD image must contain a %d-byte header", HeaderSize)
	}
	frames := int(data[0])
	if frames < 1 || frames > MaxFrames {
		return fmt.Errorf("LCD image has %d frames, expected 1–%d", frames, MaxFrames)
	}
	size := HeaderSize + frames*FrameSize
	pageBytes := (size + PageSize - 1) / PageSize * PageSize
	if len(data) != pageBytes {
		return fmt.Errorf("LCD image with %d frames requires exactly %d bytes including padding, got %d", frames, pageBytes, len(data))
	}
	return nil
}
