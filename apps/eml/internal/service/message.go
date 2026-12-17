package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"log/slog"
	netmail "net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/apps/eml/internal/sanitize"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/users"
)

const threadPageSize = 50

type ThreadListRequest struct {
	MailboxID   *uuid.UUID
	Role        domain.FolderRole
	Query       string
	Unread      bool
	Starred     bool
	Important   bool
	Attachments bool
	Cursor      string
}

type ThreadPage struct {
	Items      []domain.ThreadSummary
	NextCursor *string
}

type AttachmentContent struct {
	Attachment domain.Attachment
	Data       []byte
}

type MessageService struct {
	mailboxes repository.MailboxRepository
	folders   repository.FolderRepository
	threads   repository.ThreadRepository
	messages  repository.MessageRepository
	senders   repository.ImageSenderRepository
	access    MailOpener
	images    *ImageProxy
	recorder  metrics.Recorder
}

func NewMessageService(
	mailboxes repository.MailboxRepository,
	folders repository.FolderRepository,
	threads repository.ThreadRepository,
	messages repository.MessageRepository,
	senders repository.ImageSenderRepository,
	access MailOpener,
	images *ImageProxy,
	recorder metrics.Recorder,
) *MessageService {
	return &MessageService{
		mailboxes: mailboxes,
		folders:   folders,
		threads:   threads,
		messages:  messages,
		senders:   senders,
		access:    access,
		images:    images,
		recorder:  recorder,
	}
}

func (s *MessageService) ListThreads(ctx context.Context, user users.User, request ThreadListRequest) (ThreadPage, error) {
	role := request.Role
	if role == "" {
		role = domain.FolderRoleInbox
	}

	if !role.Valid() {
		return ThreadPage{}, fmt.Errorf("%w: unknown folder %q", errs.ErrInvalid, role)
	}

	cursor, err := decodeCursor(request.Cursor)
	if err != nil {
		return ThreadPage{}, err
	}

	if request.MailboxID != nil {
		if _, err := s.mailboxes.Find(ctx, user.ID, *request.MailboxID); err != nil {
			return ThreadPage{}, err
		}
	}

	search := ParseSearch(request.Query)
	yes := true

	if request.Unread {
		search.Unread = &yes
	}

	if request.Starred {
		search.Starred = &yes
	}

	if request.Important {
		search.Important = &yes
	}

	if request.Attachments {
		search.HasAttachment = &yes
	}

	if search.Role != nil {
		role = *search.Role
	}

	items, err := s.threads.List(ctx, domain.ThreadQuery{
		UserID:    user.ID,
		MailboxID: request.MailboxID,
		Role:      role,
		Search:    search,
		Cursor:    cursor,
		Limit:     threadPageSize,
	})
	if err != nil {
		return ThreadPage{}, err
	}

	page := ThreadPage{Items: items}

	if len(items) > threadPageSize {
		page.Items = items[:threadPageSize]
		last := page.Items[threadPageSize-1].Latest
		next := encodeCursor(domain.MessageCursor{ReceivedAt: last.ReceivedAt, ID: last.ID})
		page.NextCursor = &next
	}

	if page.Items == nil {
		page.Items = []domain.ThreadSummary{}
	}

	return page, nil
}

func encodeCursor(cursor domain.MessageCursor) string {
	raw := strconv.FormatInt(cursor.ReceivedAt.UnixMicro(), 10) + ":" + cursor.ID.String()

	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(encoded string) (*domain.MessageCursor, error) {
	if encoded == "" {
		return nil, nil
	}

	invalid := fmt.Errorf("%w: the cursor is not valid", errs.ErrInvalid)

	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, invalid
	}

	micros, id, found := strings.Cut(string(raw), ":")
	if !found {
		return nil, invalid
	}

	parsedMicros, err := strconv.ParseInt(micros, 10, 64)
	if err != nil {
		return nil, invalid
	}

	parsedID, err := uuid.Parse(id)
	if err != nil {
		return nil, invalid
	}

	return &domain.MessageCursor{ReceivedAt: time.UnixMicro(parsedMicros).UTC(), ID: parsedID}, nil
}

