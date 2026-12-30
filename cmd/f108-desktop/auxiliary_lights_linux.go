package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func showAuxiliaryLights(window fyne.Window) {
	shortcuts := func(rows [][2]string) fyne.CanvasObject {
		var items []*widget.FormItem
		for _, row := range rows {
			items = append(items, widget.NewFormItem(row[0], widget.NewLabel(row[1])))
		}
		return widget.NewForm(items...)
	}
	bar := panel("Barra del logotipo AULA", wrappedLabel("Zona sobre las flechas de dirección"), shortcuts([][2]string{{"Efecto", "Fn + Mayús izq."}, {"Velocidad", "Fn + Ctrl izq."}, {"Brillo", "Fn + Alt izq."}, {"Color", "Fn + Z"}}))
	sides := panel("Bandas laterales", wrappedLabel("Iluminación en los costados de la carcasa"), shortcuts([][2]string{{"Efecto", "Fn + Mayús der."}, {"Velocidad", "Fn + Ctrl der."}, {"Brillo", "Fn + Alt der."}, {"Color", "Fn + / (?)"}}))
	content := container.NewVBox(wrappedLabel("Control desde el teclado · atajos integrados"), container.NewGridWithColumns(2, bar, sides), wrappedLabel("El controlador oficial del F108 Pro desactiva la configuración de estas dos zonas por USB y 2.4 GHz. Los comandos analizados fueron reconocidos por el teclado, pero las luces auxiliares no cambiaron. Los atajos de arriba son los controles disponibles documentados."))
	picker := dialog.NewCustom("Zonas de iluminación auxiliares", "Cerrar", content, window)
	picker.Resize(fyne.NewSize(660, 390))
	picker.Show()
}
