package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/internal/music"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

type lightingDevice interface {
	connections() aula.Connections
	watchRGB(context.Context, func([]aula.KeyColor)) error
	watchKeys(context.Context, bool, func(), func(uint8)) error
	streamRGB(context.Context, <-chan []aula.KeyColor, func(*aula.Device) error, func()) error
	streamBands(context.Context, <-chan []aula.KeyColor, []keylayout.Key, byte, func(commonKeyboard) error, func()) error
	uploadGIF([]byte, func(int, int)) error
	applyEffect(string, aula.LightingConfig) error
	applyPerKey(string, []aula.KeyColor, uint8) error
	syncClock(string, time.Time) error
	battery() (int, error)
	power(string) (aula.PowerReading, error)
	settings(uint8, uint8) error
	readWiredSettings() (aula.FunctionSettings, error)
	applyWiredSettings(aula.FunctionSettings, aula.FunctionSettings) error
	remap(aula.KeyRemap, bool) error
	patchWiredRemaps([]aula.KeyRemap, bool) error
	readWiredRemaps(bool) ([]aula.KeyRemap, error)
	resetKey(uint8, bool) error
	macros([][]aula.MacroEvent) error
	readWiredMacros() ([][]aula.MacroEvent, error)
	applyWiredMacros([][]aula.MacroEvent, [][]aula.MacroEvent) error
}

type linuxKeyboard struct{}

func (linuxKeyboard) connections() aula.Connections { return aula.DetectConnections() }

func (linuxKeyboard) watchKeys(ctx context.Context, wireless bool, ready func(), pressed func(uint8)) error {
	return aula.WatchKeyPresses(ctx, wireless, ready, pressed)
}

func (linuxKeyboard) watchRGB(ctx context.Context, update func([]aula.KeyColor)) error {
	device, err := aula.Open()
	if err != nil {
		return err
	}
	defer device.Close()

	var missed int
	for ctx.Err() == nil {
		colors, err := device.ReadPerKeyRGB()
		if err != nil {
			missed++
			if missed >= 3 {
				return err
			}
		} else {
			missed = 0
			update(colors)
		}
		delay := time.NewTimer(100 * time.Millisecond)
		select {
		case <-ctx.Done():
			delay.Stop()
			return nil
		case <-delay.C:
		}
	}
	return nil
}

// streamRGB owns the wired configuration interface for the whole playback.
// Frames are coalesced by the editor; playback never queues USB writes.
func (linuxKeyboard) streamRGB(ctx context.Context, frames <-chan []aula.KeyColor, restore func(*aula.Device) error, acknowledged func()) (err error) {
	device, err := aula.Open()
	if err != nil {
		return err
	}
	defer device.Close()
	wrote := false
	defer func() {
		if wrote {
			if restoreErr := restore(device); restoreErr != nil {
				err = errors.Join(err, fmt.Errorf("restaurar iluminación: %w", restoreErr))
			}
		}
	}()
	ticker := time.NewTicker(80 * time.Millisecond)
	defer ticker.Stop()
	return pumpRGB(ctx, frames, ticker.C, func(frame []aula.KeyColor) error {
		wrote = true
		return device.StreamRGBFrame(frame)
	}, acknowledged)
}

func (linuxKeyboard) streamBands(ctx context.Context, frames <-chan []aula.KeyColor, keys []keylayout.Key, palette byte, restore func(commonKeyboard) error, acknowledged func()) (err error) {
	device, err := aula.OpenWireless()
	if err != nil {
		return err
	}
	defer device.Close()
	wrote := false
	defer func() {
		// A mode change can leave the USB dongle enumerated while the keyboard
		// is connected elsewhere. Avoid restoring through that inactive path.
		present := aula.DetectConnections()
		if wrote && present.Wireless && !present.Wired && !present.Bluetooth {
			if restoreErr := restore(device); restoreErr != nil {
				err = errors.Join(err, fmt.Errorf("restaurar iluminación: %w", restoreErr))
			}
		}
	}()
	ticker := time.NewTicker(time.Second / 15)
	defer ticker.Stop()
	return pumpRGB(ctx, frames, ticker.C, func(frame []aula.KeyColor) error {
		wrote = true
		return device.SendMusicFrame(palette, 0, 100, music.BandLevels(keys, frame))
	}, acknowledged)
}

func pumpRGB(ctx context.Context, frames <-chan []aula.KeyColor, ticks <-chan time.Time, send func([]aula.KeyColor) error, acknowledged func()) error {
	var latest []aula.KeyColor
	missed := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		case frame, open := <-frames:
			if !open {
				return nil
			}
			latest = frame
		case <-ticks:
			if latest == nil || ctx.Err() != nil {
				continue
			}
			if err := send(latest); err != nil {
				if errors.Is(err, aula.ErrNoACK) {
					missed++
					if missed < 3 {
						continue
					}
				}
				return err
			}
			missed = 0
			acknowledged()
		}
	}
}

type commonKeyboard interface {
	SetLighting(aula.LightingConfig) error
	SetPerKeyRGB([]aula.KeyColor, uint8) error
	SyncClock(time.Time) error
}