func (s *MessageService) Thread(ctx context.Context, user users.User, threadID uuid.UUID) (domain.ThreadDetail, error) {
	return s.threads.Find(ctx, user.ID, threadID)
}

func (s *MessageService) UnreadCounts(ctx context.Context, user users.User) ([]domain.UnreadCount, error) {
	return s.threads.UnreadCounts(ctx, user.ID)
}

func (s *MessageService) AllowImages(ctx context.Context, user users.User, email string) error {
	address, err := netmail.ParseAddress(strings.TrimSpace(email))
	if err != nil {
		return fmt.Errorf("%w: enter a valid email address", errs.ErrInvalid)
	}

	return s.senders.Allow(ctx, user.ID, strings.ToLower(address.Address))
}

func (s *MessageService) Body(ctx context.Context, user users.User, messageID uuid.UUID, loadImages bool) (domain.MessageBody, error) {
	message, err := s.messages.Find(ctx, user.ID, messageID)
	if err != nil {
		return domain.MessageBody{}, err
	}

	open, err := s.access.Open(ctx, user, message.MailboxID)
	if err != nil {
		return domain.MessageBody{}, err
	}

	remote, err := open.Provider.Body(ctx, open.Account, MessageRef(message))

	recordProviderCall(s.recorder, open, metrics.ProviderOperationBody, err)

	if err != nil {
		return domain.MessageBody{}, providerFailure(ctx, s.mailboxes, open, err)
	}

	attachments, err := s.knownAttachments(ctx, user.ID, message.ID, remote.Attachments)
	if err != nil {
		return domain.MessageBody{}, err
	}

	allowed := loadImages

	if !allowed {
		allowed, err = s.senders.Allowed(ctx, user.ID, message.FromEmail)
		if err != nil {
			return domain.MessageBody{}, err
		}
	}

	body := domain.MessageBody{Text: remote.Text, ImagesAllowed: allowed, Attachments: attachments, Unsubscribe: remote.Unsubscribe}

	if remote.HTML != nil {
		result := sanitize.Mail(*remote.HTML, mailOptions(message.ID, attachments, allowed))

		body.HTML = &result.HTML
		body.HasRemoteImages = result.HasRemoteImages()
	}

	if remote.CalendarICS != nil {
		body.CalendarEvent = ParseCalendarEvent(*remote.CalendarICS)
	}

	return body, nil
}

func (s *MessageService) knownAttachments(ctx context.Context, userID, messageID uuid.UUID, remote []mail.RemoteAttachment) ([]domain.Attachment, error) {
	stored, err := s.messages.Attachments(ctx, userID, messageID)
	if err != nil {
		return nil, err
	}

	known := make(map[string]struct{}, len(stored))

	for _, attachment := range stored {
		known[attachment.ExternalID] = struct{}{}
	}

	var added []domain.Attachment

	for _, attachment := range remote {
		if _, ok := known[attachment.ExternalID]; ok {
			continue
		}

		added = append(added, domain.Attachment{
			MessageID:  messageID,
			ExternalID: attachment.ExternalID,
			Filename:   attachment.Filename,
			MIMEType:   attachment.MIMEType,
			SizeBytes:  attachment.SizeBytes,
			ContentID:  attachment.ContentID,
			IsInline:   attachment.IsInline,
		})
	}

	if len(added) == 0 {
		return stored, nil
	}

	if err := s.messages.SaveAttachments(ctx, userID, messageID, added); err != nil {
		return nil, err
	}

	return s.messages.Attachments(ctx, userID, messageID)
}

func mailOptions(messageID uuid.UUID, attachments []domain.Attachment, imagesAllowed bool) sanitize.MailOptions {
	byContentID := make(map[string]uuid.UUID, len(attachments))

	for _, attachment := range attachments {
		if attachment.ContentID != nil {
			byContentID[normalizeContentID(*attachment.ContentID)] = attachment.ID
		}
	}

	options := sanitize.MailOptions{
		ResolveContentID: func(contentID string) (string, bool) {
			id, ok := byContentID[normalizeContentID(contentID)]
			if !ok {
				return "", false
			}

			return "/api/messages/" + messageID.String() + "/attachments/" + id.String(), true
		},
	}

	if imagesAllowed {
		options.ProxyImage = func(remote string) string {
			return "/api/image-proxy?url=" + url.QueryEscape(remote) + "&message=" + messageID.String()
		}
	}

	return options
}

