package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/tahminator/forthepeople/apps/spot/internal/server"
	"github.com/tahminator/forthepeople/apps/spot/internal/settings"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
)

var errNoWebFiles = errors.New("the web files are missing: open spot with `just spot run`")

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
	auth := spotify.NewAuth(ctx, spotify.DefaultEndpoint(), desktop.OpenURL)
	player := spotify.NewPlayer(spotify.APIURL, auth, time.Second)
	store := settings.NewStore(filepath.Join(configDir, "spot", "settings.json"))

	return desktop.Run(server.New(server.Options{
		Auth:     auth,
		Player:   player,
		Settings: store,
		CopyText: desktop.CopyText,
		WebDir:   webDir,
	}))
}

func findWebDir() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(filepath.Dir(executable), "..", "Resources", "web")

	if _, err := os.Stat(filepath.Join(dir, "index.html")); err != nil {
		return "", errNoWebFiles
	}

	return dir, nil
}
