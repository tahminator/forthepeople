package taskbar

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

const samplesPerSide = 8

type glyph int

const (
	glyphPrevious glyph = iota
	glyphPlay
	glyphPause
	glyphNext
)

type point struct {
	x, y float64
}

func shapes(g glyph) [][]point {
	switch g {
	case glyphPrevious:
		return [][]point{rectangle(0.16, 0.18, 0.28, 0.82), {{0.84, 0.18}, {0.84, 0.82}, {0.32, 0.5}}}
	case glyphPlay:
		return [][]point{{{0.24, 0.12}, {0.86, 0.5}, {0.24, 0.88}}}
	case glyphPause:
		return [][]point{rectangle(0.2, 0.14, 0.42, 0.86), rectangle(0.58, 0.14, 0.8, 0.86)}
	case glyphNext:
		return [][]point{{{0.16, 0.18}, {0.68, 0.5}, {0.16, 0.82}}, rectangle(0.72, 0.18, 0.84, 0.82)}
	default:
		return nil
	}
}

func rectangle(left, top, right, bottom float64) []point {
	return []point{{left, top}, {right, top}, {right, bottom}, {left, bottom}}
}

func draw(g glyph, size int, white bool) ([]byte, error) {
	canvas := image.NewNRGBA(image.Rect(0, 0, size, size))
	outlines := shapes(g)

	ink := color.NRGBA{}
	if white {
		ink = color.NRGBA{R: 0xff, G: 0xff, B: 0xff}
	}

	for y := range size {
		for x := range size {
			ink.A = coverage(outlines, x, y, size)
			canvas.SetNRGBA(x, y, ink)
		}
	}

	var encoded bytes.Buffer
	if err := png.Encode(&encoded, canvas); err != nil {
		return nil, err
	}

	return encoded.Bytes(), nil
}

func coverage(outlines [][]point, x, y, size int) uint8 {
	scale := float64(size * samplesPerSide)
	hits := 0

	for row := range samplesPerSide {
		for column := range samplesPerSide {
			sample := point{
				x: (float64(x*samplesPerSide+column) + 0.5) / scale,
				y: (float64(y*samplesPerSide+row) + 0.5) / scale,
			}

			for _, outline := range outlines {
				if contains(outline, sample) {
					hits++

					break
				}
			}
		}
	}

	return uint8(hits * 0xff / (samplesPerSide * samplesPerSide))
}

func contains(outline []point, sample point) bool {
	inside := false
	previous := outline[len(outline)-1]

	for _, current := range outline {
		if (current.y > sample.y) != (previous.y > sample.y) &&
			sample.x < (previous.x-current.x)*(sample.y-current.y)/(previous.y-current.y)+current.x {
			inside = !inside
		}

		previous = current
	}

	return inside
}
