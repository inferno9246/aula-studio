//go:build linux

package aula

import (
	"encoding/binary"
	"fmt"
	"slices"
	"time"
)

// ReadWiredMacros retrieves the ordered macro slots from the keyboard.
func (d *Device) ReadWiredMacros() ([][]MacroEvent, error) {
	var data [48 * reportSize]byte
	if err := d.readStoredTable(0x14, data[:]); err != nil {
		return nil, err
	}
	return decodeWiredMacros(data[:])
}

func decodeWiredMacros(data []byte) ([][]MacroEvent, error) {
	if len(data) < 400 {
		return nil, fmt.Errorf("tabla de macros incompleta")
	}
	var macros [][]MacroEvent
	empty := false
	previousEnd := 400
	for slot := 0; slot < 100; slot++ {
		offset := int(binary.LittleEndian.Uint32(data[4*slot:]))
		if offset == 0 || uint32(offset) == 0xffffffff {
			empty = true
			continue
		}
		if empty || offset < previousEnd || offset > len(data)-8 {
			return nil, fmt.Errorf("ranura de macro %d no compatible", slot+1)
		}
		count := int(binary.LittleEndian.Uint16(data[offset:]))
		end := offset + 8 + count*4
		if count == 0 || end > len(data) {
			return nil, fmt.Errorf("macro %d incompleta", slot+1)
		}
		events := make([]MacroEvent, count)
		for i := range events {
			copy(events[i][:], data[offset+8+i*4:])
		}
		macros = append(macros, events)
		previousEnd = end
	}
	if _, err := BuildMacroTable(macros); err != nil {
		return nil, fmt.Errorf("tabla de macros del Aula: %w", err)
	}
	return macros, nil
}

func wiredMacroPayload(macros [][]MacroEvent) ([]byte, error) {
	table, err := BuildMacroTable(macros)
	if err != nil {
		return nil, err
	}
	count := len(macros)
	for _, events := range macros {
		count += len(events)
	}
	if count*8 > 2700 {
		return nil, fmt.Errorf("la tabla supera el límite de macros por USB")
	}
	blocks := (len(table)+reportSize-1)/reportSize + 1
	if blocks > 48 {
		return nil, fmt.Errorf("la tabla supera el espacio de macros USB")
	}
	payload := make([]byte, blocks*reportSize)
	copy(payload, table)
	payload[len(payload)-2], payload[len(payload)-1] = 0xaa, 0x55
	return payload, nil
}

// SetWiredMacros replaces the library only if its ordered slots still match
// the previous read. Removing slots must preserve all referenced macros.
func (d *Device) SetWiredMacros(previous, desired [][]MacroEvent) error {
	payload, err := wiredMacroPayload(desired)
	if err != nil {
		return err
	}
	current, err := d.ReadWiredMacros()
	if err != nil {
		return err
	}
	if !slices.EqualFunc(current, previous, slices.Equal[[]MacroEvent]) {
		return fmt.Errorf("las macros del Aula cambiaron; vuelve a leer la biblioteca")
	}
	if slices.EqualFunc(current, desired, slices.Equal[[]MacroEvent]) {
		return nil
	}
	if len(desired) < len(current) {
		for _, fn := range []bool{false, true} {
			keys, err := d.ReadKeyRemaps(fn)
			if err != nil {
				return err
			}
			for _, key := range keys {
				if key.Action != RemapMacro {
					continue
				}
				slot := int(key.Param1)
				if slot >= len(desired) || slot >= len(current) || !slices.Equal(current[slot], desired[slot]) {
					return fmt.Errorf("la tecla %d referencia una macro que cambiaría de ranura; quita su asignación primero", key.SourceIndex)
				}
			}
		}
	}
	if err := d.writeWiredMacroPayload(payload); err != nil {
		return err
	}
	verified, err := d.ReadWiredMacros()
	if err != nil {
		return fmt.Errorf("confirmar macros enviadas: %w", err)
	}
	if !slices.EqualFunc(verified, desired, slices.Equal[[]MacroEvent]) {
		return fmt.Errorf("la biblioteca leída difiere de las macros enviadas")
	}
	return nil
}

func (d *Device) writeWiredMacroPayload(payload []byte) error {
	time.Sleep(configurationReadPause)
	if err := d.wiredCommandACK([reportSize]byte{4, 0x19}); err != nil {
		return err
	}
	if err := d.wiredCommandACK([reportSize]byte{4, 0x15, 8: byte(len(payload) / reportSize)}); err != nil {
		return err
	}
	if err := d.sendMultiPacket(payload, true); err != nil {
		return err
	}
	return d.wiredCommandACK([reportSize]byte{4, 2})
}
