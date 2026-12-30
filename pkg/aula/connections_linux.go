//go:build linux

package aula

import (
	"os"
	"path/filepath"
	"strings"
)

type Connections struct {
	Wired     bool
	Wireless  bool
	Bluetooth bool
}

// DetectConnections checks USB enumeration without opening a keyboard interface.
func DetectConnections() Connections {
	connected := Connections{Wireless: wirelessNode() != "", Bluetooth: detectBluetoothAula("/sys/bus/hid/devices")}
	paths, _ := filepath.Glob("/sys/bus/usb/devices/*/idVendor")
	for _, vendorPath := range paths {
		vendor, err := os.ReadFile(vendorPath)
		if err != nil || strings.TrimSpace(string(vendor)) != "0c45" {
			continue
		}
		product, err := os.ReadFile(filepath.Join(filepath.Dir(vendorPath), "idProduct"))
		if err == nil && strings.TrimSpace(string(product)) == "800a" {
			connected.Wired = true
			break
		}
	}
	return connected
}
