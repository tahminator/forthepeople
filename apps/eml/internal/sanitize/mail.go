package sanitize

import (
	"bytes"
	"net/url"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"golang.org/x/net/html"
)

type MailOptions struct {
	ResolveContentID func(contentID string) (string, bool)
	ProxyImage       func(remote string) string
}

type MailResult struct {
	HTML         string
	RemoteImages []string
}

func (r MailResult) HasRemoteImages() bool {
	return len(r.RemoteImages) > 0
}

var mailPolicy = newMailPolicy()

func Mail(input string, options MailOptions) MailResult {
	document, err := html.Parse(strings.NewReader(input))
	if err != nil {
		return MailResult{}
	}

	rewriter := &rewriter{options: options, seen: map[string]struct{}{}}
	rewriter.walk(document)

	var rendered bytes.Buffer

	for child := findBody(document).FirstChild; child != nil; child = child.NextSibling {
		if err := html.Render(&rendered, child); err != nil {
			return MailResult{}
		}
	}

	return MailResult{HTML: mailPolicy.Sanitize(rendered.String()), RemoteImages: rewriter.remote}
}

func RemoteImageURLs(input string) []string {
	document, err := html.Parse(strings.NewReader(input))
	if err != nil {
		return nil
	}

	rewriter := &rewriter{seen: map[string]struct{}{}, collectOnly: true}
	rewriter.walk(document)

	return rewriter.remote
}

type rewriter struct {
	options     MailOptions
	seen        map[string]struct{}
	remote      []string
	collectOnly bool
}

func (r *rewriter) walk(node *html.Node) {
	if node.Type == html.ElementNode {
		switch node.Data {
		case "a":
			r.link(node)
		case "img":
			r.image(node)
		}
	}

	for child := node.FirstChild; child != nil; child = child.NextSibling {
		r.walk(child)
	}
}

func (r *rewriter) link(node *html.Node) {
	if r.collectOnly {
		return
	}

	href := attribute(node, "href")
	if href != "" && !safeLink(href) {
		removeAttribute(node, "href")
	}

	setAttribute(node, "target", "_blank")
	setAttribute(node, "rel", "noopener noreferrer")
}

func (r *rewriter) image(node *html.Node) {
	src := strings.TrimSpace(attribute(node, "src"))

	if r.collectOnly {
		if isRemote(src) {
			r.record(src)
		}

		return
	}

	removeAttribute(node, "srcset")

	switch {
	case strings.HasPrefix(strings.ToLower(src), "cid:"):
		r.contentID(node, src[len("cid:"):])
	case isRemote(src):
		r.record(src)
		r.proxy(node, src)
	default:
		removeAttribute(node, "src")
	}
}

func (r *rewriter) contentID(node *html.Node, raw string) {
	id := strings.Trim(strings.TrimSpace(raw), "<>")

	if r.options.ResolveContentID != nil {
		if resolved, ok := r.options.ResolveContentID(id); ok {
			setAttribute(node, "src", resolved)

			return
		}
	}

	removeAttribute(node, "src")
}

func (r *rewriter) proxy(node *html.Node, remote string) {
	if r.options.ProxyImage != nil {
		if proxied := r.options.ProxyImage(remote); proxied != "" {
			setAttribute(node, "src", proxied)

			return
		}
	}

	removeAttribute(node, "src")
}

func (r *rewriter) record(remote string) {
	if _, ok := r.seen[remote]; ok {
		return
	}

	r.seen[remote] = struct{}{}
	r.remote = append(r.remote, remote)
}

func isRemote(src string) bool {
	parsed, err := url.Parse(src)
	if err != nil || parsed.Host == "" {
		return false
	}

	scheme := strings.ToLower(parsed.Scheme)

	return scheme == "http" || scheme == "https"
}

func safeLink(href string) bool {
	parsed, err := url.Parse(strings.TrimSpace(href))
	if err != nil {
		return false
	}

	switch strings.ToLower(parsed.Scheme) {
	case "http", "https":
		return parsed.Host != ""
	case "mailto", "tel":
		return true
	}

	return false
}

func findBody(node *html.Node) *html.Node {
	if node.Type == html.ElementNode && node.Data == "body" {
		return node
	}

	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if body := findBody(child); body != nil {
			return body
		}
	}

	if node.Parent == nil {
		return &html.Node{}
	}

	return nil
}

func attribute(node *html.Node, name string) string {
	for _, attr := range node.Attr {
		if attr.Key == name {
			return attr.Val
		}
	}

	return ""
}

func removeAttribute(node *html.Node, name string) {
	kept := node.Attr[:0]

	for _, attr := range node.Attr {
		if attr.Key != name {
			kept = append(kept, attr)
		}
	}

	node.Attr = kept
}

func setAttribute(node *html.Node, name, value string) {
	removeAttribute(node, name)
	node.Attr = append(node.Attr, html.Attribute{Key: name, Val: value})
}

