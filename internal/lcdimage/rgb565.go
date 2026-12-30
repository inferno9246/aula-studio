package lcdimage

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
)

// PrepareGIF builds the exact frames shown in the preview and the native TFT
// buffer. Call ReadGIF first to validate and decode the source file.
func PrepareGIF(file *gif.GIF) ([]*image.RGBA, []byte, error) {
	if file == nil || file.Config.Width != Width || file.Config.Height != Height {
		return nil, nil, fmt.Errorf("se requiere un GIF de %d × %d", Width, Height)
	}
	count := len(file.Image)
	if count == 0 || count > MaxFrames || count != len(file.Delay) {
		return nil, nil, fmt.Errorf("se requieren entre 1 y %d fotogramas con sus tiempos", MaxFrames)
	}
	imageSize := HeaderSize + count*FrameSize
	data := bytes.Repeat([]byte{0xff}, ((imageSize+PageSize-1)/PageSize)*PageSize)
	data[0] = byte(count)

	bounds := image.Rect(0, 0, Width, Height)
	background := image.NewUniform(color.Black)
	composite := image.NewRGBA(bounds)
	draw.Draw(composite, bounds, background, image.Point{}, draw.Src)
	frames := make([]*image.RGBA, 0, count)
	for i, layer := range file.Image {
		if layer == nil || !layer.Bounds().In(bounds) {
			return nil, nil, fmt.Errorf("el fotograma %d excede el área del TFT", i+1)
		}
		var disposal byte
		if i < len(file.Disposal) {
			disposal = file.Disposal[i]
		}

		var previous *image.RGBA
		if disposal == gif.DisposalPrevious {
			previous = image.NewRGBA(bounds)
			copy(previous.Pix, composite.Pix)
		}
		draw.Draw(composite, layer.Bounds(), layer, layer.Bounds().Min, draw.Over)
		frame := image.NewRGBA(bounds)
		copy(frame.Pix, composite.Pix)
		frames = append(frames, frame)
		data[1+i] = GIFDelayTicks(file.Delay[i])
		frameOffset := HeaderSize + i*FrameSize
		for j := 0; j < Width*Height; j++ {
			r, g, b := frame.Pix[4*j], frame.Pix[4*j+1], frame.Pix[4*j+2]
			pixel := uint16(r>>3)<<11 | uint16(g>>2)<<5 | uint16(b>>3)
			binary.LittleEndian.PutUint16(data[frameOffset+2*j:], pixel)
		}
		switch disposal {
		case gif.DisposalPrevious:
			composite = previous
		case gif.DisposalBackground:
			draw.Draw(composite, layer.Bounds(), background, image.Point{}, draw.Src)
		}
	}
	return frames, data, nil
}
