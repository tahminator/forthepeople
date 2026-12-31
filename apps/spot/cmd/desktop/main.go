package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/hosted"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/keychain"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/server"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/settings"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/signin"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
)

const serverURL = "https://spot.tahmid.io"

var version = "0.0.0"

var errNoWebFiles = errors.New("the web files are missing: open spot with `just spot desktop`")

func main() {
	if err := run(); err != nil {
		slog.Error("spot stopped", slog.Any("error", err))
		os.Exit(1)
	}
}

func run() error {
	webDir, err := findWebDir()
	if err != nil {
		return err
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	desktop := newDesktop()

	auth, err := signin.New(ctx, signin.Options{
		Endpoint: spotify.Endpoint(oauth2.AuthStyleInParams),
		APIURL:   spotify.APIURL,
		OpenURL:  desktop.OpenURL,
		Hosted:   hosted.NewClient(serverURL),
		Settings: settings.NewStore(filepath.Join(configDir, "spot", "settings.json")),
		Tokens:   keychain.Store{},
	})
	if err != nil {
		return err
	}

	go auth.Report()

	return desktop.Run(server.New(server.Options{Auth: auth, WebDir: webDir, Version: version}))
}

func findWebDir() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(filepath.Dir(executable), "..", "Resources", "web")
	if runtime.GOOS == "windows" {
		dir = filepath.Join(filepath.Dir(executable), "web")
	}

	if _, err := os.Stat(filepath.Join(dir, "index.html")); err != nil {
		return "", errNoWebFiles
	}

	return dir, nil
}
