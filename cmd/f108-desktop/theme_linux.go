package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

var (
	background = rgb(0x101316)
	panelColor = rgb(0x191d21)
	border     = rgb(0x343b42)
	foreground = rgb(0xf0f4f6)
	muted      = rgb(0xaab7c0)
	accent     = rgb(0x7adacb)
)

func rgb(value uint32) color.NRGBA {
	return color.NRGBA{R: uint8(value >> 16), G: uint8(value >> 8), B: uint8(value), A: 255}
}

type desktopTheme struct{ fyne.Theme }

func (t desktopTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return background
	case theme.ColorNameForeground:
		return foreground
	case theme.ColorNameForegroundOnPrimary:
		return rgb(0x092c29)
	case theme.ColorNameButton:
		return rgb(0x2b3239)
	case theme.ColorNameInputBackground:
		return rgb(0x13171b)
	case theme.ColorNameDisabledButton:
		return rgb(0x22272c)
	case theme.ColorNameDisabled:
		return rgb(0x85909a)
	case theme.ColorNameHover:
		return color.NRGBA{R: 193, G: 214, B: 222, A: 23}
	case theme.ColorNamePressed:
		return color.NRGBA{R: 122, G: 218, B: 203, A: 45}
	case theme.ColorNameScrollBar:
		return rgb(0x63727d)
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return accent
	case theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground:
		return panelColor
	case theme.ColorNameInputBorder, theme.ColorNameSeparator:
		return border
	case theme.ColorNameFocus, theme.ColorNameSelection:
		return color.NRGBA{R: accent.R, G: accent.G, B: accent.B, A: 80}
	case theme.ColorNamePlaceHolder:
		return muted
	}
	return t.Theme.Color(name, theme.VariantDark)
}

func (t desktopTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInnerPadding:
		return 7
	case theme.SizeNameInputRadius, theme.SizeNameButtonRadius, theme.SizeNameSelectionRadius:
		return 6
	case theme.SizeNameScrollBar:
		return 6
	}
	return t.Theme.Size(name)
}

func heading(value string, size float32, tint color.Color) *canvas.Text {
	text := canvas.NewText(value, tint)
	text.TextSize = size
	text.TextStyle.Bold = true
	return text
}

func card(content fyne.CanvasObject, minWidth float32) fyne.CanvasObject {
	base := canvas.NewRectangle(panelColor)
	base.CornerRadius = 9
	base.StrokeColor = border
	base.StrokeWidth = 1
	base.SetMinSize(fyne.NewSize(minWidth, 0))
	return container.NewStack(base, inset(content, 16))
}

type insetLayout float32

func (pad insetLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	margin := float32(pad)
	for _, object := range objects {
		object.Move(fyne.NewPos(margin, margin))
		object.Resize(fyne.NewSize(max(0, size.Width-2*margin), max(0, size.Height-2*margin)))
	}
}

func (pad insetLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var size fyne.Size
	for _, object := range objects {
		minimum := object.MinSize()
		size.Width = max(size.Width, minimum.Width)
		size.Height = max(size.Height, minimum.Height)
	}
	margin := 2 * float32(pad)
	return fyne.NewSize(size.Width+margin, size.Height+margin)
}

func inset(content fyne.CanvasObject, margin float32) fyne.CanvasObject {
	return container.New(insetLayout(margin), content)
}

type formColumn struct{}

func (formColumn) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	width := min(size.Width, 760)
	objects[0].Move(fyne.NewPos((size.Width-width)/2, 8))
	objects[0].Resize(fyne.NewSize(width, max(0, size.Height-8)))
}

func (formColumn) MinSize(objects []fyne.CanvasObject) fyne.Size {
	size := objects[0].MinSize()
	return fyne.NewSize(size.Width, size.Height+8)
}

func formPage(content ...fyne.CanvasObject) fyne.CanvasObject {
	return container.NewVScroll(container.New(formColumn{}, container.NewVBox(content...)))
}
