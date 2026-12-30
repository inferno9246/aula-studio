package lcdimage

import (
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"testing"
)

func TestPrepareGIFUsesCompositedFramesAndTFTDelays(t *testing.T) {
	bounds := image.Rect(0, 0, Width, Height)
	palette := color.Palette{color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}}
	base := image.NewPaletted(bounds, palette)
	blue := image.NewPaletted(image.Rect(1, 1, 2, 2), palette)
	blue.Pix[0] = 1
	red := image.NewPaletted(image.Rect(2, 2, 3, 3), palette)
	file := &gif.GIF{
		Config:   image.Config{Width: Width, Height: Height},
		Image:    []*image.Paletted{base, blue, red},
		Delay:    []int{21, 0, 600},
		Disposal: []byte{gif.DisposalNone, gif.DisposalPrevious, gif.DisposalNone},
	}
	frames, data, err := PrepareGIF(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(data); err != nil {
		t.Fatal(err)
	}
	if data[0] != 3 || data[1] != 105 || data[2] != 1 || data[3] != 255 {
		t.Fatalf("wrong number of frames or timing: %x", data[:4])
	}
	for i, expected := range []uint16{0xf800, 0x001f, 0xf800} {
		offset := HeaderSize + i*FrameSize + 2*(Width+1)
		if actual := binary.LittleEndian.Uint16(data[offset:]); actual != expected {
			t.Errorf("frame %d: received RGB565 %x, want %x", i+1, actual, expected)
		}
	}
	if frames[1].RGBAAt(1, 1).B != 255 || frames[2].RGBAAt(1, 1).R != 255 {
		t.Fatal("preview does not show the composited frames")
	}
}