var (
	numberPattern     = regexp.MustCompile(`^[0-9]{1,4}%?$`)
	alignPattern      = regexp.MustCompile(`^(?i:left|right|center|justify|top|middle|bottom|baseline)$`)
	colorPattern      = regexp.MustCompile(`^(?i:#[0-9a-f]{3,8}|[a-z]{3,20})$`)
	fontSizePattern   = regexp.MustCompile(`^[+-]?[1-7]$`)
	fontFacePattern   = regexp.MustCompile(`^[a-zA-Z0-9 ,'-]{1,100}$`)
	directionPattern  = regexp.MustCompile(`^(?i:ltr|rtl|auto)$`)
	languagePattern   = regexp.MustCompile(`^[a-zA-Z]{2,3}(-[a-zA-Z0-9]{2,8})*$`)
	spanPattern       = regexp.MustCompile(`^[0-9]{1,3}$`)
	targetPattern     = regexp.MustCompile(`^_blank$`)
	relPattern        = regexp.MustCompile(`^noopener noreferrer$`)
	displayPattern    = regexp.MustCompile(`^(?i:block|inline|inline-block|none|table|table-cell|table-row)$`)
	styleValuePattern = regexp.MustCompile(`^[a-zA-Z0-9\s#.,%()'"!+\-/]*$`)
	forbiddenStyle    = []string{"url(", "expression", "javascript", "behavior", "binding", "import", "image-set", "src("}
)

func safeStyleValue(value string) bool {
	if len(value) > 200 || !styleValuePattern.MatchString(value) {
		return false
	}

	lower := strings.ToLower(value)

	for _, forbidden := range forbiddenStyle {
		if strings.Contains(lower, forbidden) {
			return false
		}
	}

	return true
}

func newMailPolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()

	p.AllowElements(
		"a", "abbr", "address", "article", "aside", "b", "bdi", "big", "blockquote", "br", "caption", "center",
		"cite", "code", "col", "colgroup", "dd", "del", "dfn", "div", "dl", "dt", "em", "figcaption", "figure",
		"font", "footer", "h1", "h2", "h3", "h4", "h5", "h6", "header", "hr", "i", "img", "ins", "kbd", "li",
		"mark", "ol", "p", "pre", "q", "s", "samp", "section", "small", "span", "strike", "strong", "sub",
		"sup", "table", "tbody", "td", "tfoot", "th", "thead", "time", "tr", "tt", "u", "ul", "var", "wbr",
	)

	p.SkipElementsContent(
		"script", "style", "iframe", "object", "embed", "noscript", "template", "title", "svg", "math",
		"textarea", "select", "head", "frameset", "noframes", "applet", "audio", "video", "canvas",
		"xml", "o:officedocumentsettings", "o:pixelsperinch",
	)

	p.AllowURLSchemes("http", "https", "mailto", "tel")
	p.AllowRelativeURLs(true)
	p.RequireParseableURLs(true)

	p.AllowAttrs("href").OnElements("a")
	p.AllowAttrs("target").Matching(targetPattern).OnElements("a")
	p.AllowAttrs("rel").Matching(relPattern).OnElements("a")
	p.AllowAttrs("src").OnElements("img")
	p.AllowAttrs("alt", "title").OnElements("img")
	p.AllowAttrs("title").OnElements("abbr", "span", "a")
	p.AllowAttrs("width", "height").Matching(numberPattern).OnElements("img", "table", "td", "th", "col", "tr")
	p.AllowAttrs("align", "valign").Matching(alignPattern).OnElements("div", "p", "table", "td", "th", "tr", "tbody", "thead", "tfoot", "img", "hr", "col", "colgroup", "h1", "h2", "h3", "h4", "h5", "h6")
	p.AllowAttrs("bgcolor").Matching(colorPattern).OnElements("table", "td", "th", "tr", "body", "div")
	p.AllowAttrs("border", "cellpadding", "cellspacing").Matching(numberPattern).OnElements("table")
	p.AllowAttrs("colspan", "rowspan").Matching(spanPattern).OnElements("td", "th")
	p.AllowAttrs("span").Matching(spanPattern).OnElements("col", "colgroup")
	p.AllowAttrs("color").Matching(colorPattern).OnElements("font")
	p.AllowAttrs("size").Matching(fontSizePattern).OnElements("font")
	p.AllowAttrs("face").Matching(fontFacePattern).OnElements("font")
	p.AllowAttrs("dir").Matching(directionPattern).Globally()
	p.AllowAttrs("lang").Matching(languagePattern).Globally()

	p.AllowAttrs("style").Globally()
	p.AllowStyles(
		"background", "background-color", "border", "border-bottom", "border-bottom-color", "border-bottom-style",
		"border-bottom-width", "border-collapse", "border-color", "border-left", "border-left-color",
		"border-left-style", "border-left-width", "border-radius", "border-right", "border-right-color",
		"border-right-style", "border-right-width", "border-spacing", "border-style", "border-top",
		"border-top-color", "border-top-style", "border-top-width", "border-width", "color", "direction",
		"font", "font-family", "font-size", "font-style", "font-variant", "font-weight", "height", "letter-spacing",
		"line-height", "list-style-type", "margin", "margin-bottom", "margin-left", "margin-right", "margin-top",
		"max-height", "max-width", "min-height", "min-width", "padding", "padding-bottom", "padding-left",
		"padding-right", "padding-top", "text-align", "text-decoration", "text-indent", "text-transform",
		"vertical-align", "white-space", "width", "word-break", "word-spacing", "word-wrap",
	).MatchingHandler(safeStyleValue).Globally()
	p.AllowStyles("display").MatchingHandler(displayPattern.MatchString).Globally()

	return p
}
