//go:build linux

package aula

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestWiredPowerBelongsToAula(t *testing.T) {
	root := t.TempDir()
	write := func(path, value string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(value), 0644); err != nil {
			t.Fatal(err)
		}
	}
	class := filepath.Join(root, "class", "power_supply")
	write(filepath.Join(class, "BAT1", "capacity"), "85\n")
	if _, err := readWiredPower(class); !errors.Is(err, ErrPowerUnavailable) {
		t.Fatalf("laptop battery accepted: %v", err)
	}
	usb := filepath.Join(root, "devices", "usb", "2-1")
	write(filepath.Join(usb, "idVendor"), "0c45\n")
	write(filepath.Join(usb, "idProduct"), "800a\n")
	battery := filepath.Join(usb, "2-1:1.0", "power_supply", "aula")
	write(filepath.Join(battery, "capacity"), "94\n")
	write(filepath.Join(battery, "status"), "Charging\n")
	if err := os.Symlink(battery, filepath.Join(class, "AULA")); err != nil {
		t.Fatal(err)
	}
	got, err := readWiredPower(class)
	if err != nil || got != (PowerReading{Level: 94, Charge: "Charging"}) {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestBluetoothBatterySelectsConnectedAula(t *testing.T) {
	objects := bluezObjects{}
	add := func(path dbus.ObjectPath, name string, connected bool) dbus.ObjectPath {
		service := dbus.ObjectPath(string(path) + "/service001")
		characteristic := dbus.ObjectPath(string(service) + "/char001")
		objects[path] = map[string]map[string]dbus.Variant{"org.bluez.Device1": {"Name": dbus.MakeVariant(name), "Connected": dbus.MakeVariant(connected)}}
		objects[service] = map[string]map[string]dbus.Variant{"org.bluez.GattService1": {"Device": dbus.MakeVariant(path), "UUID": dbus.MakeVariant("0000180f-0000-1000-8000-00805f9b34fb")}}
		objects[characteristic] = map[string]map[string]dbus.Variant{"org.bluez.GattCharacteristic1": {"Service": dbus.MakeVariant(service), "UUID": dbus.MakeVariant("00002a19-0000-1000-8000-00805f9b34fb")}}
		return characteristic
	}
	add("/org/bluez/hci0/dev_mouse", "Mouse", true)
	add("/org/bluez/hci0/dev_aula2", "AULA-F108Pro-2", false)
	if _, err := batteryCharacteristic(objects); !errors.Is(err, ErrPowerUnavailable) {
		t.Fatal(err)
	}
	want := add("/org/bluez/hci0/dev_aula1", "AULA-F108Pro-1", true)
	got, err := batteryCharacteristic(objects)
	if err != nil || got != want {
		t.Fatalf("got %v, %v, want %v", got, err, want)
	}
}
