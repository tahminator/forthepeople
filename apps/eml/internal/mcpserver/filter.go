package mcpserver

import (
	"fmt"
	"net/mail"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const (
	dateLayout    = "2006-01-02"
	maxFilterText = 200
)

var folderRoles = []domain.FolderRole{
	domain.FolderRoleInbox,
	domain.FolderRoleSent,
	domain.FolderRoleDrafts,
	domain.FolderRoleArchive,
	domain.FolderRoleTrash,
	domain.FolderRoleSpam,
	domain.FolderRoleStarred,
	domain.FolderRoleOther,
}

func folderRoleNames() []any {
	names := make([]any, len(folderRoles))

	for i, role := range folderRoles {
		names[i] = string(role)
	}

	return names
}

func parseID(field, raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.UUID{}, mcpkit.InvalidParams("%s must be an ID returned by eml", field)
	}

	return id, nil
}

func parseOptionalID(field, raw string) (*uuid.UUID, error) {
	if raw == "" {
		return nil, nil
	}

	id, err := parseID(field, raw)
	if err != nil {
		return nil, err
	}

	return &id, nil
}

func parseRole(raw string) (domain.FolderRole, error) {
	if raw == "" {
		return "", nil
	}

	role := domain.FolderRole(raw)

	if !slices.Contains(folderRoles, role) {
		return "", mcpkit.InvalidParams("role must be one of inbox, sent, drafts, archive, trash, spam, starred or other")
	}

	return role, nil
}

func parseDate(field, raw string) (string, error) {
	if raw == "" {
		return "", nil
	}

	parsed, err := time.Parse(dateLayout, raw)
	if err != nil {
		return "", mcpkit.InvalidParams("%s must be a date like 2026-01-31", field)
	}

	return parsed.Format(dateLayout), nil
}

func quoteTerm(raw string) (string, error) {
	cleaned := strings.Join(strings.Fields(strings.ReplaceAll(raw, `"`, " ")), " ")

	if utf8.RuneCountInString(cleaned) > maxFilterText {
		return "", mcpkit.InvalidParams("search text is too long")
	}

	if cleaned == "" {
		return "", nil
	}

	return `"` + cleaned + `"`, nil
}

func buildQuery(sender, subject, text, after, before string) (string, error) {
	var parts []string

	for _, term := range []struct{ prefix, value string }{{"from:", sender}, {"subject:", subject}, {"", text}} {
		quoted, err := quoteTerm(term.value)
		if err != nil {
			return "", err
		}

		if quoted != "" {
			parts = append(parts, term.prefix+quoted)
		}
	}

	after, err := parseDate("after", after)
	if err != nil {
		return "", err
	}

	before, err = parseDate("before", before)
	if err != nil {
		return "", err
	}

	if after != "" && before != "" && after > before {
		return "", mcpkit.InvalidParams("after must not be later than before")
	}

	if after != "" {
		parts = append(parts, "after:"+after)
	}

	if before != "" {
		parts = append(parts, "before:"+before)
	}

	return strings.Join(parts, " "), nil
}

func parseAddresses(field string, raw []string) ([]domain.Address, error) {
	if len(raw) > domain.MaxRecipients {
		return nil, mcpkit.InvalidParams("%s may hold at most %d addresses", field, domain.MaxRecipients)
	}

	addresses := make([]domain.Address, 0, len(raw))

	for _, value := range raw {
		parsed, err := mail.ParseAddress(value)
		if err != nil {
			return nil, mcpkit.InvalidParams("%s contains an invalid address %q; use name@example.com or Name <name@example.com>", field, value)
		}

		addresses = append(addresses, domain.Address{Name: parsed.Name, Email: parsed.Address})
	}

	return addresses, nil
}

func formatAddress(address domain.Address) string {
	if address.Name == "" {
		return address.Email
	}

	return (&mail.Address{Name: address.Name, Address: address.Email}).String()
}

func formatAddresses(addresses []domain.Address) []string {
	formatted := make([]string, 0, len(addresses))

	for _, address := range addresses {
		formatted = append(formatted, formatAddress(address))
	}

	return formatted
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func formatOptionalTime(t *time.Time) *string {
	if t == nil {
		return nil
	}

	formatted := formatTime(*t)

	return &formatted
}

func truncate(text string, limit int) (string, bool) {
	if utf8.RuneCountInString(text) <= limit {
		return text, false
	}

	return string([]rune(text)[:limit]), true
}

func (t *toolset) draftLink(id uuid.UUID) string {
	return fmt.Sprintf("%s/compose/%s", strings.TrimRight(t.deps.Config.PublicURL, "/"), id)
}
