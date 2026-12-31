package taskbar

type Action string

const (
	ActionPrevious Action = "previous"
	ActionToggle   Action = "toggle"
	ActionNext     Action = "next"
)

type Playback struct {
	Playing   bool
	CanToggle bool
	CanSkip   bool
}

type button struct {
	action  Action
	glyph   glyph
	tooltip string
	enabled bool
}

func buttonsFor(playback Playback) []button {
	toggle := button{action: ActionToggle, glyph: glyphPlay, tooltip: "Play", enabled: playback.CanToggle}
	if playback.Playing {
		toggle.glyph = glyphPause
		toggle.tooltip = "Pause"
	}

	return []button{
		{action: ActionPrevious, glyph: glyphPrevious, tooltip: "Previous", enabled: playback.CanSkip},
		toggle,
		{action: ActionNext, glyph: glyphNext, tooltip: "Next", enabled: playback.CanSkip},
	}
}
