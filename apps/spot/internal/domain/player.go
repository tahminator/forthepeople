package domain

import (
	"fmt"
	"slices"
	"time"

	"github.com/tahminator/forthepeople/internal/errs"
)

var (
	ErrNoActiveDevice  = fmt.Errorf("%w: no device is active; pass a deviceId from list_devices, or ask the person to open Spotify or spot on one", errs.ErrConflict)
	ErrPlayerRefused   = fmt.Errorf("%w: Spotify refused this; the player may already be in that state, or the device or song may not allow it", errs.ErrConflict)
	ErrPremiumRequired = fmt.Errorf("%w: controlling playback needs Spotify Premium", errs.ErrNotAllowed)
	ErrUnknownTarget   = fmt.Errorf("%w: Spotify doesn't know this device or music", errs.ErrInvalid)
)

type RepeatMode string

const (
	RepeatOff     RepeatMode = "off"
	RepeatContext RepeatMode = "context"
	RepeatTrack   RepeatMode = "track"
)

func RepeatModes() []RepeatMode {
	return []RepeatMode{RepeatOff, RepeatContext, RepeatTrack}
}

func (m RepeatMode) Valid() bool {
	return slices.Contains(RepeatModes(), m)
}

type MusicKind string

const (
	MusicTrack    MusicKind = "track"
	MusicAlbum    MusicKind = "album"
	MusicArtist   MusicKind = "artist"
	MusicPlaylist MusicKind = "playlist"
)

func MusicKinds() []MusicKind {
	return []MusicKind{MusicTrack, MusicAlbum, MusicArtist, MusicPlaylist}
}

func (k MusicKind) Valid() bool {
	return slices.Contains(MusicKinds(), k)
}

type MusicItem struct {
	Kind     MusicKind
	Name     string
	By       []string
	Album    string
	URI      string
	URL      string
	Duration time.Duration
}

type Device struct {
	ID             string
	Name           string
	Type           string
	Active         bool
	Restricted     bool
	SupportsVolume bool
	VolumePercent  *int
}

type PlayerAction int

const (
	ActionPlay PlayerAction = iota
	ActionPause
	ActionNext
	ActionPrevious
	ActionSeek
	ActionVolume
	ActionShuffle
	ActionRepeat
	ActionQueue
	ActionTransfer
)

type PlayerCommand struct {
	Action        PlayerAction
	DeviceID      string
	TrackURIs     []string
	ContextURI    string
	Position      time.Duration
	VolumePercent int
	Shuffle       bool
	Repeat        RepeatMode
}
