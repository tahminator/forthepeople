//go:build darwin || windows

package main

import (
	"net/http"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type desktop struct {
	app *application.App
}

func newDesktop() *desktop {
	return &desktop{}
}

func (d *desktop) Run(handler http.Handler) error {
	d.app = application.New(application.Options{
		Name:        "spot",
		Description: "A Spotify client",
		Assets: application.AssetOptions{
			Handler:        handler,
			DisableLogging: true,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Windows: application.WindowsOptions{
			AdditionalBrowserArgs: []string{"--autoplay-policy=no-user-gesture-required"},
		},
	})

	d.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "spot",
		Width:     1100,
		Height:    780,
		MinWidth:  400,
		MinHeight: 600,
		URL:       "/",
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
