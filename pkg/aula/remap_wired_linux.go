//go:build linux

package aula

import (
	"fmt"
	"time"
)

func (d *Device) readRemapReport(fn bool) ([remapBufSize]byte, error) {
	var data [remapBufSize]byte
	command := byte(0x10)
	if fn {
		command = 0x26
	}
	if err := d.readStoredTable(command, data[:]); err != nil {
		return data, err
	}
	if data[remapBufSize-2] != 0xaa || data[remapBufSize-1] != 0x55 {
		return data, fmt.Errorf("tabla de teclas USB sin marcador válido")
	}
	return data, nil
}

// ReadKeyRemaps reads all nonempty slots in the requested physical layer.
func (d *Device) ReadKeyRemaps(fn bool) ([]KeyRemap, error) {
	data, err := d.readRemapReport(fn)
	if err != nil {
		return nil, err
	}
	var remaps []KeyRemap
	for index := 1; index*4+3 < remapBufSize-2; index++ {
		offset := index * 4
		if data[offset] != 0 {
			remaps = append(remaps, KeyRemap{SourceIndex: uint8(index), Action: RemapAction(data[offset]), Param1: data[offset+1], Param2: data[offset+2], Param3: data[offset+3]})
		}
	}
	return remaps, nil
}

// PatchKeyRemaps changes only the specified slots, preserving every other byte
// in the stored layer. A RemapNone slot restores the default action.
func (d *Device) PatchKeyRemaps(remaps []KeyRemap, fn bool) error {
	for _, remap := range remaps {
		if remap.SourceIndex == 0 || int(remap.SourceIndex)*4+3 >= remapBufSize-2 {
			return fmt.Errorf("posición de tecla inválida: %d", remap.SourceIndex)
		}
		if remap.Action == RemapNone && (remap.Param1 != 0 || remap.Param2 != 0 || remap.Param3 != 0) {
			return fmt.Errorf("el restablecimiento de una tecla debe usar cuatro bytes en cero")
		}
	}
	original, err := d.readRemapReport(fn)
	if err != nil {
		return err
	}
	desired := original
	for _, remap := range remaps {
		offset := int(remap.SourceIndex) * 4
		copy(desired[offset:], []byte{byte(remap.Action), remap.Param1, remap.Param2, remap.Param3})
	}
	if desired == original {
		return nil
	}
	return d.writeRemapReport(desired, fn)
}

func (d *Device) writeRemapReport(data [remapBufSize]byte, fn bool) error {
	time.Sleep(configurationReadPause)
	command := byte(0x11)
	if fn {
		command = 0x27
	}
	if err := d.wiredCommandACK([reportSize]byte{4, 0x18}); err != nil {
		return err
	}
	if err := d.wiredCommandACK([reportSize]byte{4, command, 8: 9}); err != nil {
		return err
	}
	if err := d.sendMultiPacket(data[:], true); err != nil {
		return err
	}
	if err := d.wiredCommandACK([reportSize]byte{4, 2}); err != nil {
		return err
	}
	if err := d.sendCommand([]byte{4, 0xf0}, true); err != nil {
		return err
	}
	verified, err := d.readRemapReport(fn)
	if err != nil {
		return fmt.Errorf("confirmar capa escrita: %w", err)
	}
	if verified != data {
		return fmt.Errorf("la capa leída difiere de la tabla enviada")
	}
	return nil
}
