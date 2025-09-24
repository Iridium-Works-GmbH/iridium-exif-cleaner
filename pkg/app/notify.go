package app

import "fyne.io/fyne/v2"

func (a *App) notify(
	title string,
	message string,
) {
	notification := fyne.NewNotification(title, message)
	a.app.SendNotification(notification)
}
