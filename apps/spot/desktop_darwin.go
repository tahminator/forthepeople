package main

import (
	"errors"
	"net/http"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var errNotCopied = errors.New("macOS didn't accept the text")

type desktop struct {
	app *application.App
}

func newDesktop() *desktop {
	return &desktop{}
}

func (d *desktop) Run(handler http.Handler) error {
	d.app = application.New(application.Options{
		Name:        "spot",
		Description: "Spotify playback test",
		Assets: application.AssetOptions{
			Handler:        handler,
			DisableLogging: true,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	d.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:           "spot",
		Width:           480,
		Height:          860,
		MinWidth:        390,
		MinHeight:       600,
		URL:             "/",
		DevToolsEnabled: true,
		Mac: application.MacWindow{
			WebviewPreferences: application.MacWebviewPreferences{
				EnableAutoplayWithoutUserAction: application.Enabled,
			},
		},
	})

	return d.app.Run()
}

func (d *desktop) OpenURL(url string) error {
	return d.app.Browser.OpenURL(url)
}

func (d *desktop) CopyText(text string) error {
	if !d.app.Clipboard.SetText(text) {
		return errNotCopied
	}

	return nil
}
