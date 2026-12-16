package service

import (
	"strings"
	"time"
	"unicode"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

const searchDateLayout = "2006-01-02"

func ParseEventSearch(query string) domain.EventSearch {
	return ParseEventSearchAt(query, time.UTC)
}

func ParseEventSearchAt(query string, loc *time.Location) domain.EventSearch {
	if loc == nil {
		loc = time.UTC
	}

	var search domain.EventSearch

	for _, token := range tokenizeSearch(query) {
		if token.phrase {
			appendSearchSlice(&search.Text, &search.ExcludeText, token.value, token.negated)

			continue
		}

		if strings.HasPrefix(token.value, "-") && token.value != "-" && !strings.HasPrefix(token.value, "--") {
			rest := token.value[1:]

			if strings.Contains(rest, ":") {
				if applyEventOperator(&search, rest, true, loc) {
					continue
				}

				search.Text = append(search.Text, token.value)

				continue
			}

			search.ExcludeText = append(search.ExcludeText, rest)

			continue
		}

		if !applyEventOperator(&search, token.value, false, loc) {
			search.Text = append(search.Text, token.value)
		}
	}

	return search
}

type searchToken struct {
	value   string
	phrase  bool
	negated bool
}

func tokenizeSearch(query string) []searchToken {
	var (
		tokens  []searchToken
		current strings.Builder
		inQuote bool
		started bool
		phrase  bool
		negated bool
	)

	flush := func() {
		if value := strings.TrimSpace(current.String()); started && value != "" {
			tokens = append(tokens, searchToken{value: value, phrase: phrase, negated: negated})
		}

		current.Reset()

		inQuote, started, phrase, negated = false, false, false, false
	}

	for _, r := range query {
		switch {
		case r == '"':
			if !started {
				phrase = true
				started = true
			} else if !inQuote && current.String() == "-" {
				phrase = true
				negated = true
				current.Reset()
			}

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

func applyEventOperator(search *domain.EventSearch, token string, negated bool, loc *time.Location) bool {
	name, value, found := strings.Cut(token, ":")
	if !found || name == "" || strings.TrimSpace(value) == "" {
		return false
	}

	value = strings.TrimSpace(value)

	switch strings.ToLower(name) {
	case "with":
		appendSearchSlice(&search.With, &search.ExcludeWith, value, negated)
	case "title":
		appendSearchSlice(&search.Title, &search.ExcludeTitle, value, negated)
	case "where", "location":
		appendSearchSlice(&search.Where, &search.ExcludeWhere, value, negated)
	case "calendar", "in":
		appendSearchSlice(&search.Calendar, &search.ExcludeCalendar, value, negated)
	case "is":
		return applyEventIs(search, strings.ToLower(value), negated)
	case "has":
		return applyEventHas(search, strings.ToLower(value), negated)
	case "before":
		if negated {
			return false
		}

		return applySearchDate(&search.Before, value, loc, false)
	case "after":
		if negated {
			return false
		}

		return applySearchDate(&search.After, value, loc, true)
	default:
		return false
	}

	return true
}

func appendSearchSlice[T any](include, exclude *[]T, value T, negated bool) {
	if negated {
		*exclude = append(*exclude, value)

		return
	}

	*include = append(*include, value)
}

func applyEventIs(search *domain.EventSearch, value string, negated bool) bool {
	flag := !negated

	switch value {
	case "invite":
		appendSearchSlice(&search.Status, &search.ExcludeStatus, domain.AttendeeStatusNeedsAction, negated)
	case "going":
		appendSearchSlice(&search.Status, &search.ExcludeStatus, domain.AttendeeStatusAccepted, negated)
	case "maybe":
		appendSearchSlice(&search.Status, &search.ExcludeStatus, domain.AttendeeStatusTentative, negated)
	case "declined":
		appendSearchSlice(&search.Status, &search.ExcludeStatus, domain.AttendeeStatusDeclined, negated)
	case "recurring":
		search.Recurring = &flag
	case "allday":
		search.AllDay = &flag
	default:
		return false
	}

	return true
}

func applyEventHas(search *domain.EventSearch, value string, negated bool) bool {
	if value != "meet" && value != "video" {
		return false
	}

	flag := !negated
	search.HasConference = &flag

	return true
}

func applySearchDate(target **time.Time, value string, loc *time.Location, keepLater bool) bool {
	parsed, err := time.ParseInLocation(searchDateLayout, value, loc)
	if err != nil {
		return false
	}

	utc := parsed.UTC()

	if *target == nil {
		*target = &utc

		return true
	}

	if keepLater && utc.After(**target) {
		*target = &utc
	}

	if !keepLater && utc.Before(**target) {
		*target = &utc
	}

	return true
}
