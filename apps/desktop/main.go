package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

// main is the application's entry point. It creates the application and its
// main window, then runs until the user quits.
func main() {
	// 'Assets' configures the asset server with the 'FS' variable pointing to the frontend files.
	// 'Mac' options tailor the application when running on macOS.
	app := application.New(application.Options{
		Name:        "Fluemail",
		Description: "Open source desktop e-mail client",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Fluemail",
		Width:            1280,
		Height:           800,
		BackgroundColour: application.NewRGB(255, 255, 255),
		URL:              "/",
	})

	// Run blocks until the application exits.
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
