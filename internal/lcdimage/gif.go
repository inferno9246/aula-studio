package lcdimage

import (
	"bytes"
	"fmt"
	"image/gif"
	"io"
)

// ReadGIF decodes a bounded GIF for the F108 Pro editor. Inspect the logical
// canvas and frame count before allocating any decoded frames.
func ReadGIF(input io.Reader) (*gif.GIF, error) {
	file, _, err := ReadGIFSource(input)
	return file, err
}

// ReadGIFSource also retains the exact source bytes for a local upload backup.
func ReadGIFSource(input io.Reader) (*gif.GIF, []byte, error) {
	const maxFileBytes = 16 << 20
	data, err := io.ReadAll(io.LimitReader(input, maxFileBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if len(data) > maxFileBytes {
		return nil, nil, fmt.Errorf("el GIF supera 16 MB")
	}
	cfg, err := gif.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, nil, fmt.Errorf("GIF inválido: %w", err)
	}
	if cfg.Width != Width || cfg.Height != Height {
		return nil, nil, fmt.Errorf("el GIF mide %d × %d. La pantalla requiere %d × %d", cfg.Width, cfg.Height, Width, Height)
	}
	if err := CheckGIFFrameLimit(data, MaxFrames); err != nil {
		return nil, nil, err
	}
	file, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return nil, nil, fmt.Errorf("no se pudieron leer los fotogramas: %w", err)
	}
	return file, data, nil
}

// CheckGIFFrameLimit inspects image descriptors before decoding the GIF.
func CheckGIFFrameLimit(data []byte, maxFrames int) error {
	const logicalEnd = 13
	if len(data) < logicalEnd {
		return io.ErrUnexpectedEOF
	}
	r := bytes.NewReader(data[logicalEnd:])
	if err := skipGIFColorTable(r, data[10]); err != nil {
		return err
	}
	var count int
	for {
		tag, err := r.ReadByte()
		if err != nil {
			return err
		}
		switch tag {
		case 0x21: // Extension label, then its data blocks.
			if _, err := r.ReadByte(); err != nil {
				return err
			}
		case 0x2c: // Image descriptor, optional palette, LZW code size.
			count++
			if count > maxFrames {
				return fmt.Errorf("el GIF supera el límite de %d fotogramas", maxFrames)
			}
			var imageDescriptor [9]byte
			if _, err := io.ReadFull(r, imageDescriptor[:]); err != nil {
				return err
			}
			if err := skipGIFColorTable(r, imageDescriptor[8]); err != nil {
				return err
			}
			if _, err := r.ReadByte(); err != nil {
				return err
			}
		case 0x3b:
			if count == 0 {
				return fmt.Errorf("el GIF no contiene fotogramas")
			}
			return nil
		default:
			return fmt.Errorf("bloque GIF inesperado: %02x", tag)
		}
		for {
			n, err := r.ReadByte()
			if err != nil {
				return err
			}
			if n == 0 {
				break
			}
			if err := skipGIFBytes(r, int(n)); err != nil {
				return err
			}
		}
	}
}

func skipGIFColorTable(r *bytes.Reader, flags byte) error {
	if flags&0x80 == 0 {
		return nil
	}
	return skipGIFBytes(r, 3*(1<<(1+(flags&7))))
}

func skipGIFBytes(r *bytes.Reader, count int) error {
	if count > r.Len() {
		return io.ErrUnexpectedEOF
	}
	_, err := r.Seek(int64(count), io.SeekCurrent)
	return err
}
