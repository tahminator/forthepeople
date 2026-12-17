package service

import (
	"fmt"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/internal/errs"
)

type threadMove struct {
	from []uuid.UUID
	to   uuid.UUID
}

func movable(role domain.FolderRole) bool {
	switch role {
	case domain.FolderRoleInbox, domain.FolderRoleArchive, domain.FolderRoleTrash, domain.FolderRoleSpam:
		return true
	case domain.FolderRoleSent, domain.FolderRoleDrafts, domain.FolderRoleStarred, domain.FolderRoleOther:
		return false
	}

	return false
}

func planMove(target *domain.FolderRole, messages []domain.MessageWithLocations, folders []domain.Folder) (threadMove, error) {
	if target == nil {
		return threadMove{}, nil
	}

	var destination *domain.Folder

	byExternalID := make(map[string]domain.Folder, len(folders))

	for i, folder := range folders {
		byExternalID[folder.ExternalID] = folder

		if folder.Role == *target && destination == nil {
			destination = &folders[i]
		}
	}

	if destination == nil {
		return threadMove{}, fmt.Errorf("%w: this mailbox has no %s folder", errs.ErrUnsupported, *target)
	}

	seen := map[uuid.UUID]struct{}{}
	move := threadMove{to: destination.ID}

	for _, message := range messages {
		for _, location := range message.Locations {
			folder, ok := byExternalID[location.FolderExternalID]
			if !ok || folder.ID == destination.ID || !leavesOnMove(folder.Role) {
				continue
			}

			if _, dup := seen[folder.ID]; dup {
				continue
			}

			seen[folder.ID] = struct{}{}
			move.from = append(move.from, folder.ID)
		}
	}

	return move, nil
}

func leavesOnMove(role domain.FolderRole) bool {
	switch role {
	case domain.FolderRoleSent, domain.FolderRoleDrafts:
		return false
	case domain.FolderRoleInbox, domain.FolderRoleArchive, domain.FolderRoleTrash, domain.FolderRoleSpam,
		domain.FolderRoleStarred, domain.FolderRoleOther:
		return true
	}

	return true
}

func modifyRequest(messages []domain.MessageWithLocations, folders []domain.Folder, change domain.ThreadChange) mail.ModifyRequest {
	refs := make([]mail.MessageRef, 0, len(messages))

	for _, message := range messages {
		refs = append(refs, MessageRef(message))
	}

	return mail.ModifyRequest{
		Messages: refs,
		Folders:  RemoteFolders(folders),
		Read:     change.Read,
		Starred:  change.Starred,
		MoveTo:   change.MoveTo,
	}
}