func onConnection(connection string, action func(commonKeyboard) error) error {
	switch connection {
	case cable:
		device, err := aula.Open()
		if err != nil {
			return err
		}
		defer device.Close()
		return action(device)
	case receiver:
		return withReceiver(func(device *aula.WirelessDevice) error { return action(device) })
	default:
		return fmt.Errorf("sin conexión para el envío")
	}
}

func withReceiver(action func(*aula.WirelessDevice) error) error {
	device, err := aula.OpenWireless()
	if err != nil {
		return err
	}
	defer device.Close()
	return action(device)
}

func (linuxKeyboard) applyEffect(connection string, config aula.LightingConfig) error {
	return onConnection(connection, func(device commonKeyboard) error { return device.SetLighting(config) })
}

func (linuxKeyboard) applyPerKey(connection string, colors []aula.KeyColor, brightness uint8) error {
	return onConnection(connection, func(device commonKeyboard) error { return device.SetPerKeyRGB(colors, brightness) })
}

func (linuxKeyboard) syncClock(connection string, now time.Time) error {
	return onConnection(connection, func(device commonKeyboard) error { return device.SyncClock(now) })
}

func (linuxKeyboard) power(connection string) (aula.PowerReading, error) {
	if connection == bluetooth {
		return aula.ReadBluetoothPower(context.Background())
	}
	if connection == cable {
		return aula.ReadWiredPower()
	}
	return aula.PowerReading{}, aula.ErrPowerUnavailable
}

func (linuxKeyboard) battery() (level int, err error) {
	err = withReceiver(func(device *aula.WirelessDevice) error {
		var readErr error
		level, readErr = device.Battery()
		return readErr
	})
	return level, err
}

func (linuxKeyboard) settings(sleep, response uint8) error {
	return withReceiver(func(device *aula.WirelessDevice) error { return device.SetSettings(sleep, response) })
}

func (linuxKeyboard) readWiredSettings() (aula.FunctionSettings, error) {
	device, err := aula.Open()
	if err != nil {
		return aula.FunctionSettings{}, err
	}
	defer device.Close()
	return device.ReadFunctionSettings()
}

func (linuxKeyboard) applyWiredSettings(previous, desired aula.FunctionSettings) error {
	device, err := aula.Open()
	if err != nil {
		return err
	}
	defer device.Close()
	return device.SetFunctionSettings(previous, desired)
}

func (linuxKeyboard) remap(key aula.KeyRemap, fn bool) error {
	return withReceiver(func(device *aula.WirelessDevice) error { return device.SetKeyRemap([]aula.KeyRemap{key}, fn) })
}

func (linuxKeyboard) patchWiredRemaps(keys []aula.KeyRemap, fn bool) error {
	device, err := aula.Open()
	if err != nil {
		return err
	}
	defer device.Close()
	for _, key := range keys {
		if key.Action != aula.RemapMacro {
			continue
		}
		var saved savedMacros
		if err := loadLocal(macroFile, &saved); err != nil {
			return err
		}
		expected, err := parseMacros(saved)
		if err != nil {
			return err
		}
		actual, err := device.ReadWiredMacros()
		if err != nil {
			return err
		}
		for _, assignment := range keys {
			if assignment.Action != aula.RemapMacro {
				continue
			}
			slot := int(assignment.Param1)
			if slot >= len(actual) || slot >= len(expected) || !slices.Equal(actual[slot], expected[slot]) {
				return fmt.Errorf("la macro %02d del Aula difiere de la biblioteca local. Lee la biblioteca en Macros.", slot+1)
			}
		}
		break
	}
	return device.PatchKeyRemaps(keys, fn)
}

func (linuxKeyboard) readWiredRemaps(fn bool) ([]aula.KeyRemap, error) {
	device, err := aula.Open()
	if err != nil {
		return nil, err
	}
	defer device.Close()
	return device.ReadKeyRemaps(fn)
}

func (linuxKeyboard) resetKey(index uint8, fn bool) error {
	return withReceiver(func(device *aula.WirelessDevice) error { return device.ResetKeys([]uint8{index}, fn) })
}

func (linuxKeyboard) macros(events [][]aula.MacroEvent) error {
	return withReceiver(func(device *aula.WirelessDevice) error { return device.SendMacros(events) })
}

func (linuxKeyboard) readWiredMacros() ([][]aula.MacroEvent, error) {
	device, err := aula.Open()
	if err != nil {
		return nil, err
	}
	defer device.Close()
	return device.ReadWiredMacros()
}

func (linuxKeyboard) applyWiredMacros(previous, desired [][]aula.MacroEvent) error {
	device, err := aula.Open()
	if err != nil {
		return err
	}
	defer device.Close()
	return device.SetWiredMacros(previous, desired)
}

func (linuxKeyboard) uploadGIF(data []byte, progress func(int, int)) error {
	dev, err := aula.Open()
	if err != nil {
		return err
	}
	defer dev.Close()
	return dev.UploadLCDImage(data, 1, progress)
}
