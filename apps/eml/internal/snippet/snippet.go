package snippet

import (
	"html"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxRunes     = 200
	workingRunes = 4 * MaxRunes
)

var (
	entity       = regexp.MustCompile(`&(?:#[0-9]{1,7}|#[xX][0-9a-fA-F]{1,6}|[a-zA-Z][a-zA-Z0-9]{1,31});`)
	cssRule      = regexp.MustCompile(`\{\s*-?[a-zA-Z-]+\s*:[^{}]*\}`)
	imageTag     = regexp.MustCompile(`(?i)\[(?:image|img|cid):[^\]]*\]`)
	markdownLink = regexp.MustCompile(`(?i)\[([^\]]{0,200})\]\((?:https?://|mailto:)[^)\s]*\)?`)
	wrappedLink  = regexp.MustCompile(`(?i)[(\[<]\s*(?:https?://|mailto:|www\.)[^\s)\]>]*\s*[)\]>]`)
	bareLink     = regexp.MustCompile(`(?i)(?:https?://|mailto:|www\.)\S+`)

	boilerplate = regexp.MustCompile(`(?i)(?:` + strings.Join([]string{
		`(?:if\s+you(?:\s+are|'re|’re)\s+)?(?:having\s+)?(?:trouble|problems?|issues?|difficulty)\s+(?:viewing|reading|seeing|displaying)(?:\s+(?:this|the|our)\s+(?:e-?mail|message|newsletter)|\?)`,
		`(?:can't|can’t|cannot|unable\s+to)\s+(?:see|view|read|display)\s+(?:this|the|our)\s+(?:e-?mail|message|newsletter|images?)`,
		`(?:(?:this|the)\s+)?(?:e-?mail|message|newsletter)\s+(?:is\s+)?not\s+(?:displaying|showing|rendering)(?:\s+(?:correctly|properly))?`,
		`(?:please\s+)?(?:click|tap)\s+here\s+to\s+view(?:\s+(?:it|this|the|our)(?:\s+(?:e-?mail|message|newsletter))?)?\s+(?:online|in\s+(?:your|a|the)\s+(?:web\s+)?browser|as\s+a\s+web\s*page)`,
		`(?:please\s+)?(?:click|tap)\s+here(?:[.!]|\s*$)`,
		`view\s+(?:(?:it|this|the|our)\s+)?(?:(?:e-?mail|message|newsletter)\s+)?(?:in\s+(?:your|a|the)(?:\s+(?:web\s+)?browser|\s*$)|as\s+a\s+web\s*page)`,
		`view\s+(?:it|(?:this|the|our)\s+(?:e-?mail|message|newsletter))\s+online`,
		`view\s+(?:the\s+)?(?:online|web|browser)\s+version`,
		`sent\s+from\s+my\s+(?:iphone|ipad|android(?:\s+device)?|mobile(?:\s+device)?|samsung(?:\s+galaxy)?\s+(?:smartphone|device))`,
		`get\s+outlook\s+for\s+(?:ios|android)`,
	}, "|") + `)\s*[?.!:,|]?`)

	quoteHeader = regexp.MustCompile(
		`\bOn\s[^.!?\n]*?\d.*?\swrote:|(?i:-{2,}\s*original\s+message\s*-{2,})|_{5,}\s*From:|\bFrom:\s.*?\s(?:Sent|Date):\s`,
	)
	forwardMarker = regexp.MustCompile(`(?i)^[\s\-_=*]*(?:begin\s+)?forwarded\s+message[\s\-_=*:]*$`)

	separator        = regexp.MustCompile(`-{3,}|={3,}|_{3,}|\*{2,}|~{3,}|#{3,}|\.{4,}|[•·─━]{2,}`)
	emptyWrapper     = regexp.MustCompile(`\(\s*\)|\[\s*\]|<\s*>`)
	spaceBeforePunct = regexp.MustCompile(`\s+([,.!?;)\]])`)
	greeting         = regexp.MustCompile(`(?i)^(?:hi|hello|hey|hiya|dear|greetings|good\s+(?:morning|afternoon|evening))\b[^,!:.?]{0,40}[,!:]\s+`)

	linkWords        = []string{"http", "www.", "mailto:"}
	boilerplateWords = []string{"view", "here", "trouble", "problem", "issue", "difficult", "can't", "can’t", "cannot", "unable", " not ", "sent from", "outlook"}
	quoteWords       = []string{"wrote:", "from:", "original message"}
	separatorRuns    = []string{"---", "===", "___", "**", "~~~", "###", "....", "••", "··", "──", "━━"}
)

