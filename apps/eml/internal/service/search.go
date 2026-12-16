package service

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

const searchDateLayout = "2006-01-02"

func ParseSearch(query string) domain.Search {
	return ParseSearchAt(query, time.Now().UTC())
}

func ParseSearchAt(query string, now time.Time) domain.Search {
	var search domain.Search

	now = now.UTC()

	for _, token := range tokenizeSearch(query) {
		if token.phrase {
			appendSlice(&search.Text, &search.ExcludeText, token.value, token.negated)

			continue
		}

		if strings.HasPrefix(token.value, "-") && token.value != "-" && !strings.HasPrefix(token.value, "--") {
			rest := token.value[1:]

			if strings.Contains(rest, ":") {
				if applyOperator(&search, rest, true, now) {
					continue
				}

				search.Text = append(search.Text, token.value)

				continue
			}

			search.ExcludeText = append(search.ExcludeText, rest)

			continue
		}

		if !applyOperator(&search, token.value, false, now) {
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

func applyOperator(search *domain.Search, token string, negated bool, now time.Time) bool {
	name, value, found := strings.Cut(token, ":")
	if !found || name == "" || strings.TrimSpace(value) == "" {
		return false
	}

	value = strings.TrimSpace(value)

	switch strings.ToLower(name) {
	case "from":
		appendSlice(&search.From, &search.ExcludeFrom, value, negated)
	case "to":
		appendSlice(&search.To, &search.ExcludeTo, value, negated)
	case "cc":
		appendSlice(&search.Cc, &search.ExcludeCc, value, negated)
	case "subject":
		appendSlice(&search.Subject, &search.ExcludeSubject, value, negated)
	case "filename", "file", "attachment":
		appendSlice(&search.Filename, &search.ExcludeFilename, value, negated)
	case "contains":
		return applyContains(search, value, negated)
	case "is":
		return applyFlag(search, strings.ToLower(value), negated)
	case "has":
		return applyHas(search, strings.ToLower(value), negated)
	case "in":
		if negated {
			return false
		}

		return applyFolder(search, strings.ToLower(value))
	case "before":
		if negated {
			return false
		}

		return applyDate(&search.Before, value, false)
	case "after":
		if negated {
			return false
		}

		return applyDate(&search.After, value, true)
	case "newer_than":
		if negated {
			return false
		}

		return applyRelativeDate(&search.After, value, now, true)
	case "older_than":
		if negated {
			return false
		}

		return applyRelativeDate(&search.Before, value, now, false)
	case "larger":
		if negated {
			return false
		}

		return applySize(&search.MinSizeBytes, value, true)
	case "smaller":
		if negated {
			return false
		}

		return applySize(&search.MaxSizeBytes, value, false)
	default:
		return false
	}

	return true
}

func appendSlice[T any](include, exclude *[]T, value T, negated bool) {
	if negated {
		*exclude = append(*exclude, value)

		return
	}

	*include = append(*include, value)
}

func applyContains(search *domain.Search, value string, negated bool) bool {
	lower := strings.ToLower(value)
	if lower == "attachment" || lower == "attachments" {
		flag := !negated
		search.HasAttachment = &flag

		return true
	}

	if kind, ok := attachmentKind(lower); ok {
		appendSlice(&search.AttachmentKinds, &search.ExcludeAttachmentKinds, kind, negated)

		return true
	}

	appendSlice(&search.ContainsText, &search.ExcludeContainsText, value, negated)

	return true
}

func applyFlag(search *domain.Search, value string, negated bool) bool {
	flag := !negated

	switch value {
	case "unread":
		search.Unread = &flag
	case "read":
		read := negated
		search.Unread = &read
	case "starred":
		search.Starred = &flag
	case "important":
		search.Important = &flag
	default:
		return false
	}

	return true
}

func applyHas(search *domain.Search, value string, negated bool) bool {
	if value == "attachment" || value == "attachments" {
		flag := !negated
		search.HasAttachment = &flag

		return true
	}

	if kind, ok := attachmentKind(value); ok {
		appendSlice(&search.AttachmentKinds, &search.ExcludeAttachmentKinds, kind, negated)

		return true
	}

	return false
}

func attachmentKind(value string) (domain.AttachmentKind, bool) {
	switch value {
	case "image", "images":
		return domain.AttachmentKindImage, true
	case "pdf":
		return domain.AttachmentKindPDF, true
	case "video":
		return domain.AttachmentKindVideo, true
	case "audio":
		return domain.AttachmentKindAudio, true
	case "document", "doc":
		return domain.AttachmentKindDocument, true
	default:
		return "", false
	}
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

func applyDate(target **time.Time, value string, keepLater bool) bool {
	parsed, err := time.Parse(searchDateLayout, value)
	if err != nil {
		return false
	}

	setBoundTime(target, parsed, keepLater)

	return true
}

func applyRelativeDate(target **time.Time, value string, now time.Time, keepLater bool) bool {
	parsed, ok := parseRelativeDuration(value, now)
	if !ok {
		return false
	}

	setBoundTime(target, parsed, keepLater)

	return true
}

func setBoundTime(target **time.Time, candidate time.Time, keepLater bool) {
	if *target == nil {
		*target = &candidate

		return
	}

	if keepLater && candidate.After(**target) {
		*target = &candidate
	}

	if !keepLater && candidate.Before(**target) {
		*target = &candidate
	}
}

func parseRelativeDuration(value string, now time.Time) (time.Time, bool) {
	if len(value) < 2 {
		return time.Time{}, false
	}

	lower := strings.ToLower(value)
	digits := lower[:len(lower)-1]

	for i := range len(digits) {
		if digits[i] < '0' || digits[i] > '9' {
			return time.Time{}, false
		}
	}

	count, err := strconv.Atoi(digits)
	if err != nil || count <= 0 || count > 10000 {
		return time.Time{}, false
	}

	switch lower[len(lower)-1] {
	case 'h':
		return now.Add(-time.Duration(count) * time.Hour), true
	case 'd':
		return now.AddDate(0, 0, -count), true
	case 'w':
		return now.AddDate(0, 0, -7*count), true
	case 'm':
		return now.AddDate(0, -count, 0), true
	case 'y':
		return now.AddDate(-count, 0, 0), true
	default:
		return time.Time{}, false
	}
}

func applySize(target **int64, value string, keepLarger bool) bool {
	size, ok := parseSizeBytes(value)
	if !ok {
		return false
	}

	if *target == nil {
		*target = &size

		return true
	}

	if keepLarger && size > **target {
		*target = &size
	}

	if !keepLarger && size < **target {
		*target = &size
	}

	return true
}

func parseSizeBytes(value string) (int64, bool) {
	lower := strings.ToLower(value)
	split := 0

	for split < len(lower) && lower[split] >= '0' && lower[split] <= '9' {
		split++
	}

	if split == 0 {
		return 0, false
	}

	amount, err := strconv.ParseInt(lower[:split], 10, 64)
	if err != nil {
		return 0, false
	}

	var unit int64

	switch lower[split:] {
	case "", "b":
		unit = 1
	case "k", "kb", "kib":
		unit = 1024
	case "m", "mb", "mib":
		unit = 1024 * 1024
	case "g", "gb", "gib":
		unit = 1024 * 1024 * 1024
	default:
		return 0, false
	}

	if amount > math.MaxInt64/unit {
		return 0, false
	}

	return amount * unit, true
}
