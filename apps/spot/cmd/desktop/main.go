package main

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"runtime"

	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/keychain"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/server"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/signin"
)

var (
	version   = "0.0.0"
	serverURL = "https://spot.tahmid.io"
)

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

	target, err := url.Parse(serverURL)
	if err != nil {
		return err
	}

	removeDirectSpotifyLogin()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	desktop := newDesktop()

	auth := signin.New(ctx, signin.Options{ServerURL: serverURL, OpenURL: desktop.OpenURL, Sessions: keychain.Store{}})

	return desktop.Run(server.New(server.Options{
		Auth:      auth,
		ServerURL: target,
		OpenURL:   desktop.OpenURL,
		WebDir:    webDir,
		Version:   version,
	}))
}

func removeDirectSpotifyLogin() {
	if err := (keychain.Store{}).DeleteDirectSpotifyLogin(); err != nil {
		slog.Warn("old Spotify login not removed", "err", err)
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		return
	}

	if err := os.Remove(filepath.Join(configDir, "spot", "settings.json")); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Warn("old settings not removed", "err", err)
	}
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
