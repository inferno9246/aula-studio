//go:build linux

package aula

import (
	"encoding/binary"
	"errors"
	"fmt"
	"time"
)

const configurationReadPause = 2500 * time.Millisecond

// WiredConfiguration holds a byte-for-byte backup of the stored settings,
// both key layers, and the macro table. Reserved bytes are preserved.
type WiredConfiguration struct {
	Settings    [reportSize]byte
	NormalRemap [remapBufSize]byte
	FnRemap     [remapBufSize]byte
	Macros      [48 * reportSize]byte
}

// ReadWiredConfiguration reads the stored configuration without changing it.
// The firmware needs time to return to its idle state after a table read.
// Use an exclusive Device connection for the duration of the snapshot.
func (d *Device) ReadWiredConfiguration() (WiredConfiguration, error) {
	var config WiredConfiguration
	tables := []struct {
		command byte
		data    []byte
	}{
		{0x16, config.Settings[:]},
		{0x10, config.NormalRemap[:]},
		{0x26, config.FnRemap[:]},
		{0x14, config.Macros[:]},
	}
	for _, table := range tables {
		if err := d.readStoredTable(table.command, table.data); err != nil {
			return WiredConfiguration{}, fmt.Errorf("leer tabla USB %02x: %w", table.command, err)
		}
	}
	for _, table := range [][]byte{config.Settings[:], config.NormalRemap[:], config.FnRemap[:]} {
		if table[len(table)-2] != 0xaa || table[len(table)-1] != 0x55 {
			return WiredConfiguration{}, errors.New("la tabla USB no contiene el marcador AA 55")
		}
	}
	if config.Settings[0] != 0 || config.Settings[1] != 1 {
		return WiredConfiguration{}, errors.New("la tabla de ajustes USB tiene un encabezado desconocido")
	}
	return config, nil
}

func (d *Device) readStoredTable(command byte, data []byte) error {
	transport, ok := d.transport.(*goUSBTransport)
	if !ok {
		return errors.New("la lectura de configuración requiere el teclado conectado por cable")
	}
	previousTimeout := transport.dev.ControlTimeout
	transport.dev.ControlTimeout = 350 * time.Millisecond
	defer func() { transport.dev.ControlTimeout = previousTimeout }()
	// At shorter intervals the firmware can skip the header acknowledgment.
	time.Sleep(configurationReadPause)
	return readConfigurationTable(transport, command, data)
}

func readConfigurationTable(transport wiredReadTransport, command byte, data []byte) (err error) {
	blocks := len(data) / reportSize
	if err := transport.SetFeatureReport([reportSize]byte{4, command, 8: byte(blocks)}); err != nil {
		return err
	}
	time.Sleep(5 * time.Millisecond)
	ack, err := readWiredReport(transport)
	if err != nil {
		return err
	}
	if ack[0] != 4 || ack[1] != command || ack[3] != 1 || int(ack[8]) != blocks {
		return fmt.Errorf("confirmación de lectura inválida: %x", ack[:12])
	}

	var checksum uint32
	defer func() {
		if closeErr := finishConfigurationRead(transport, checksum); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()
	// Unlike the RGB query, these flash-backed reads produce an additional
	// report. Its bytes participate in the closing checksum and lie beyond
	// the requested table.
	for block := 0; block <= blocks; block++ {
		time.Sleep(15 * time.Millisecond)
		report, readErr := readWiredReport(transport)
		if readErr != nil {
			return fmt.Errorf("bloque %d: %w", block+1, readErr)
		}
		for _, value := range report {
			checksum += uint32(value)
		}
		if block < blocks {
			copy(data[block*reportSize:], report[:])
		}
	}
	return nil
}

func finishConfigurationRead(transport wiredReadTransport, checksum uint32) error {
	if err := transport.SetFeatureReport([reportSize]byte{4, 2}); err != nil {
		return err
	}
	time.Sleep(50 * time.Millisecond)
	ack, err := readWiredReport(transport)
	if err != nil {
		return err
	}
	if ack[0] != 4 || ack[1] != 2 || ack[3] != 1 {
		return fmt.Errorf("confirmación de cierre inválida: %x", ack[:8])
	}
	if reported := binary.LittleEndian.Uint32(ack[4:8]); reported != checksum {
		return fmt.Errorf("suma USB incorrecta: recibida %d, calculada %d", reported, checksum)
	}
	return nil
}
