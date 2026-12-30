//go:build linux

package aula

import (
	"math"
	"os"
	"testing"
	"time"
)

func TestHW_WirelessBandWave(t *testing.T) {
	if os.Getenv("AULA_TEST_WIRELESS_BANDS") != "1" {
		t.Skip("requires authorization to temporarily change illumination")
	}
	if c := DetectConnections(); !c.Wireless || c.Wired || c.Bluetooth {
		t.Fatalf("expected receiver only: %+v", c)
	}
	d, err := OpenWireless()
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	defer func() {
		if err := d.SetLighting(DefaultLightingConfig()); err != nil {
			t.Errorf("restore: %v", err)
		}
	}()
	start := time.Now()
	acked, missed := 0, 0
	for time.Since(start) < 20*time.Second {
		var levels [21]byte
		for i := range levels {
			levels[i] = byte(math.Round(2.5 + 2.5*math.Sin(float64(i)*.38-time.Since(start).Seconds()*2)))
		}
		if err := d.SendMusicFrame(2, 0, 100, levels); err != nil {
			missed++
			if missed >= 5 {
				t.Fatal(err)
			}
		} else {
			acked++
			missed = 0
		}
		time.Sleep(80 * time.Millisecond)
	}
	t.Logf("%d frames acknowledged", acked)
	if acked == 0 {
		t.Fatal("no ACK")
	}
}
