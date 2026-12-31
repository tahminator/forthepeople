package mcpserver

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const (
	maxSongs   = 100
	spotifyWeb = "open.spotify.com"
)

var musicID = regexp.MustCompile(`^[A-Za-z0-9]+$`)

func setMusic(command *domain.PlayerCommand, links []string) error {
	if len(links) > maxSongs {
		return mcpkit.InvalidParams("uris can have at most %d songs", maxSongs)
	}

	for _, link := range links {
		kind, uri, err := parseMusic(link)
		if err != nil {
			return err
		}

		if kind == domain.MusicTrack {
			command.TrackURIs = append(command.TrackURIs, uri)

			continue
		}

		if len(links) > 1 {
			return mcpkit.InvalidParams("uris can have several songs or one album, artist or playlist, not both")
		}

		command.ContextURI = uri
	}

	return nil
}

func parseMusic(link string) (domain.MusicKind, string, error) {
	parts := strings.Split(strings.TrimPrefix(link, "spotify:"), ":")

	if parsed, err := url.Parse(link); err == nil && parsed.Host == spotifyWeb {
		parts = strings.Split(strings.Trim(parsed.Path, "/"), "/")
		parts = parts[max(len(parts)-2, 0):]
	}

	if len(parts) != 2 || !domain.MusicKind(parts[0]).Valid() || !musicID.MatchString(parts[1]) {
		return "", "", mcpkit.InvalidParams("%q is not a Spotify song, album, artist or playlist; pass a uri from search_music", link)
	}

	return domain.MusicKind(parts[0]), "spotify:" + strings.Join(parts, ":"), nil
}