func Clean(text string) (preview string, readable bool) {
	visible := strings.Map(dropInvisible, entity.ReplaceAllStringFunc(text, html.UnescapeString))
	preview, onlyLinks := readableText(visible)

	if preview != "" {
		return preview, true
	}

	if onlyLinks {
		return truncate(collapse(visible), MaxRunes), false
	}

	return "", false
}

func readableText(text string) (preview string, onlyLinks bool) {
	text = dropCSS(bodyLines(text))
	text = imageTag.ReplaceAllString(text, " ")

	if containsAny(strings.ToLower(text), linkWords) {
		text = markdownLink.ReplaceAllString(text, " $1 ")
		text = wrappedLink.ReplaceAllString(text, " ")
		text = bareLink.ReplaceAllString(text, " ")
	}

	text = truncate(collapse(text), workingRunes)
	if text == "" {
		return "", true
	}

	lower := strings.ToLower(text)

	if containsAny(lower, boilerplateWords) {
		text = boilerplate.ReplaceAllString(text, " ")
	}

	if containsAny(lower, quoteWords) {
		text = cutQuote(text)
	}

	if containsAny(text, separatorRuns) {
		text = separator.ReplaceAllString(text, " ")
	}

	text = emptyWrapper.ReplaceAllString(text, " ")
	text = spaceBeforePunct.ReplaceAllString(collapse(text), "$1")
	text = strings.TrimRight(strings.TrimLeft(text, " |•·-–—:,;.!?)]"), " |•·-–—:,;(")

	return truncate(dropGreeting(text), MaxRunes), false
}

func containsAny(text string, words []string) bool {
	for _, word := range words {
		if strings.Contains(text, word) {
			return true
		}
	}

	return false
}

func dropInvisible(r rune) rune {
	switch r {
	case '\u200b', '\u200c', '\u200d', '\u200e', '\u200f', '\u2060', '\ufeff', '\u034f', '\u00ad', '\u180e',
		'\u2800', '\u3164', '\u115f', '\u1160', '\uffa0':
		return -1
	}

	return r
}

func bodyLines(text string) string {
	var out strings.Builder

	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)

		if line == "--" {
			break
		}

		if strings.HasPrefix(line, ">") {
			continue
		}

		out.WriteString(line)
		out.WriteByte(' ')
	}

	return collapse(out.String())
}

func dropCSS(text string) string {
	rules := cssRule.FindAllStringIndex(text, -1)
	if len(rules) == 0 {
		return text
	}

	return strings.TrimLeft(text[rules[len(rules)-1][1]:], "} ")
}

func cutQuote(text string) string {
	header := quoteHeader.FindStringIndex(text)
	if header == nil {
		return text
	}

	before := text[:header[0]]

	if strings.TrimSpace(before) == "" || forwardMarker.MatchString(before) {
		return text
	}

	return before
}

func dropGreeting(text string) string {
	match := greeting.FindStringIndex(text)
	if match == nil || match[1] == len(text) {
		return text
	}

	rest := text[match[1]:]
	first, size := utf8.DecodeRuneInString(rest)

	return string(unicode.ToUpper(first)) + rest[size:]
}

func collapse(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func truncate(text string, limit int) string {
	count := 0

	for i := range text {
		if count == limit {
			return strings.TrimSpace(text[:i])
		}

		count++
	}

	return text
}
