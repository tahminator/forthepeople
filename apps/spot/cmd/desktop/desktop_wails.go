//go:build darwin || windows

package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/endpoint"

	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/taskbar"
)

const (
	downloadTimeout   = 15 * time.Minute
	macTitleBarHeight = 32
)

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
	app     *application.App
	window  *application.WebviewWindow
	taskbar *taskbar.Bar
	updates updateConfig
}

func newDesktop(updates updateConfig) *desktop {
	d := &desktop{updates: updates}
	d.taskbar = taskbar.New(d.press)

	return d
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
			WndProcInterceptor:    d.taskbar.HandleMessage,
		},
	})

	if err := d.followMovedApp(); err != nil {
		slog.Warn("startup entry not checked", "err", err)
	}

	if d.updates.key != "" {
		if err := d.setUpUpdater(); err != nil {
			return err
		}
	}

	d.window = d.app.Window.NewWithOptions(application.WebviewWindowOptions{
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

func (d *desktop) ShowPlayback(playback taskbar.Playback) {
	application.InvokeAsync(func() {
		d.taskbar.Show(playback)
	})
}

func (d *desktop) press(action taskbar.Action) {
	d.window.ExecJS(fmt.Sprintf(`window.dispatchEvent(new CustomEvent("spot:taskbar", { detail: %q }))`, action))
}

func (d *desktop) setUpUpdater() error {
	key, err := base64.RawURLEncoding.DecodeString(d.updates.key)
	if err != nil {
		return fmt.Errorf("read the update key: %w", err)
	}

	source, err := endpoint.New(endpoint.Config{URL: d.updates.url, HTTPClient: &http.Client{Timeout: downloadTimeout}})
	if err != nil {
		return err
	}

	return d.app.Updater.Init(updater.Config{
		CurrentVersion: d.updates.version,
		Providers:      []updater.Provider{source},
		PublicKey:      key,
	})
}

func (d *desktop) Check(ctx context.Context) (string, error) {
	release, err := d.app.Updater.Check(ctx)
	if err != nil || release == nil {
		return "", err
	}

	return release.Version, nil
}

func (d *desktop) Install(ctx context.Context) error {
	if err := d.app.Updater.DownloadAndInstall(ctx); err != nil {
		return err
	}

	return d.app.Updater.Restart(ctx)
}