func normalizeContentID(contentID string) string {
	return strings.ToLower(strings.Trim(strings.TrimSpace(contentID), "<>"))
}

func (s *MessageService) Attachment(ctx context.Context, user users.User, messageID, attachmentID uuid.UUID) (AttachmentContent, error) {
	message, err := s.messages.Find(ctx, user.ID, messageID)
	if err != nil {
		return AttachmentContent{}, err
	}

	attachment, err := s.messages.FindAttachment(ctx, user.ID, messageID, attachmentID)
	if err != nil {
		return AttachmentContent{}, err
	}

	open, err := s.access.Open(ctx, user, message.MailboxID)
	if err != nil {
		return AttachmentContent{}, err
	}

	data, err := open.Provider.Attachment(ctx, open.Account, MessageRef(message), attachment.ExternalID)

	recordProviderCall(s.recorder, open, metrics.ProviderOperationAttachment, err)

	if err != nil {
		return AttachmentContent{}, providerFailure(ctx, s.mailboxes, open, err)
	}

	return AttachmentContent{Attachment: attachment, Data: data}, nil
}

func (s *MessageService) ProxyImage(ctx context.Context, user users.User, messageID uuid.UUID, rawURL string) (ProxiedImage, error) {
	if _, err := s.messages.Find(ctx, user.ID, messageID); err != nil {
		return ProxiedImage{}, err
	}

	return s.images.Fetch(ctx, rawURL)
}

func (s *MessageService) UpdateThread(ctx context.Context, user users.User, threadID uuid.UUID, change domain.ThreadChange) error {
	if change.Read == nil && change.Starred == nil && change.MoveTo == nil {
		return fmt.Errorf("%w: nothing to change", errs.ErrInvalid)
	}

	if change.MoveTo != nil && !movable(*change.MoveTo) {
		return fmt.Errorf("%w: a thread can only be moved to the inbox, archive, trash or spam", errs.ErrInvalid)
	}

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

	move, err := planMove(change.MoveTo, messages, folders)
	if err != nil {
		return err
	}

	open, err := s.access.Open(ctx, user, mailboxID)
	if err != nil {
		return err
	}

	flagsChanged := change.Read != nil || change.Starred != nil

	if flagsChanged {
		if err := s.messages.SetThreadFlags(ctx, user.ID, threadID, change); err != nil {
			return err
		}
	}

	request := modifyRequest(messages, folders, change)

	err = open.Provider.Modify(ctx, open.Account, request)

	recordProviderCall(s.recorder, open, metrics.ProviderOperationModify, err)

	if err != nil {
		if flagsChanged {
			s.restoreFlags(ctx, user.ID, mailboxID, messages, change)
		}

		return providerFailure(ctx, s.mailboxes, open, err)
	}

	if change.MoveTo == nil {
		return nil
	}

	return s.messages.MoveThread(ctx, user.ID, threadID, move.from, &move.to)
}

func (s *MessageService) restoreFlags(ctx context.Context, userID, mailboxID uuid.UUID, messages []domain.MessageWithLocations, change domain.ThreadChange) {
	updates := make([]domain.FlagUpdate, 0, len(messages))

	for _, message := range messages {
		update := domain.FlagUpdate{ExternalID: message.ExternalID}

		if change.Read != nil {
			read := message.IsRead
			update.IsRead = &read
		}

		if change.Starred != nil {
			starred := message.IsStarred
			update.IsStarred = &starred
		}

		updates = append(updates, update)
	}

	if err := s.messages.ApplyFlags(ctx, userID, mailboxID, updates); err != nil {
		slog.WarnContext(ctx, "restore thread flags after provider failure", "err", err)
	}
}
