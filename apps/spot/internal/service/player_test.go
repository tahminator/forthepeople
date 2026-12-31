package service

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
	"github.com/tahminator/forthepeople/internal/secret"
)

type fakeTokens struct {
	err error
}

func (f fakeTokens) AccessToken(context.Context, uuid.UUID) (domain.AccessToken, error) {
	return domain.AccessToken{Value: secret.New("access")}, f.err
}

type fakePlayerAPI struct {
	PlayerAPI

	results  spotify.SearchResults
	commands []domain.PlayerCommand
}

func (f *fakePlayerAPI) Search(context.Context, secret.String, string, []domain.MusicKind) (spotify.SearchResults, error) {
	return f.results, nil
}

func (f *fakePlayerAPI) Control(_ context.Context, _ secret.String, command domain.PlayerCommand) error {
	f.commands = append(f.commands, command)

	return nil
}

func TestSearchSkipsMissingItemsAndNamesOwners(t *testing.T) {
	api := &fakePlayerAPI{}

	err := json.Unmarshal([]byte(`{
		"tracks": {"items": [{"name": "Song", "uri": "spotify:track:1", "duration_ms": 3000, "artists": [{"name": "One"}], "album": {"name": "Album"}}]},
		"playlists": {"items": [null, {"name": "Mix", "uri": "spotify:playlist:1", "owner": {"id": "ada", "display_name": "Ada"}}]}
	}`), &api.results)
	if err != nil {
		t.Fatal(err)
	}

	got, err := NewPlayerService(fakeTokens{}, api).Search(t.Context(), uuid.New(), "song", domain.MusicKinds())
	if err != nil {
		t.Fatal(err)
	}

	want := []domain.MusicItem{
		{Kind: domain.MusicTrack, Name: "Song", By: []string{"One"}, Album: "Album", URI: "spotify:track:1", Duration: 3 * time.Second},
		{Kind: domain.MusicPlaylist, Name: "Mix", By: []string{"Ada"}, URI: "spotify:playlist:1"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Search() = %+v, want %+v", got, want)
	}
}

func TestControlNeedsAConnection(t *testing.T) {
	api := &fakePlayerAPI{}

	err := NewPlayerService(fakeTokens{err: domain.ErrNotConnected}, api).Control(t.Context(), uuid.New(), domain.PlayerCommand{Action: domain.ActionPause})
	if !errors.Is(err, domain.ErrNotConnected) || len(api.commands) != 0 {
		t.Fatalf("Control() = %v after %d commands, want ErrNotConnected and none", err, len(api.commands))
	}
}
