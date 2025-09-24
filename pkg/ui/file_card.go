package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

var nameStyle = fyne.TextStyle{Bold: true, Monospace: true}
var pathStyle = fyne.TextStyle{Monospace: true, Italic: true}

func FileCard(
	uri fyne.URI,
	hasExif bool,
	keys int,
) fyne.CanvasObject {
	name := makeName(uri.Name())
	path := makePath(uri.Path())

	var amount *canvas.Text
	if hasExif {
		label := fmt.Sprintf("Contains: %d", keys)
		amount = canvas.NewText(label, theme.WarningColor())
	} else {
		label := fmt.Sprintf("Removed: %d", keys)
		amount = canvas.NewText(label, theme.SuccessColor())
	}

	leftContent := container.NewVBox(name, path)

	// icons have to be fresh pointers
	rightContent := widget.NewIcon(theme.NewSuccessThemedResource(theme.ConfirmIcon()))
	if hasExif {
		rightContent = widget.NewIcon(theme.NewErrorThemedResource(theme.WarningIcon()))
	}

	card := container.NewHBox(
		leftContent,
		layout.NewSpacer(),
		amount,
		rightContent,
	)

	return card
}

func makeName(fullName string) *canvas.Text {
	const maxLetters = 42 // TODO calculate on TextSize
	displayValue := truncateTo(fullName, maxLetters)

	if len(displayValue) > maxLetters {
		displayValue = displayValue[:maxLetters-3] + "..."
	}

	name := canvas.NewText(displayValue, theme.ForegroundColor())
	name.TextStyle = nameStyle
	name.TextSize = 18

	return name
}

func makePath(fullPath string) *canvas.Text {
	const maxLetters = 64 // TODO calculate on TextSize
	displayValue := truncateTo(fullPath, maxLetters)

	path := canvas.NewText(displayValue, theme.DisabledColor())
	path.TextStyle = pathStyle
	path.TextSize = 12

	return path
}

func truncateTo(
	original string,
	maxLength int,
) string {
	if len(original) <= maxLength {
		return original
	}

	return original[:maxLength-3] + "..."
}
