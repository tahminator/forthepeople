package imap

import (
	"bytes"
	"encoding/base64"
	"html"
	"io"
	"mime/quotedprintable"
	"regexp"
	"strings"
	"unicode"

	imapv2 "github.com/emersion/go-imap/v2"
	"github.com/emersion/go-message/charset"
)

const (
	snippetRunes = 200
	snippetBytes = 4096
)

var (
	htmlBlocks = regexp.MustCompile(`(?is)<(script|style|head)[^>]*>.*?(</(script|style|head)>|$)`)
	htmlTags   = regexp.MustCompile(`(?s)<[^>]*>?`)
)

func decodeSnippet(raw []byte, part *imapv2.BodyStructureSinglePart) string {
	var reader io.Reader = bytes.NewReader(raw)

	switch strings.ToLower(part.Encoding) {
	case "base64":
		cleaned := strings.Map(func(r rune) rune {
			if unicode.IsSpace(r) {
				return -1
			}

			return r
		}, string(raw))

		cleaned = cleaned[:len(cleaned)/4*4]

		decoded, _ := base64.StdEncoding.DecodeString(cleaned)
		reader = bytes.NewReader(decoded)
	case "quoted-printable":
		reader = quotedprintable.NewReader(reader)
	}

	if name := part.Params["charset"]; name != "" {
		if converted, err := charset.Reader(name, reader); err == nil {
			reader = converted
		}
	}

	data, _ := io.ReadAll(io.LimitReader(reader, snippetBytes*2))
	text := strings.ToValidUTF8(string(data), "")

	if strings.EqualFold(part.Subtype, "html") {
		text = stripHTML(text)
	}

	return truncateRunes(strings.Join(strings.Fields(text), " "), snippetRunes)
}

func stripHTML(source string) string {
	source = htmlBlocks.ReplaceAllString(source, " ")
	source = htmlTags.ReplaceAllString(source, " ")

	return html.UnescapeString(source)
}

func truncateRunes(text string, limit int) string {
	runes := []rune(text)

	if len(runes) <= limit {
		return text
	}

	return string(runes[:limit])
}
