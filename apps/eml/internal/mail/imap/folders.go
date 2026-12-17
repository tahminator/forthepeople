package imap

import (
	"fmt"
	"slices"
	"strings"

	imapv2 "github.com/emersion/go-imap/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/internal/errs"
)

type listedFolder struct {
	name    string
	role    domain.FolderRole
	all     bool
	virtual bool
}

var specialUseRoles = map[imapv2.MailboxAttr]domain.FolderRole{
	imapv2.MailboxAttrSent:    domain.FolderRoleSent,
	imapv2.MailboxAttrDrafts:  domain.FolderRoleDrafts,
	imapv2.MailboxAttrTrash:   domain.FolderRoleTrash,
	imapv2.MailboxAttrJunk:    domain.FolderRoleSpam,
	imapv2.MailboxAttrArchive: domain.FolderRoleArchive,
}

var nameRoles = map[string]domain.FolderRole{
	"sent":             domain.FolderRoleSent,
	"sent items":       domain.FolderRoleSent,
	"sent mail":        domain.FolderRoleSent,
	"sent messages":    domain.FolderRoleSent,
	"drafts":           domain.FolderRoleDrafts,
	"draft":            domain.FolderRoleDrafts,
	"trash":            domain.FolderRoleTrash,
	"deleted items":    domain.FolderRoleTrash,
	"deleted messages": domain.FolderRoleTrash,
	"bin":              domain.FolderRoleTrash,
	"junk":             domain.FolderRoleSpam,
	"junk e-mail":      domain.FolderRoleSpam,
	"junk email":       domain.FolderRoleSpam,
	"spam":             domain.FolderRoleSpam,
	"bulk mail":        domain.FolderRoleSpam,
	"archive":          domain.FolderRoleArchive,
	"archives":         domain.FolderRoleArchive,
}

var virtualNames = map[string]bool{
	"all mail": true,
	"starred":  true,
	"flagged":  true,
}

func (s *session) folders() ([]listedFolder, error) {
	if s.listed != nil {
		return s.listed, nil
	}

	data, err := s.client.List("", "*", nil).Collect()
	if err != nil {
		return nil, s.fail("list", err)
	}

	s.listed = mapFolders(data)

	return s.listed, nil
}

func mapFolders(data []*imapv2.ListData) []listedFolder {
	folders := make([]listedFolder, 0, len(data))
	taken := map[domain.FolderRole]bool{}
	hasAll := false

	for _, item := range data {
		if slices.Contains(item.Attrs, imapv2.MailboxAttrNoSelect) || slices.Contains(item.Attrs, imapv2.MailboxAttrNonExistent) {
			continue
		}

		folder := listedFolder{name: item.Mailbox, role: domain.FolderRoleOther}

		switch {
		case strings.EqualFold(item.Mailbox, "INBOX"):
			folder.role = domain.FolderRoleInbox
		case slices.Contains(item.Attrs, imapv2.MailboxAttrAll):
			folder.all = true
			folder.virtual = true
			hasAll = true
		case slices.Contains(item.Attrs, imapv2.MailboxAttrFlagged):
			folder.virtual = true
		default:
			for _, attr := range item.Attrs {
				if role, ok := specialUseRoles[attr]; ok {
					folder.role = role

					break
				}
			}
		}

		taken[folder.role] = true
		folders = append(folders, folder)
	}

	for i := range folders {
		folder := &folders[i]

		if folder.role != domain.FolderRoleOther || folder.virtual {
			continue
		}

		key := strings.ToLower(lastSegment(folder.name, data[0].Delim))

		if virtualNames[key] {
			folder.virtual = true
			folder.all = key == "all mail" && !hasAll

			continue
		}

		if role, ok := nameRoles[key]; ok && !taken[role] {
			folder.role = role
			taken[role] = true
		}
	}

	return folders
}

func lastSegment(name string, delim rune) string {
	if delim == 0 {
		return name
	}

	if i := strings.LastIndex(name, string(delim)); i >= 0 {
		return name[i+len(string(delim)):]
	}

	return name
}

func remoteFolders(listed []listedFolder) []mail.RemoteFolder {
	folders := make([]mail.RemoteFolder, 0, len(listed))

	for _, folder := range listed {
		if folder.virtual {
			continue
		}

		folders = append(folders, mail.RemoteFolder{ExternalID: folder.name, Name: folder.name, Role: folder.role})
	}

	return folders
}

func (s *session) folderFor(role domain.FolderRole, known []mail.RemoteFolder) (string, error) {
	for _, folder := range known {
		if folder.Role == role {
			return folder.ExternalID, nil
		}
	}

	listed, err := s.folders()
	if err != nil {
		return "", err
	}

	for _, folder := range listed {
		if !folder.virtual && folder.role == role {
			return folder.name, nil
		}
	}

	if role == domain.FolderRoleArchive {
		for _, folder := range listed {
			if folder.all {
				return folder.name, nil
			}
		}
	}

	return "", fmt.Errorf("%w: the mailbox has no %s folder", errs.ErrUnsupported, role)
}
