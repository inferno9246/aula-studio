package lcdimage

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"strings"
	"testing"
)

func TestReadGIFRejectsAnAnimationBeyondTheTFTLimit(t *testing.T) {
	frame := image.NewPaletted(image.Rect(0, 0, Width, Height), color.Palette{color.Black, color.White})
	for _, count := range []int{1, MaxFrames + 1} {
		file := &gif.GIF{Image: make([]*image.Paletted, count), Delay: make([]int, count)}
		for i := range file.Image {
			file.Image[i], file.Delay[i] = frame, 12
		}
		var data bytes.Buffer
		if err := gif.EncodeAll(&data, file); err != nil {
			t.Fatal(err)
		}
		decoded, err := ReadGIF(&data)
		if count == 1 {
			if err != nil || len(decoded.Image) != 1 {
				t.Fatalf("one valid frame was rejected: %v", err)
			}
		} else if err == nil || !strings.Contains(err.Error(), "141") {
			t.Fatalf("too many GIF frames: got %v", err)
		}
	}
}
