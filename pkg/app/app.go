package app

import (
	"iridium-exif-cleaner/pkg/state"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

type App struct {
	app fyne.App

	state *state.AppState
}

func New() *App {
	myApp := app.NewWithID("com.iridium-works.exif-cleaner")

	appInstance := &App{
		app: myApp,

		state: state.New(myApp),
	}

	return appInstance
}
