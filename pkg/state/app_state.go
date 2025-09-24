package state

import (
	"iridium-exif-cleaner/pkg/storage"
	"iridium-exif-cleaner/pkg/ui"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

type AppState struct {
	window     fyne.Window
	dimensions fyne.Size

	AdHoc *DropFiles
}

func New(
	app fyne.App,
) *AppState {
	// TODO move to config & make persisted resize
	dimensions := fyne.Size{Width: 600, Height: 400}

	return &AppState{
		window:     ui.CreateWindow(app, dimensions),
		dimensions: dimensions,

		AdHoc: NewDropFiles(),
	}
}

func (s *AppState) Run() {
	storage.LogDebug("Wiring up UI Handlers")
	s.window.SetOnDropped(s.onDrop)

	storage.LogDebug("Constructing element stack")
	flowContent := container.NewVBox(
		s.AdHoc.Widget(),
		ui.DropCTA(),
	)

	// Use border container to position logo at bottom
	link, err := ui.IridiumLink(s.dimensions, 10)
	if err != nil {
		panic(err)
	}

	content := container.NewBorder(
		nil,
		link,
		nil,
		nil,
		flowContent,
	)

	scrollContainer := container.NewScroll(content)

	s.window.SetContent(scrollContainer)
	storage.LogInfo("UI setup completed")

	go s.processQueue()

	s.window.ShowAndRun()
}
