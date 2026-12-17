package service

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/users"
)

var ErrDeleteScope = fmt.Errorf("%w: reconnect this mailbox to allow Delete forever", errs.ErrNotAllowed)

func inBin(messages []domain.MessageWithLocations, folders []domain.Folder) bool {
	bins := map[string]struct{}{}

	for _, folder := range folders {
		if folder.Role == domain.FolderRoleTrash || folder.Role == domain.FolderRoleSpam {
			bins[folder.ExternalID] = struct{}{}
		}
	}

	for _, message := range messages {
		for _, location := range message.Locations {
			if _, ok := bins[location.FolderExternalID]; ok {
				return true
			}
		}
	}

	return false
}

func (s *MessageService) DeleteThread(ctx context.Context, user users.User, threadID uuid.UUID) error {
	messages, err := s.threads.Messages(ctx, user.ID, threadID)
	if err != nil {
		return err
	}

	if len(messages) == 0 {
		return errs.ErrNotFound
	}

	mailboxID := messages[0].MailboxID

	folders, err := s.folders.List(ctx, user.ID, mailboxID)
	if err != nil {
		return err
	}

	if !inBin(messages, folders) {
		return fmt.Errorf("%w: only conversations in Trash or Spam can be deleted forever", errs.ErrInvalid)
	}

	open, err := s.access.Open(ctx, user, mailboxID)
	if err != nil {
		return err
	}

	refs := make([]mail.MessageRef, 0, len(messages))
	externalIDs := make([]string, 0, len(messages))

	for _, message := range messages {
		refs = append(refs, MessageRef(message))
		externalIDs = append(externalIDs, message.ExternalID)
	}

	err = open.Provider.Delete(ctx, open.Account, refs)

	recordProviderCall(s.recorder, open, metrics.ProviderOperationDelete, err)

	if errors.Is(err, mail.ErrScopeMissing) {
		return ErrDeleteScope
	}

	if err != nil {
		return providerFailure(ctx, s.mailboxes, open, err)
	}

	return s.messages.DeleteByExternalIDs(ctx, user.ID, mailboxID, externalIDs)
}
