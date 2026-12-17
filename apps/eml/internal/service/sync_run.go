package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

type syncRun struct {
	service   *SyncService
	userID    uuid.UUID
	mailboxID uuid.UUID
	folders   map[string]domain.Folder
	seen      map[string]struct{}
	keys      threadKeys
}

func newSyncRun(service *SyncService, userID, mailboxID uuid.UUID, folders []domain.Folder) *syncRun {
	byExternalID := make(map[string]domain.Folder, len(folders))

	for _, folder := range folders {
		byExternalID[folder.ExternalID] = folder
	}

	return &syncRun{
		service:   service,
		userID:    userID,
		mailboxID: mailboxID,
		folders:   byExternalID,
		seen:      map[string]struct{}{},
		keys:      newThreadKeys(),
	}
}

func (r *syncRun) folder(externalID string) (domain.Folder, bool) {
	folder, ok := r.folders[externalID]

	return folder, ok
}

func (r *syncRun) seenIDs() []string {
	ids := make([]string, 0, len(r.seen))

	for id := range r.seen {
		ids = append(ids, id)
	}

	sort.Strings(ids)

	return ids
}

func (r *syncRun) Folders(ctx context.Context, remote []mail.RemoteFolder) error {
	folders := make([]domain.Folder, 0, len(remote))

	for _, folder := range remote {
		folders = append(folders, domain.Folder{ExternalID: folder.ExternalID, Name: folder.Name, Role: folder.Role})
	}

	saved, err := r.service.folders.Upsert(ctx, r.userID, r.mailboxID, folders)
	if err != nil {
		return fmt.Errorf("upsert folders: %w", err)
	}

	for _, folder := range saved {
		r.folders[folder.ExternalID] = folder
	}

	return nil
}

func (r *syncRun) Messages(ctx context.Context, remote []mail.RemoteMessage) error {
	synced := make([]domain.SyncedMessage, 0, len(remote))

	for _, message := range remote {
		threadID, err := r.threadFor(ctx, message)
		if err != nil {
			return err
		}

		r.seen[message.ExternalID] = struct{}{}
		synced = append(synced, r.synced(message, threadID))
	}

	if err := r.service.messages.Upsert(ctx, r.userID, r.mailboxID, synced); err != nil {
		return fmt.Errorf("upsert messages: %w", err)
	}

	return nil
}

func (r *syncRun) Flags(ctx context.Context, changes []mail.FlagChange) error {
	updates := make([]domain.FlagUpdate, 0, len(changes))

	for _, change := range changes {
		update := domain.FlagUpdate{ExternalID: change.ExternalID, IsRead: change.IsRead, IsStarred: change.IsStarred}

		if change.Folders != nil {
			update.Folders = r.links(change.Folders)
		}

		updates = append(updates, update)
	}

	if err := r.service.messages.ApplyFlags(ctx, r.userID, r.mailboxID, updates); err != nil {
		return fmt.Errorf("apply flags: %w", err)
	}

	return nil
}

func (r *syncRun) Deleted(ctx context.Context, externalIDs []string) error {
	if err := r.service.messages.DeleteByExternalIDs(ctx, r.userID, r.mailboxID, externalIDs); err != nil {
		return fmt.Errorf("delete messages: %w", err)
	}

	return nil
}

func (r *syncRun) links(memberships []mail.FolderMembership) []domain.MessageFolderLink {
	links := make([]domain.MessageFolderLink, 0, len(memberships))

	for _, membership := range memberships {
		folder, ok := r.folders[membership.FolderExternalID]
		if !ok {
			continue
		}

		links = append(links, domain.MessageFolderLink{FolderID: folder.ID, UID: membership.UID})
	}

	return links
}

