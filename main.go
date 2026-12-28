// PramaanTick unlocks and verifies e-Aadhaar PDFs on your own computer.
package main

import (
	"embed"
	"io/fs"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "check" || os.Args[1] == "help" || os.Args[1] == "--help") {
		os.Exit(cli(os.Args[1:], os.Stdout, os.Stderr))
	}
	web, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}
	app := &App{}
	err = wails.Run(&options.App{
		Title: "PramaanTick", Width: 1280, Height: 720, MinWidth: 960, MinHeight: 540,
		AssetServer:      &assetserver.Options{Assets: web},
		BackgroundColour: options.NewRGB(255, 255, 255),
		OnStartup:        app.startup,
		DragAndDrop:      &options.DragAndDrop{EnableFileDrop: true, DisableWebViewDrop: true},
		Mac:              &mac.Options{Appearance: mac.NSAppearanceNameAqua},
		Windows:          &windows.Options{Theme: windows.Light},
		Bind:             []interface{}{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}
