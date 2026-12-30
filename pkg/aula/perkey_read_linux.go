//go:build linux

package aula

import (
	"errors"
	"fmt"
	"time"
)

const rgbReadBlocks = 9

type wiredReadTransport interface {
	SetFeatureReport([reportSize]byte) error
	readFeatureReport() ([reportSize]byte, int, error)
}

// ReadPerKeyRGB samples the current colors over the wired USB connection.
// The table includes reserved positions. Use the keyboard layout for visible keys.
func (d *Device) ReadPerKeyRGB() ([]KeyColor, error) {
	transport, ok := d.transport.(*goUSBTransport)
	if !ok {
		return nil, errors.New("la lectura RGB requiere el teclado conectado por cable")
	}
	previousTimeout := transport.dev.ControlTimeout
	transport.dev.ControlTimeout = 350 * time.Millisecond
	defer func() { transport.dev.ControlTimeout = previousTimeout }()
	return readPerKeyRGB(transport)
}

func readPerKeyRGB(transport wiredReadTransport) (colors []KeyColor, err error) {
	query := [reportSize]byte{0x04, 0xf5, 8: rgbReadBlocks}
	if err := transport.SetFeatureReport(query); err != nil {
		return nil, fmt.Errorf("solicitar colores RGB: %w", err)
	}
	time.Sleep(5 * time.Millisecond)
	ack, err := readWiredReport(transport)
	if err != nil {
		return nil, fmt.Errorf("leer confirmación RGB: %w", err)
	}
	if ack[0] != 0x04 || ack[1] != 0xf5 || ack[3] != 1 {
		return nil, fmt.Errorf("el teclado no confirmó la consulta RGB: %x", ack[:4])
	}
	defer func() {
		if closeErr := closeRGBRead(transport); closeErr != nil {
			colors = nil
			err = errors.Join(err, fmt.Errorf("cerrar la consulta RGB: %w", closeErr))
		}
	}()
	if ack[8] != rgbReadBlocks {
		return nil, fmt.Errorf("la consulta RGB anunció %d bloques, se esperaban %d", ack[8], rgbReadBlocks)
	}

	colors = make([]KeyColor, 0, rgbReadBlocks*reportSize/4)
	for block := 0; block < rgbReadBlocks; block++ {
		time.Sleep(3 * time.Millisecond)
		report, err := readWiredReport(transport)
		if err != nil {
			return nil, fmt.Errorf("leer bloque RGB %d: %w", block+1, err)
		}
		for offset := 0; offset < len(report); offset += 4 {
			index := report[offset]
			if int(index) != len(colors) {
				return nil, fmt.Errorf("posición RGB %d recibida, se esperaba %d", index, len(colors))
			}
			colors = append(colors, KeyColor{LightIndex: index, R: report[offset+1], G: report[offset+2], B: report[offset+3]})
		}
	}
	return colors, nil
}

func closeRGBRead(transport wiredReadTransport) error {
	// The official driver ends a read with 04 02. There is no settings or flash payload.
	if err := transport.SetFeatureReport([reportSize]byte{0x04, 0x02}); err != nil {
		return err
	}
	time.Sleep(cmdDelay)
	ack, err := readWiredReport(transport)
	if err != nil {
		return err
	}
	if ack[0] != 0x04 || ack[1] != 0x02 || ack[3] != 1 {
		return fmt.Errorf("el teclado no confirmó el cierre: %x", ack[:4])
	}
	return nil
}

func readWiredReport(transport wiredReadTransport) ([reportSize]byte, error) {
	report, size, err := transport.readFeatureReport()
	if err == nil && size != reportSize {
		err = fmt.Errorf("reporte USB de %d bytes, se esperaban %d", size, reportSize)
	}
	return report, err
}