func (r *syncRun) synced(remote mail.RemoteMessage, threadID uuid.UUID) domain.SyncedMessage {
	attachments := make([]domain.Attachment, 0, len(remote.Attachments))
	hasAttachments := false

	for _, attachment := range remote.Attachments {
		hasAttachments = hasAttachments || !attachment.IsInline

		attachments = append(attachments, domain.Attachment{
			ExternalID: attachment.ExternalID,
			Filename:   attachment.Filename,
			MIMEType:   attachment.MIMEType,
			SizeBytes:  attachment.SizeBytes,
			ContentID:  attachment.ContentID,
			IsInline:   attachment.IsInline,
		})
	}

	var fromName *string

	if remote.From.Name != "" {
		name := remote.From.Name
		fromName = &name
	}

	return domain.SyncedMessage{
		Message: domain.Message{
			UserID:          r.userID,
			MailboxID:       r.mailboxID,
			ThreadID:        threadID,
			ExternalID:      remote.ExternalID,
			MessageIDHeader: remote.MessageIDHeader,
			InReplyTo:       remote.InReplyTo,
			References:      remote.References,
			FromName:        fromName,
			FromEmail:       remote.From.Email,
			To:              remote.To,
			Cc:              remote.Cc,
			ReplyTo:         remote.ReplyTo,
			Subject:         remote.Subject,
			Snippet:         remote.Snippet,
			SentAt:          remote.SentAt,
			ReceivedAt:      remote.ReceivedAt.UTC(),
			IsRead:          remote.IsRead,
			IsStarred:       remote.IsStarred,
			HasAttachments:  hasAttachments,
			SizeBytes:       remote.SizeBytes,
		},
		Folders:     r.links(remote.Folders),
		Attachments: attachments,
	}
}

func (r *syncRun) threadFor(ctx context.Context, remote mail.RemoteMessage) (uuid.UUID, error) {
	key, err := r.threadKey(ctx, remote)
	if err != nil {
		return uuid.UUID{}, err
	}

	id, err := r.service.threads.Ensure(ctx, r.userID, r.mailboxID, key)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("ensure thread: %w", err)
	}

	return id, nil
}

func (r *syncRun) threadKey(ctx context.Context, remote mail.RemoteMessage) (string, error) {
	if remote.ThreadKey != nil && *remote.ThreadKey != "" {
		return *remote.ThreadKey, nil
	}

	related := relatedMessageIDs(remote)

	if key, ok := r.keys.byMessageIDs(related); ok {
		r.keys.remember(remote, key)

		return key, nil
	}

	if len(related) > 0 {
		key, err := r.service.threads.KeyForMessageIDs(ctx, r.userID, r.mailboxID, related)
		if err != nil {
			return "", fmt.Errorf("find thread by message ids: %w", err)
		}

		if key != "" {
			r.keys.remember(remote, key)

			return key, nil
		}
	}

	subject := NormalizeSubject(remote.Subject)

	if key, ok := r.keys.bySubject(subject, remote.ReceivedAt); ok {
		r.keys.remember(remote, key)

		return key, nil
	}

	if subject != "" {
		key, err := r.service.threads.KeyForSubject(ctx, r.userID, r.mailboxID, subject, remote.ReceivedAt.Add(-subjectThreadWindow))
		if err != nil {
			return "", fmt.Errorf("find thread by subject: %w", err)
		}

		if key != "" {
			r.keys.remember(remote, key)

			return key, nil
		}
	}

	key := newThreadKey(remote)
	r.keys.remember(remote, key)

	return key, nil
}

func relatedMessageIDs(remote mail.RemoteMessage) []string {
	var ids []string

	if remote.InReplyTo != nil && strings.TrimSpace(*remote.InReplyTo) != "" {
		ids = append(ids, *remote.InReplyTo)
	}

	for _, reference := range remote.References {
		if strings.TrimSpace(reference) != "" {
			ids = append(ids, reference)
		}
	}

	return ids
}

func newThreadKey(remote mail.RemoteMessage) string {
	if remote.MessageIDHeader != nil && strings.TrimSpace(*remote.MessageIDHeader) != "" {
		return *remote.MessageIDHeader
	}

	return "ext:" + remote.ExternalID
}
