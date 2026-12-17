package sanitize

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
)

const (
	svgNamespace   = "http://www.w3.org/2000/svg"
	xlinkNamespace = "http://www.w3.org/1999/xlink"
	svgMaxDepth    = 64
)

var errNotSVG = errors.New("not an svg document")

var svgElements = setOf(
	"svg", "g", "path", "rect", "circle", "ellipse", "line", "polyline", "polygon",
	"defs", "lineargradient", "radialgradient", "stop", "clippath", "mask", "pattern",
	"use", "symbol", "text", "tspan", "style",
)

var svgAttributes = setOf(
	"id", "class", "style", "viewbox", "width", "height", "x", "y", "x1", "y1", "x2", "y2",
	"cx", "cy", "r", "rx", "ry", "fx", "fy", "fr", "d", "points", "transform", "fill",
	"fill-opacity", "fill-rule", "stroke", "stroke-width", "stroke-opacity", "stroke-linecap",
	"stroke-linejoin", "stroke-miterlimit", "stroke-dasharray", "stroke-dashoffset", "opacity",
	"offset", "stop-color", "stop-opacity", "gradientunits", "gradienttransform", "spreadmethod",
	"clip-path", "clip-rule", "clippathunits", "mask", "maskunits", "maskcontentunits",
	"patternunits", "patterncontentunits", "patterntransform", "preserveaspectratio", "version",
	"baseprofile", "display", "visibility", "color", "font-family", "font-size", "font-weight",
	"font-style", "text-anchor", "letter-spacing", "dominant-baseline", "overflow",
	"vector-effect", "paint-order", "dx", "dy",
)

func setOf(values ...string) map[string]struct{} {
	set := make(map[string]struct{}, len(values))

	for _, value := range values {
		set[value] = struct{}{}
	}

	return set
}

type svgWriter struct {
	out     bytes.Buffer
	skip    int
	open    []string
	inStyle bool
	sawRoot bool
}

func SVG(input []byte) ([]byte, error) {
	decoder := xml.NewDecoder(bytes.NewReader(input))
	decoder.Strict = true

	writer := &svgWriter{}

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, errNotSVG
		}

		if err := writer.handle(token); err != nil {
			return nil, err
		}
	}

	if !writer.sawRoot || len(writer.open) != 0 {
		return nil, errNotSVG
	}

	return writer.out.Bytes(), nil
}

func (w *svgWriter) handle(token xml.Token) error {
	switch t := token.(type) {
	case xml.StartElement:
		return w.start(t)
	case xml.EndElement:
		w.end()
	case xml.CharData:
		w.text(t)
	}

	return nil
}

func (w *svgWriter) start(element xml.StartElement) error {
	if w.skip > 0 {
		w.skip++

		return nil
	}

	name := strings.ToLower(element.Name.Local)

	if len(w.open) == 0 {
		if w.sawRoot || name != "svg" {
			return errNotSVG
		}

		w.sawRoot = true
	}

	_, allowed := svgElements[name]
	if !allowed || !svgSpace(element.Name.Space) || len(w.open) >= svgMaxDepth {
		w.skip = 1

		return nil
	}

	w.out.WriteString("<" + element.Name.Local)

	if len(w.open) == 0 {
		w.out.WriteString(` xmlns="` + svgNamespace + `" xmlns:xlink="` + xlinkNamespace + `"`)
	}

	for _, attr := range element.Attr {
		w.attribute(attr)
	}

	w.out.WriteString(">")
	w.open = append(w.open, element.Name.Local)
	w.inStyle = name == "style"

	return nil
}

func svgSpace(space string) bool {
	return space == "" || space == svgNamespace
}

func (w *svgWriter) attribute(attr xml.Attr) {
	local := strings.ToLower(attr.Name.Local)
	value := attr.Value

	if local == "href" && (attr.Name.Space == "" || attr.Name.Space == xlinkNamespace || attr.Name.Space == "xlink") {
		if strings.HasPrefix(strings.TrimSpace(value), "#") {
			w.writeAttr("xlink:href", strings.TrimSpace(value))
		}

		return
	}

	if attr.Name.Space != "" {
		return
	}

	if _, ok := svgAttributes[local]; !ok || !SafeCSS(value) {
		return
	}

	w.writeAttr(attr.Name.Local, value)
}

func (w *svgWriter) writeAttr(name, value string) {
	w.out.WriteString(" " + name + `="`)
	_ = xml.EscapeText(&w.out, []byte(value))
	w.out.WriteString(`"`)
}

func (w *svgWriter) end() {
	if w.skip > 0 {
		w.skip--

		return
	}

	if len(w.open) == 0 {
		return
	}

	last := w.open[len(w.open)-1]
	w.open = w.open[:len(w.open)-1]
	w.inStyle = false
	w.out.WriteString("</" + last + ">")
}

func (w *svgWriter) text(data xml.CharData) {
	if w.skip > 0 || len(w.open) == 0 {
		return
	}

	if w.inStyle && !SafeCSS(string(data)) {
		return
	}

	_ = xml.EscapeText(&w.out, data)
}

func SafeCSS(value string) bool {
	lower := strings.ToLower(value)

	for _, banned := range []string{"@import", "\\", "expression(", "<", "javascript:", "@font-face"} {
		if strings.Contains(lower, banned) {
			return false
		}
	}

	for rest := lower; ; {
		index := strings.Index(rest, "url(")
		if index < 0 {
			return true
		}

		rest = strings.TrimLeft(rest[index+len("url("):], " \t\n\r\"'")
		if !strings.HasPrefix(rest, "#") {
			return false
		}
	}
}
