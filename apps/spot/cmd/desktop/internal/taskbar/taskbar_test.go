package taskbar

import (
	"bytes"
	"image/png"
	"testing"
)

func TestButtonsFor(t *testing.T) {
	tests := []struct {
		name     string
		playback Playback
		tooltip  string
		glyph    glyph
		enabled  [3]bool
	}{
		{name: "nothing to play", tooltip: "Play", glyph: glyphPlay},
		{name: "playing", playback: Playback{Playing: true, CanToggle: true, CanSkip: true}, tooltip: "Pause", glyph: glyphPause, enabled: [3]bool{true, true, true}},
		{name: "paused with no device", playback: Playback{CanToggle: true}, tooltip: "Play", glyph: glyphPlay, enabled: [3]bool{false, true, false}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			buttons := buttonsFor(test.playback)

			for i, action := range []Action{ActionPrevious, ActionToggle, ActionNext} {
				if buttons[i].action != action || buttons[i].enabled != test.enabled[i] {
					t.Errorf("button %d = %+v, want %s enabled %t", i, buttons[i], action, test.enabled[i])
				}
			}

			if buttons[1].tooltip != test.tooltip || buttons[1].glyph != test.glyph {
				t.Errorf("toggle = %+v, want %s", buttons[1], test.tooltip)
			}
		})
	}
}

func TestDraw(t *testing.T) {
	for _, g := range []glyph{glyphPrevious, glyphPlay, glyphPause, glyphNext} {
		encoded, err := draw(g, 16, true)
		if err != nil {
			t.Fatal(err)
		}

		picture, err := png.Decode(bytes.NewReader(encoded))
		if err != nil {
			t.Fatal(err)
		}

		if _, _, _, corner := picture.At(0, 0).RGBA(); corner != 0 {
			t.Errorf("glyph %d fills its corner", g)
		}

		filled := 0
		for y := range 16 {
			for x := range 16 {
				if _, _, _, alpha := picture.At(x, y).RGBA(); alpha == 0xffff {
					filled++
				}
			}
		}

		if filled < 30 {
			t.Errorf("glyph %d has %d solid pixels", g, filled)
		}
	}
}
