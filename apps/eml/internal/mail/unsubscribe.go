package mail

import (
	netmail "net/mail"
	"net/url"
	"strings"
	"unicode"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

const (
	maxUnsubscribeURIs    = 8
	maxUnsubscribeURI     = 2048
	maxUnsubscribeSubject = 200
	maxUnsubscribeBody    = 500
	oneClickPost          = "List-Unsubscribe=One-Click"
	defaultUnsubscribe    = "Unsubscribe"
)

func ParseListUnsubscribe(value, post string) *domain.ListUnsubscribe {
	oneClick := strings.EqualFold(strings.TrimSpace(post), oneClickPost)

	var (
		list      domain.ListUnsubscribe
		secureURL *string
		plainURL  *string
	)

	for _, raw := range listURIs(value) {
		target, err := url.Parse(raw)
		if err != nil {
			continue
		}

		switch strings.ToLower(target.Scheme) {
		case "https":
			if secureURL == nil && webURL(target) {
				link := target.String()
				secureURL = &link
			}
		case "http":
			if plainURL == nil && webURL(target) {
				link := target.String()
				plainURL = &link
			}
		case "mailto":
			if list.Mail == nil {
				list.Mail = parseMailto(target)
			}
		}
	}

	if oneClick && secureURL != nil {
		list.OneClickURL = secureURL
	}

	list.URL = secureURL

	if list.URL == nil {
		list.URL = plainURL
	}

	if list.OneClickURL == nil && list.Mail == nil && list.URL == nil {
		return nil
	}

	return &list
}

func listURIs(value string) []string {
	var uris []string

	for len(uris) < maxUnsubscribeURIs {
		start := strings.IndexByte(value, '<')
		if start < 0 {
			break
		}

		end := strings.IndexByte(value[start:], '>')
		if end < 0 {
			break
		}

		uri := strings.Map(dropSpace, value[start+1:start+end])
		value = value[start+end+1:]

		if uri != "" && len(uri) <= maxUnsubscribeURI {
			uris = append(uris, uri)
		}
	}

	return uris
}

func dropSpace(r rune) rune {
	if unicode.IsSpace(r) {
		return -1
	}

	return r
}

func webURL(target *url.URL) bool {
	return target.Hostname() != "" && target.User == nil
}

func parseMailto(target *url.URL) *domain.UnsubscribeMail {
	raw, err := url.PathUnescape(target.Opaque)
	if err != nil || raw == "" || strings.ContainsAny(raw, ",;") {
		return nil
	}

	address, err := netmail.ParseAddress(raw)
	if err != nil || address.Name != "" || !strings.Contains(address.Address, "@") {
		return nil
	}

	message := domain.UnsubscribeMail{Address: address.Address, Subject: defaultUnsubscribe, Body: defaultUnsubscribe}

	for pair := range strings.SplitSeq(target.RawQuery, "&") {
		key, rawValue, _ := strings.Cut(pair, "=")

		value, err := url.PathUnescape(rawValue)
		if err != nil {
			continue
		}

		switch strings.ToLower(key) {
		case "subject":
			if subject := limitRunes(strings.Map(dropControl, value), maxUnsubscribeSubject); strings.TrimSpace(subject) != "" {
				message.Subject = strings.TrimSpace(subject)
			}
		case "body":
			if body := limitRunes(strings.Map(keepLines, value), maxUnsubscribeBody); strings.TrimSpace(body) != "" {
				message.Body = strings.TrimSpace(body)
			}
		}
	}

	return &message
}

func dropControl(r rune) rune {
	if unicode.IsControl(r) {
		return -1
	}

	return r
}

func keepLines(r rune) rune {
	if r == '\n' {
		return r
	}

	return dropControl(r)
}

func limitRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}

	return string(runes[:limit])
}
