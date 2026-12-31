//go:build darwin || windows

package main

import (
	"net/http"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const macTitleBarHeight = 32

var (
	lightTitleBar = &application.WindowTheme{
		TitleBarColour:  application.NewRGBPtr(0xf2, 0xf2, 0xf7),
		TitleTextColour: application.NewRGBPtr(0x00, 0x00, 0x00),
	}
	darkTitleBar = &application.WindowTheme{
		TitleBarColour:  application.NewRGBPtr(0x00, 0x00, 0x00),
		TitleTextColour: application.NewRGBPtr(0xff, 0xff, 0xff),
	}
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
			TitleBar:                application.MacTitleBarHidden,
			InvisibleTitleBarHeight: macTitleBarHeight,
			WebviewPreferences: application.MacWebviewPreferences{
				EnableAutoplayWithoutUserAction: application.Enabled,
			},
		},
		Windows: application.WindowsWindow{
			DisableIcon: true,
			CustomTheme: application.ThemeSettings{
				LightModeActive:   lightTitleBar,
				LightModeInactive: lightTitleBar,
				DarkModeActive:    darkTitleBar,
				DarkModeInactive:  darkTitleBar,
			},
		},
	})

	return d.app.Run()
}

func (d *desktop) OpenURL(url string) error {
	return d.app.Browser.OpenURL(url)
}
