package aula

import (
	"context"
	"os"
	"testing"
)

func TestHW_BluetoothBatteryRead(t *testing.T) {
	if os.Getenv("AULA_TEST_BLUETOOTH_BATTERY") != "1" {
		t.Skip("requires paired Aula in Bluetooth mode")
	}
	c := DetectConnections()
	if !c.Bluetooth {
		t.Fatalf("Bluetooth Aula not detected: %+v", c)
	}
	reading, err := ReadBluetoothPower(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Bluetooth GATT Battery Level: %d%%", reading.Level)
	if reading.Level < 0 || reading.Level > 100 {
		t.Fatal("invalid battery percentage")
	}
}
