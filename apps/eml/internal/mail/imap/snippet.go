package imap

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime/quotedprintable"
	"strings"
	"unicode"

	imapv2 "github.com/emersion/go-imap/v2"
	"github.com/emersion/go-message/charset"
	xhtml "golang.org/x/net/html"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

const (
	snippetRunes = 200
	snippetBytes = 16384
)

var skippedSnippetTags = map[string]bool{
	"script":   true,
	"style":    true,
	"head":     true,
	"title":    true,
	"template": true,
	"xml":      true,
	"noscript": true,
	"svg":      true,
}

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

	return truncateRunes(mail.CleanSnippet(text), snippetRunes)
}

func isSkippedSnippetTag(tag string) bool {
	return skippedSnippetTags[tag] || strings.HasPrefix(tag, "o:") || strings.HasPrefix(tag, "v:")
}

func stripHTML(source string) string {
	tokenizer := xhtml.NewTokenizer(strings.NewReader(source))

	var out strings.Builder

	skip := 0

	for {
		kind := tokenizer.Next()
		if kind == xhtml.ErrorToken {
			return out.String()
		}

		switch kind {
		case xhtml.StartTagToken:
			name, _ := tokenizer.TagName()
			tag := strings.ToLower(string(name))

			if isSkippedSnippetTag(tag) {
				skip++
			} else {
				out.WriteByte(' ')
			}
		case xhtml.SelfClosingTagToken:
			out.WriteByte(' ')
		case xhtml.EndTagToken:
			name, _ := tokenizer.TagName()
			tag := strings.ToLower(string(name))

			if isSkippedSnippetTag(tag) && skip > 0 {
				skip--
			} else {
				out.WriteByte(' ')
			}
		case xhtml.TextToken:
			if skip == 0 {
				out.Write(tokenizer.Text())
			}
		case xhtml.ErrorToken, xhtml.CommentToken, xhtml.DoctypeToken:
		}
	}
}

func truncateRunes(text string, limit int) string {
	runes := []rune(text)

	if len(runes) <= limit {
		return text
	}

	return string(runes[:limit])
}
