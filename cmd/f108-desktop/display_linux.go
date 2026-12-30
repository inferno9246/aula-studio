package main

import (
	"bytes"
	"fmt"
	"image"
	"io"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/inferno9246/aula-studio/internal/lcdimage"
)

const lcdBackupFile = "gui-lcd-last-upload.json"

type savedLCDAnimation struct {
	Name        string    `json:"name"`
	ConfirmedAt time.Time `json:"confirmed_at"`
	GIF         []byte    `json:"gif"`
}

// Save the exact source only after the device has confirmed the final apply.
func uploadLCDWithBackup(device lightingDevice, payload, original []byte, name string, progress func(int, int)) (savedLCDAnimation, error, error) {
	if err := device.uploadGIF(payload, progress); err != nil {
		return savedLCDAnimation{}, err, nil
	}
	backup := savedLCDAnimation{Name: name, ConfirmedAt: time.Now(), GIF: original}
	return backup, nil, saveLocal(lcdBackupFile, backup)
}

func (s *lightingStudio) displayPanel() fyne.CanvasObject {
	screen := canvas.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, lcdimage.Width, lcdimage.Height)))
	screen.FillMode = canvas.ImageFillContain
	screen.ScaleMode = canvas.ImageScalePixels
	screen.SetMinSize(fyne.NewSize(360, 202.5))
	bezel := canvas.NewRectangle(rgb(0x0d1114))
	bezel.CornerRadius = 8
	bezel.StrokeColor, bezel.StrokeWidth = border, 1
	placeholder := container.NewCenter(container.NewVBox(brandImage(), heading("240 × 135 px", 13, muted)))
	preview := container.NewStack(bezel, inset(screen, 10), placeholder)
	title := heading("Animación de la pantalla", 18, foreground)
	details := wrappedLabel("Abre un GIF de 240 × 135 píxeles con hasta 141 fotogramas.")
	pager := widget.NewLabel("")
	var frames []*image.RGBA
	var payload, source []byte
	var backup savedLCDAnimation
	backupErr := loadLocal(lcdBackupFile, &backup)
	var filename string
	loading := false
	var previous, next, upload, exportBackup, reopenBackup *widget.Button
	var pendingConfirm *dialog.ConfirmDialog
	var pendingVersion uint64
	transferStatus := wrappedLabel("")
	progress := widget.NewProgressBar()
	progress.Hide()
	frame := 0
	update := func() {
		if len(frames) > 0 {
			screen.Image = frames[frame]
			screen.Refresh()
			pager.SetText(fmt.Sprintf("Fotograma %d de %d", frame+1, len(frames)))
		} else {
			screen.Image = image.NewRGBA(image.Rect(0, 0, lcdimage.Width, lcdimage.Height))
			screen.Refresh()
			pager.SetText("")
		}
		visible(placeholder, len(frames) == 0)
		setActionEnabled(previous, len(frames) > 0 && frame > 0)
		setActionEnabled(next, frame+1 < len(frames))
	}
	previous = widget.NewButton("Anterior", func() { frame--; update() })
	next = widget.NewButton("Siguiente", func() { frame++; update() })
	update()
	loadGIF := func(input io.ReadCloser, name string) {
		loading, frames, payload, source = true, nil, nil, nil
		update()
		s.updateActions()
		details.SetText("Validando " + name + "…")
		go func() {
			defer input.Close()
			file, original, err := lcdimage.ReadGIFSource(input)
			var preview []*image.RGBA
			var prepared []byte
			if err == nil {
				preview, prepared, err = lcdimage.PrepareGIF(file)
			}
			s.onUI(func() {
				loading = false
				defer s.updateActions()
				if err != nil {
					details.SetText(err.Error())
					return
				}
				frame, frames, payload, source, filename = 0, preview, prepared, original, name
				progress.Hide()
				transferStatus.SetText("")
				details.SetText(fmt.Sprintf("%s · %d × %d píxeles", name, lcdimage.Width, lcdimage.Height))
				update()
			})
		}()
	}
	open := widget.NewButtonWithIcon("Abrir GIF…", theme.FolderOpenIcon(), func() {
		picker := dialog.NewFileOpen(func(input fyne.URIReadCloser, err error) {
			if err != nil {
				details.SetText(err.Error())
				return
			}
			if input != nil {
				loadGIF(input, input.URI().Name())
			}
		}, s.window)
		picker.SetTitleText("Abrir GIF del Aula")
		picker.SetConfirmText("Abrir GIF")
		picker.SetDismissText("Cancelar")
		picker.SetFilter(storage.NewExtensionFileFilter([]string{".gif"}))
		picker.Show()
	})
	open.Importance = widget.HighImportance
	backupStatus := wrappedLabel("")
	refreshBackup := func() {
		switch {
		case backupErr != nil:
			backupStatus.SetText(backupErr.Error())
		case len(backup.GIF) == 0:
			backupStatus.SetText("Aún no hay una carga confirmada guardada por Studio.")
		default:
			backupStatus.SetText(fmt.Sprintf("Última carga confirmada · %s · %s", backup.Name, backup.ConfirmedAt.Local().Format("02/01/2006 15:04")))
		}
		setActionEnabled(exportBackup, len(backup.GIF) > 0 && backupErr == nil && !s.busy)
		setActionEnabled(reopenBackup, len(backup.GIF) > 0 && backupErr == nil && !s.busy && !loading)
	}
	exportBackup = widget.NewButtonWithIcon("Exportar GIF guardado…", theme.DocumentSaveIcon(), func() {
		if len(backup.GIF) == 0 {
			return
		}
		data, name := backup.GIF, filepath.Base(backup.Name)
		picker := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil {
				backupStatus.SetText(err.Error())
				return
			}
			if writer == nil {
				return
			}
			n, writeErr := writer.Write(data)
			closeErr := writer.Close()
			if writeErr != nil {
				backupStatus.SetText(writeErr.Error())
			} else if n != len(data) {
				backupStatus.SetText("No se pudo escribir el GIF completo.")
			} else if closeErr != nil {
				backupStatus.SetText(closeErr.Error())
			} else {
				backupStatus.SetText("GIF exportado desde la copia local.")
			}
		}, s.window)
		picker.SetTitleText("Exportar copia local del GIF")
		picker.SetConfirmText("Exportar GIF")
		picker.SetDismissText("Cancelar")
		picker.SetFileName(name)
		picker.SetFilter(storage.NewExtensionFileFilter([]string{".gif"}))
		picker.Show()
	})
	reopenBackup = widget.NewButton("Abrir última carga", func() {
		if len(backup.GIF) > 0 && !loading && !s.busy {
			loadGIF(io.NopCloser(bytes.NewReader(backup.GIF)), backup.Name)
		}
	})
	refreshBackup()
	hardwareStatus := wrappedLabel("")
	upload = widget.NewButtonWithIcon("Cargar GIF al Aula…", theme.UploadIcon(), func() {
		if s.active != cable || s.busy || loading || len(payload) == 0 {
			return
		}
		connectionVersion := s.connectionVersion
		data, original, name := payload, source, filename
		message := fmt.Sprintf("Se reemplazará el GIF de la pantalla por «%s». Mantén conectado el cable hasta que termine.", filename)
		pendingVersion = connectionVersion
		confirm := dialog.NewConfirm("Reemplazar GIF del Aula", message, func(confirmed bool) {
			pendingConfirm = nil
			if !confirmed || s.active != cable || s.busy || s.connectionVersion != connectionVersion {
				return
			}
			s.uploadingLCD = true
			progress.SetValue(0)
			progress.Show()
			transferStatus.SetText("Iniciando la transferencia…")
			s.runOperation("Cargando GIF…", func(string) (string, error) {
				saved, err, saveErr := uploadLCDWithBackup(s.device, data, original, name, func(sent, total int) {
					if sent == 1 || sent == total || sent%8 == 0 {
						s.onUI(func() {
							progress.SetValue(float64(sent) / float64(total))
							transferStatus.SetText(fmt.Sprintf("%d de %d páginas confirmadas", sent, total))
						})
					}
				})
				s.onUI(func() {
					s.uploadingLCD = false
					if err != nil {
						transferStatus.SetText("Envío interrumpido: " + err.Error())
					} else {
						progress.SetValue(1)
						if saveErr != nil {
							transferStatus.SetText("El Aula confirmó el GIF. No se pudo guardar la copia: " + saveErr.Error())
						} else {
							backup = saved
							backupErr = nil
							refreshBackup()
							transferStatus.SetText("El Aula confirmó el GIF. Copia local guardada.")
						}
					}
				})
				if err == nil && saveErr != nil {
					return "", fmt.Errorf("GIF cargado al Aula; error de copia local: %w", saveErr)
				}
				return "GIF cargado al Aula.", err
			})
		}, s.window)
		pendingConfirm = confirm
		confirm.SetConfirmText("Reemplazar GIF")
		confirm.SetDismissText("Cancelar")
		confirm.Show()
	})
	upload.Importance = widget.HighImportance
	s.availability = append(s.availability, func() {
		if pendingConfirm != nil && (s.active != cable || pendingVersion != s.connectionVersion) {
			confirm := pendingConfirm
			pendingConfirm = nil
			confirm.Hide()
		}
		setActionEnabled(open, !s.busy && !loading)
		setActionEnabled(upload, s.active == cable && !s.busy && !loading && len(payload) > 0)
		refreshBackup()
		if s.active == cable {
			hardwareStatus.SetText("El Aula guarda una animación en la pantalla.")
		} else {
			hardwareStatus.SetText("Conecta el Aula por USB directo para enviar el GIF.")
		}
	})
	return formPage(
		card(container.NewVBox(container.NewBorder(nil, nil, title, open), details, container.NewCenter(preview), container.NewCenter(container.NewHBox(previous, pager, next))), 0),
		container.NewVBox(panel("Carga al Aula", hardwareStatus, upload, progress, transferStatus), panel("Copia local del GIF", backupStatus, reopenBackup, exportBackup, wrappedLabel("Studio conserva el archivo original de la última carga confirmada. El firmware USB 1.07 de la unidad de prueba rechazó las consultas de lectura TFT; la descarga desde la memoria del teclado sigue sin estar disponible."))),
	)
}
