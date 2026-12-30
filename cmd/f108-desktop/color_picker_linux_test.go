package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"image/color"
	"testing"
)

func TestHSVColorPickerRoundTrip(t *testing.T) {
	for _, value := range []uint32{0, 0xffffff, 0xff0000, 0x00ff00, 0x0000ff, 0x296bdf, 0x42dcaa, 0xff685a, 0xaaaaaa, 0x123456} {
		original := rgb(value)
		if got := hsvFromRGB(original, .7).rgb(); got != original {
			t.Fatalf("%x -> %v -> %v", value, hsvFromRGB(original, .7), got)
		}
	}
	gray := hsvFromRGB(color.NRGBA{R: 80, G: 80, B: 80, A: 255}, .7)
	if gray.h != .7 || gray.s != 0 {
		t.Fatalf("gray should retain hue: %+v", gray)
	}
}

func TestColorFieldsSelectHueSaturationAndValue(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	var selected hsvColor
	plane := newColorField(false, func(value hsvColor) { selected = value })
	plane.Resize(fyne.NewSize(200, 200))
	plane.pick(fyne.NewPos(200, 0))
	if selected.rgb() != rgb(0xff0000) {
		t.Fatalf("plane should select pure red: %v", selected.rgb())
	}
	hue := newColorField(true, func(value hsvColor) { selected = value })
	hue.setValue(selected)
	hue.Resize(fyne.NewSize(20, 240))
	hue.pick(fyne.NewPos(10, 80))
	if selected.rgb() != rgb(0x00ff00) {
		t.Fatalf("hue should select green: %v", selected.rgb())
	}
}
