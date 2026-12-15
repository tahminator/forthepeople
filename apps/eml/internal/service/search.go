package service

import (
	"strings"
	"time"
	"unicode"

	"github.com/tahminator/eml/internal/domain"
)

const searchDateLayout = "2006-01-02"

func ParseSearch(query string) domain.Search {
	var search domain.Search

	for _, token := range tokenizeSearch(query) {
		if token.phrase {
			search.Text = append(search.Text, token.value)

			continue
		}

		if !applyOperator(&search, token.value) {
			search.Text = append(search.Text, token.value)
		}
	}

	return search
}

type searchToken struct {
	value  string
	phrase bool
}

func tokenizeSearch(query string) []searchToken {
	var (
		tokens  []searchToken
		current strings.Builder
		inQuote bool
		started bool
		phrase  bool
	)

	flush := func() {
		if value := strings.TrimSpace(current.String()); started && value != "" {
			tokens = append(tokens, searchToken{value: value, phrase: phrase})
		}

		current.Reset()

		inQuote, started, phrase = false, false, false
	}

	for _, r := range query {
		switch {
		case r == '"':
			phrase = phrase || !started
			started = true
			inQuote = !inQuote
		case !inQuote && unicode.IsSpace(r):
			flush()
		default:
			started = true

			current.WriteRune(r)
		}
	}

	flush()

	return tokens
}

func applyOperator(search *domain.Search, token string) bool {
	name, value, found := strings.Cut(token, ":")
	if !found || name == "" || strings.TrimSpace(value) == "" {
		return false
	}

	value = strings.TrimSpace(value)

	switch strings.ToLower(name) {
	case "from":
		search.From = append(search.From, value)
	case "to":
		search.To = append(search.To, value)
	case "subject":
		search.Subject = append(search.Subject, value)
	case "is":
		return applyFlag(search, strings.ToLower(value))
	case "has":
		return applyHas(search, strings.ToLower(value))
	case "in":
		return applyFolder(search, strings.ToLower(value))
	case "before":
		return applyDate(&search.Before, value)
	case "after":
		return applyDate(&search.After, value)
	default:
		return false
	}

	return true
}

func applyFlag(search *domain.Search, value string) bool {
	yes, no := true, false

	switch value {
	case "unread":
		search.Unread = &yes
	case "read":
		search.Unread = &no
	case "starred":
		search.Starred = &yes
	default:
		return false
	}

	return true
}

func applyHas(search *domain.Search, value string) bool {
	if value != "attachment" && value != "attachments" {
		return false
	}

	yes := true
	search.HasAttachment = &yes

	return true
}

func applyFolder(search *domain.Search, value string) bool {
	role := domain.FolderRole(value)

	switch role {
	case domain.FolderRoleInbox, domain.FolderRoleSent, domain.FolderRoleDrafts, domain.FolderRoleArchive,
		domain.FolderRoleTrash, domain.FolderRoleSpam, domain.FolderRoleStarred:
		search.Role = &role

		return true
	case domain.FolderRoleOther:
		return false
	}

	return false
}

func applyDate(target **time.Time, value string) bool {
	parsed, err := time.Parse(searchDateLayout, value)
	if err != nil {
		return false
	}

	*target = &parsed

	return true
}
