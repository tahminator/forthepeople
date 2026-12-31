package main

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"

	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/keychain"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/server"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/signin"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/update"
)

var (
	version   = "0.0.0"
	serverURL = "https://spot.tahmid.io"
	updateURL = "https://github.com/tahminator/forthepeople/releases/latest/download/spot-update.json"
	updateKey = ""
)

//go:embed all:web
var embedded embed.FS

var errNoWebFiles = errors.New("the web files are missing: open spot with `just spot desktop`")

func main() {
	if err := run(); err != nil {
		slog.Error("spot stopped", slog.Any("error", err))
		os.Exit(1)
	}
}

func run() error {
	web, err := webFiles()
	if err != nil {
		return err
	}

	target, err := url.Parse(serverURL)
	if err != nil {
		return err
	}

	removeDirectSpotifyLogin()

	hostname, err := os.Hostname()
	if err != nil {
		slog.Warn("computer name not found", "err", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	desktop := newDesktop(updateConfig{version: version, url: updateURL, key: updateKey})

	auth := signin.New(ctx, signin.Options{ServerURL: serverURL, OpenURL: desktop.OpenURL, Sessions: keychain.Store{}})

	return desktop.Run(server.New(server.Options{
		Auth:      auth,
		Player:    desktop,
		Startup:   desktop,
		Updates:   update.New(ctx, desktop, updateKey != ""),
		ServerURL: target,
		OpenURL:   desktop.OpenURL,
		Web:       web,
		Hostname:  hostname,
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

func webFiles() (fs.FS, error) {
	files, err := fs.Sub(embedded, "web")
	if err != nil {
		return nil, err
	}

	if _, err := fs.Stat(files, "index.html"); err != nil {
		return nil, errNoWebFiles
	}

	return files, nil
}
