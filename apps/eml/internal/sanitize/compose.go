package sanitize

import (
	stdhtml "html"
	"strings"
	"sync"

	"github.com/microcosm-cc/bluemonday"
)

var composedPolicy = sync.OnceValue(func() *bluemonday.Policy {
	policy := bluemonday.NewPolicy()

	policy.AllowElements(
		"p", "br", "div", "span",
		"b", "strong", "i", "em", "u",
		"ul", "ol", "li", "blockquote",
		"pre", "code", "hr",
		"h1", "h2", "h3", "h4", "h5", "h6",
		"table", "thead", "tbody", "tr", "th", "td",
	)
	policy.AllowAttrs("href").OnElements("a")
	policy.AllowURLSchemes("http", "https", "mailto")
	policy.RequireParseableURLs(true)
	policy.AllowRelativeURLs(false)

	return policy
})

func Composed(html string) string {
	return composedPolicy().Sanitize(html)
}

func PlainText(html string) string {
	return strings.TrimSpace(stdhtml.UnescapeString(bluemonday.StrictPolicy().Sanitize(html)))
}
