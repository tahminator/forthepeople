package service

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
	"github.com/tahminator/forthepeople/internal/secret"
)

type TokenSource interface {
	AccessToken(ctx context.Context, userID uuid.UUID) (domain.AccessToken, error)
}

type PlayerAPI interface {
	Search(ctx context.Context, token secret.String, text string, kinds []domain.MusicKind) (spotify.SearchResults, error)
	Devices(ctx context.Context, token secret.String) ([]spotify.Device, error)
	Control(ctx context.Context, token secret.String, command domain.PlayerCommand) error
}

type PlayerService struct {
	tokens TokenSource
	api    PlayerAPI
}

func NewPlayerService(tokens TokenSource, api PlayerAPI) *PlayerService {
	return &PlayerService{tokens: tokens, api: api}
}

func (s *PlayerService) Search(ctx context.Context, userID uuid.UUID, text string, kinds []domain.MusicKind) ([]domain.MusicItem, error) {
	token, err := s.tokens.AccessToken(ctx, userID)
	if err != nil {
		return nil, err
	}

	results, err := s.api.Search(ctx, token.Value, text, kinds)
	if err != nil {
		return nil, err
	}

	items := musicItems(domain.MusicTrack, results.Tracks)
	items = append(items, musicItems(domain.MusicAlbum, results.Albums)...)
	items = append(items, musicItems(domain.MusicArtist, results.Artists)...)
	items = append(items, musicItems(domain.MusicPlaylist, results.Playlists)...)

	return items, nil
}

func (s *PlayerService) Devices(ctx context.Context, userID uuid.UUID) ([]domain.Device, error) {
	token, err := s.tokens.AccessToken(ctx, userID)
	if err != nil {
		return nil, err
	}

	found, err := s.api.Devices(ctx, token.Value)
	if err != nil {
		return nil, err
	}

	devices := make([]domain.Device, 0, len(found))
	for _, device := range found {
		devices = append(devices, domain.Device(device))
	}

	return devices, nil
}

func (s *PlayerService) Control(ctx context.Context, userID uuid.UUID, command domain.PlayerCommand) error {
	token, err := s.tokens.AccessToken(ctx, userID)
	if err != nil {
		return err
	}

	return s.api.Control(ctx, token.Value, command)
}

func musicItems(kind domain.MusicKind, page spotify.SearchPage) []domain.MusicItem {
	items := make([]domain.MusicItem, 0, len(page.Items))

	for _, found := range page.Items {
		if found == nil {
			continue
		}

		items = append(items, domain.MusicItem{
			Kind:     kind,
			Name:     found.Name,
			By:       madeBy(found),
			Album:    found.Album.Name,
			URI:      found.URI,
			URL:      found.ExternalURLs.Spotify,
			Duration: time.Duration(found.DurationMs) * time.Millisecond,
		})
	}

	return items
}

func madeBy(item *spotify.SearchItem) []string {
	if item.Owner != nil {
		if item.Owner.DisplayName == "" {
			return []string{item.Owner.ID}
		}

		return []string{item.Owner.DisplayName}
	}

	return artistNames(item.Artists)
}

func artistNames(artists []spotify.Artist) []string {
	names := make([]string, 0, len(artists))
	for _, artist := range artists {
		names = append(names, artist.Name)
	}

	return names
}
