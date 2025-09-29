package ui

import (
	"fyne.io/fyne/v2"
)

const windowTitle = "Iridium EXIF Cleaner"

func CreateWindow(
	app fyne.App,
	dimensions fyne.Size,
) fyne.Window {
	window := app.NewWindow(windowTitle)

	window.Resize(dimensions)
	window.SetFixedSize(false)

	return window
}
