package gmail

import (
	"context"
	"errors"
	"fmt"

	gmailapi "google.golang.org/api/gmail/v1"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

const modifyChunkSize = 1000

var errUnsupportedMove = errors.New("gmail cannot move messages to this folder")

type labelChange struct {
	add    []string
	remove []string
}

func labelChanges(request mail.ModifyRequest) (labelChange, error) {
	var change labelChange

	if request.Read != nil {
		if *request.Read {
			change.remove = append(change.remove, labelUnread)
		} else {
			change.add = append(change.add, labelUnread)
		}
	}

	if request.Starred != nil {
		if *request.Starred {
			change.add = append(change.add, labelStarred)
		} else {
			change.remove = append(change.remove, labelStarred)
		}
	}

	if request.MoveTo == nil {
		return change, nil
	}

	switch *request.MoveTo {
	case domain.FolderRoleInbox:
		change.add = append(change.add, labelInbox)
		change.remove = append(change.remove, labelTrash, labelSpam)
	case domain.FolderRoleArchive:
		change.remove = append(change.remove, labelInbox, labelTrash, labelSpam)
	case domain.FolderRoleTrash:
		change.add = append(change.add, labelTrash)
		change.remove = append(change.remove, labelInbox, labelSpam)
	case domain.FolderRoleSpam:
		change.add = append(change.add, labelSpam)
		change.remove = append(change.remove, labelInbox, labelTrash)
	case domain.FolderRoleSent, domain.FolderRoleDrafts, domain.FolderRoleStarred, domain.FolderRoleOther:
		return labelChange{}, fmt.Errorf("%w: %s", errUnsupportedMove, *request.MoveTo)
	}

	return change, nil
}

func (p *Provider) Modify(ctx context.Context, account mail.Account, request mail.ModifyRequest) error {
	change, err := labelChanges(request)
	if err != nil {
		return err
	}

	if len(request.Messages) == 0 || (len(change.add) == 0 && len(change.remove) == 0) {
		return nil
	}

	service, err := p.service(ctx, account)
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(request.Messages))

	for _, message := range request.Messages {
		ids = append(ids, message.ExternalID)
	}

	for start := 0; start < len(ids); start += modifyChunkSize {
		err := service.Users.Messages.BatchModify("me", &gmailapi.BatchModifyMessagesRequest{
			Ids:            ids[start:min(start+modifyChunkSize, len(ids))],
			AddLabelIds:    change.add,
			RemoveLabelIds: change.remove,
		}).Context(ctx).Do()
		if err != nil {
			return classify(err)
		}
	}

	return nil
}
