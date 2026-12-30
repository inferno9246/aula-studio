//go:build linux

package aula

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

var ErrPowerUnavailable = errors.New("el Aula no expone una lectura de batería en esta conexión")

type PowerReading struct {
	Level  int
	Charge string // Linux power_supply status, empty when unavailable.
}

// ReadWiredPower uses only power supplies belonging to the physical Aula USB
// device. The internal laptop battery and USB bus power are unrelated.
func ReadWiredPower() (PowerReading, error) { return readWiredPower("/sys/class/power_supply") }
func readWiredPower(root string) (PowerReading, error) {
	paths, _ := filepath.Glob(filepath.Join(root, "*"))
	for _, path := range paths {
		actual, err := filepath.EvalSymlinks(path)
		if err != nil {
			continue
		}
		belongs := false
		for parent := actual; parent != "/" && parent != "."; parent = filepath.Dir(parent) {
			vendor, _ := os.ReadFile(filepath.Join(parent, "idVendor"))
			product, _ := os.ReadFile(filepath.Join(parent, "idProduct"))
			if strings.EqualFold(strings.TrimSpace(string(vendor)), "0c45") && strings.EqualFold(strings.TrimSpace(string(product)), "800a") {
				belongs = true
				break
			}
			if filepath.Dir(parent) == parent {
				break
			}
		}
		if !belongs {
			continue
		}
		capacity, err := os.ReadFile(filepath.Join(path, "capacity"))
		if err != nil {
			continue
		}
		level, err := strconv.Atoi(strings.TrimSpace(string(capacity)))
		if err != nil || level < 0 || level > 100 {
			continue
		}
		status, _ := os.ReadFile(filepath.Join(path, "status"))
		charge := strings.TrimSpace(string(status))
		switch charge {
		case "Charging", "Discharging", "Full", "Not charging":
		default:
			charge = ""
		}
		return PowerReading{Level: level, Charge: charge}, nil
	}
	return PowerReading{}, ErrPowerUnavailable
}

func bluetoothAulaName(name string) bool {
	name = strings.ToLower(strings.NewReplacer(" ", "", "-", "", "_", "").Replace(name))
	return strings.HasPrefix(name, "aulaf108pro")
}

func detectBluetoothAula(root string) bool {
	paths, _ := filepath.Glob(filepath.Join(root, "0005:*", "uevent"))
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			if name, ok := strings.CutPrefix(line, "HID_NAME="); ok && bluetoothAulaName(name) {
				return true
			}
		}
	}
	return false
}

type bluezObjects map[dbus.ObjectPath]map[string]map[string]dbus.Variant

func batteryCharacteristic(objects bluezObjects) (dbus.ObjectPath, error) {
	devices := map[dbus.ObjectPath]bool{}
	for path, interfaces := range objects {
		device := interfaces["org.bluez.Device1"]
		name, _ := device["Name"].Value().(string)
		connected, _ := device["Connected"].Value().(bool)
		if connected && bluetoothAulaName(name) {
			devices[path] = true
		}
	}
	var matches []dbus.ObjectPath
	for path, interfaces := range objects {
		characteristic := interfaces["org.bluez.GattCharacteristic1"]
		uuid, _ := characteristic["UUID"].Value().(string)
		if uuid != "00002a19-0000-1000-8000-00805f9b34fb" {
			continue
		}
		servicePath, _ := characteristic["Service"].Value().(dbus.ObjectPath)
		service := objects[servicePath]["org.bluez.GattService1"]
		serviceUUID, _ := service["UUID"].Value().(string)
		devicePath, _ := service["Device"].Value().(dbus.ObjectPath)
		if serviceUUID == "0000180f-0000-1000-8000-00805f9b34fb" && devices[devicePath] {
			matches = append(matches, path)
		}
	}
	if len(matches) == 0 {
		return "", ErrPowerUnavailable
	}
	if len(matches) != 1 {
		return "", fmt.Errorf("se detectaron varios teclados Aula por Bluetooth")
	}
	return matches[0], nil
}

// ReadBluetoothPower reads the Battery Level GATT characteristic directly.
// BlueZ Battery1 may retain an older observation. No OTA or HID writes occur.
func ReadBluetoothPower(ctx context.Context) (PowerReading, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, err := dbus.ConnectSystemBus(dbus.WithContext(ctx))
	if err != nil {
		return PowerReading{}, err
	}
	defer conn.Close()
	var objects bluezObjects
	if err := conn.Object("org.bluez", "/").CallWithContext(ctx, "org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).Store(&objects); err != nil {
		return PowerReading{}, err
	}
	path, err := batteryCharacteristic(objects)
	if err != nil {
		return PowerReading{}, err
	}
	var data []byte
	if err := conn.Object("org.bluez", path).CallWithContext(ctx, "org.bluez.GattCharacteristic1.ReadValue", 0, map[string]dbus.Variant{}).Store(&data); err != nil {
		return PowerReading{}, err
	}
	if len(data) != 1 || data[0] > 100 {
		return PowerReading{}, fmt.Errorf("respuesta de batería Bluetooth inválida")
	}
	return PowerReading{Level: int(data[0])}, nil
}
