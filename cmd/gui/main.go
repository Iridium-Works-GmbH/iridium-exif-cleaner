package main

import (
	_ "embed"
	"fmt"

	"iridium-exif-cleaner/pkg/app"
	"iridium-exif-cleaner/pkg/storage"
)

func main() {
	// Initialize logger first
	err := storage.InitLogger()
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		// Continue anyway, we'll lose logging but app can still work
	}
	defer storage.CloseLogger()

	storage.LogInfo("Application starting")

	appInstance := app.New()

	storage.LogInfo("Showing main window")
	// hangs until exited
	appInstance.Run()

	storage.LogInfo("Application shutting down")
}
