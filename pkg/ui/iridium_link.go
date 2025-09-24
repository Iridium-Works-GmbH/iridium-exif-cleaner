package ui

import (
	_ "embed"
	"log"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func IridiumLink(
	appDimensions fyne.Size,
	margin float32,
) (*widget.Hyperlink, error) {
	addr, err := url.Parse("https://iridium-works.com")
	if err != nil {
		log.Fatal(err)
	}
	link := widget.NewHyperlink("Made with ❤️ by Iridium Works GmbH", addr)
	link.Alignment = fyne.TextAlignCenter

	return link, nil
}
