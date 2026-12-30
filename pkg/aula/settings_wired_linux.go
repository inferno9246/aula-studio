//go:build linux

package aula

import (
	"fmt"
	"time"
)

// FunctionSettings describes the configurable fields in the USB settings report.
type FunctionSettings struct {
	Sleep, Response                   uint8
	BlockAltTab, BlockAltF4, BlockWin bool
	FnToggle                          bool
}

func decodeFunctionSettings(data [reportSize]byte) (FunctionSettings, error) {
	if data[0] != 0 || data[1] != 1 || data[62] != 0xaa || data[63] != 0x55 {
		return FunctionSettings{}, fmt.Errorf("formato de ajustes USB desconocido")
	}
	for _, value := range data[2:6] {
		if value > 1 {
			return FunctionSettings{}, fmt.Errorf("valor de bloqueo o Fn desconocido: %d", value)
		}
	}
	settings := FunctionSettings{
		Sleep: data[6], Response: data[8], BlockAltTab: data[2] == 1,
		BlockAltF4: data[3] == 1, BlockWin: data[4] == 1, FnToggle: data[5] == 1,
	}
	return settings, settings.validate()
}

func (s FunctionSettings) validate() error {
	if s.Sleep > 3 || s.Response < 1 || s.Response > 5 {
		return fmt.Errorf("nivel de reposo o respuesta fuera de rango")
	}
	return nil
}

func (s FunctionSettings) report(original [reportSize]byte) [reportSize]byte {
	for i, enabled := range []bool{s.BlockAltTab, s.BlockAltF4, s.BlockWin, s.FnToggle} {
		original[2+i] = 0
		if enabled {
			original[2+i] = 1
		}
	}
	original[6], original[8] = s.Sleep, s.Response
	return original
}

func (d *Device) readSettingsReport() ([reportSize]byte, error) {
	var data [reportSize]byte
	if err := d.readStoredTable(0x16, data[:]); err != nil {
		return data, err
	}
	return data, nil
}

// ReadFunctionSettings retrieves the current wired device settings.
func (d *Device) ReadFunctionSettings() (FunctionSettings, error) {
	data, err := d.readSettingsReport()
	if err != nil {
		return FunctionSettings{}, err
	}
	return decodeFunctionSettings(data)
}

// SetFunctionSettings compares the current values with those previously read
// by the caller. Only then does it update the table, retaining its reserved bytes.
func (d *Device) SetFunctionSettings(previous, desired FunctionSettings) error {
	if err := desired.validate(); err != nil {
		return err
	}
	original, err := d.readSettingsReport()
	if err != nil {
		return err
	}
	current, err := decodeFunctionSettings(original)
	if err != nil {
		return err
	}
	if current != previous {
		return fmt.Errorf("los ajustes del teclado cambiaron; vuelve a leerlos antes de editar")
	}
	if current == desired {
		return nil
	}
	return d.writeSettingsReport(desired.report(original))
}

func (d *Device) writeSettingsReport(data [reportSize]byte) error {
	// Flash-backed reads need the firmware to settle before another transaction.
	time.Sleep(configurationReadPause)
	if err := d.wiredCommandACK([reportSize]byte{4, 0x18}); err != nil {
		return err
	}
	if err := d.wiredCommandACK([reportSize]byte{4, 0x17, 1, 8: 1}); err != nil {
		return err
	}
	if err := d.setFeatureReport(data); err != nil {
		return err
	}
	time.Sleep(cmdDelay)
	if err := d.wiredCommandACK([reportSize]byte{4, 2}); err != nil {
		return err
	}
	verified, err := d.readSettingsReport()
	if err != nil {
		return fmt.Errorf("confirmar ajustes escritos: %w", err)
	}
	if verified != data {
		return fmt.Errorf("la lectura posterior de ajustes no coincide con el reporte enviado")
	}
	return nil
}

func (d *Device) wiredCommandACK(report [reportSize]byte) error {
	if err := d.setFeatureReport(report); err != nil {
		return err
	}
	time.Sleep(cmdDelay)
	ack, err := d.getFeatureReport()
	if err != nil {
		return err
	}
	if ack[0] != report[0] || ack[1] != report[1] || ack[3] != 1 {
		return fmt.Errorf("comando USB %02x sin confirmación válida: %x", report[1], ack[:8])
	}
	time.Sleep(cmdDelay)
	return nil
}
