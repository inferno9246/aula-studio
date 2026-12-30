package main

import (
	_ "embed"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

//go:embed assets/aula-logo.png
var logoPNG []byte

//go:embed assets/aula-logo-light.png
var lightLogoPNG []byte

var aulaLogo = fyne.NewStaticResource("aula-logo.png", logoPNG)
var aulaBoardLogo = fyne.NewStaticResource("aula-logo-light.png", lightLogoPNG)

func brandImage() *canvas.Image {
	logo := canvas.NewImageFromResource(aulaBoardLogo)
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(86, 32))
	return logo
}
