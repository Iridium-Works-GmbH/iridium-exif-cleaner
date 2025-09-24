package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func DropCTA() fyne.CanvasObject {
	text := widget.NewLabel("Drop image files here\n(.jpg, .jpeg, .png)")
	text.Alignment = fyne.TextAlignCenter

	return container.NewBorder(nil, nil, nil, nil, text)
}
