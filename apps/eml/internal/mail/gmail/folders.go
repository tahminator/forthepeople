package gmail

import (
	"context"
	"slices"
	"strings"

	gmailapi "google.golang.org/api/gmail/v1"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

const (
	archiveFolderID = "eml:archive"
	labelInbox      = "INBOX"
	labelSent       = "SENT"
	labelDraft      = "DRAFT"
	labelTrash      = "TRASH"
	labelSpam       = "SPAM"
	labelStarred    = "STARRED"
	labelUnread     = "UNREAD"
)

var systemRoles = map[string]domain.FolderRole{
	labelInbox:   domain.FolderRoleInbox,
	labelSent:    domain.FolderRoleSent,
	labelDraft:   domain.FolderRoleDrafts,
	labelTrash:   domain.FolderRoleTrash,
	labelSpam:    domain.FolderRoleSpam,
	labelStarred: domain.FolderRoleStarred,
}

var systemNames = map[string]string{
	labelInbox:   "Inbox",
	labelSent:    "Sent",
	labelDraft:   "Drafts",
	labelTrash:   "Trash",
	labelSpam:    "Spam",
	labelStarred: "Starred",
}

type folderSet map[string]struct{}

func remoteFolders(labels []*gmailapi.Label) []mail.RemoteFolder {
	folders := []mail.RemoteFolder{{ExternalID: archiveFolderID, Name: "Archive", Role: domain.FolderRoleArchive}}

	for _, label := range labels {
		if role, ok := systemRoles[label.Id]; ok {
			folders = append(folders, mail.RemoteFolder{ExternalID: label.Id, Name: systemNames[label.Id], Role: role})

			continue
		}

		if label.Type == "user" {
			folders = append(folders, mail.RemoteFolder{ExternalID: label.Id, Name: label.Name, Role: domain.FolderRoleOther})
		}
	}

	slices.SortFunc(folders, func(a, b mail.RemoteFolder) int {
		return strings.Compare(a.ExternalID, b.ExternalID)
	})

	return folders
}

func newFolderSet(folders []mail.RemoteFolder) folderSet {
	set := folderSet{}

	for _, folder := range folders {
		set[folder.ExternalID] = struct{}{}
	}

	return set
}

func (s folderSet) memberships(labelIDs []string) []mail.FolderMembership {
	removed := slices.Contains(labelIDs, labelTrash) || slices.Contains(labelIDs, labelSpam)

	var memberships []mail.FolderMembership

	for _, id := range labelIDs {
		if _, ok := s[id]; !ok || id == archiveFolderID || (removed && id == labelInbox) {
			continue
		}

		memberships = append(memberships, mail.FolderMembership{FolderExternalID: id})
	}

	if !removed && !slices.Contains(labelIDs, labelInbox) && !slices.Contains(labelIDs, labelDraft) {
		memberships = append(memberships, mail.FolderMembership{FolderExternalID: archiveFolderID})
	}

	return memberships
}

func (p *Provider) syncFolders(ctx context.Context, service *gmailapi.Service, sink mail.SyncSink) (folderSet, error) {
	response, err := service.Users.Labels.List("me").Context(ctx).Do()
	if err != nil {
		return nil, classify(err)
	}

	folders := remoteFolders(response.Labels)

	if err := sink.Folders(ctx, folders); err != nil {
		return nil, err
	}

	return newFolderSet(folders), nil
}
