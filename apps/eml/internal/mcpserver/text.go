package mcpserver

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

var (
	skippedTags = map[atom.Atom]bool{atom.Script: true, atom.Style: true, atom.Head: true, atom.Title: true, atom.Template: true}
	breakBefore = map[atom.Atom]bool{
		atom.Br: true, atom.P: true, atom.Div: true, atom.Tr: true, atom.Li: true, atom.H1: true, atom.H2: true, atom.H3: true,
		atom.H4: true, atom.H5: true, atom.H6: true, atom.Blockquote: true, atom.Table: true, atom.Ul: true, atom.Ol: true, atom.Hr: true, atom.Pre: true,
	}
	breakAfter = map[atom.Atom]bool{
		atom.P: true, atom.Div: true, atom.Tr: true, atom.Li: true, atom.H1: true, atom.H2: true, atom.H3: true,
		atom.H4: true, atom.H5: true, atom.H6: true, atom.Blockquote: true, atom.Table: true, atom.Pre: true,
	}
)

func htmlToText(source string) string {
	tokenizer := html.NewTokenizer(strings.NewReader(source))

	var out strings.Builder

	skip := 0

	for {
		kind := tokenizer.Next()
		if kind == html.ErrorToken {
			return normalizeText(out.String())
		}

		switch kind {
		case html.StartTagToken, html.SelfClosingTagToken:
			name, _ := tokenizer.TagName()
			tag := atom.Lookup(name)

			if skippedTags[tag] && kind == html.StartTagToken {
				skip++
			}

			if breakBefore[tag] {
				out.WriteString("\n")
			}
		case html.EndTagToken:
			name, _ := tokenizer.TagName()
			tag := atom.Lookup(name)

			if skippedTags[tag] && skip > 0 {
				skip--
			}

			if breakAfter[tag] {
				out.WriteString("\n")
			}

			if tag == atom.Td || tag == atom.Th {
				out.WriteString(" ")
			}
		case html.TextToken:
			if skip == 0 {
				out.Write(tokenizer.Text())
			}
		case html.ErrorToken, html.CommentToken, html.DoctypeToken:
		}
	}
}

func normalizeText(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, " ", " ")

	lines := strings.Split(text, "\n")
	result := make([]string, 0, len(lines))
	blank := 0

	for _, line := range lines {
		line = strings.Join(strings.Fields(line), " ")

		if line == "" {
			blank++

			if blank > 1 {
				continue
			}
		} else {
			blank = 0
		}

		result = append(result, line)
	}

	return strings.TrimSpace(strings.Join(result, "\n"))
}

func plainBody(body domain.MessageBody) string {
	if body.Text != nil && strings.TrimSpace(*body.Text) != "" {
		return normalizeText(*body.Text)
	}

	if body.HTML != nil {
		return htmlToText(*body.HTML)
	}

	return ""
}

func textToHTML(text string) string {
	paragraphs := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n")
	rendered := make([]string, 0, len(paragraphs))

	for _, paragraph := range paragraphs {
		escaped := html.EscapeString(paragraph)
		rendered = append(rendered, "<p>"+strings.ReplaceAll(escaped, "\n", "<br>")+"</p>")
	}

	return strings.Join(rendered, "")
}
