package service

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/internal/pushsub"
)

const (
	notifyFreshness    = time.Hour
	notifySummaryAbove = 5
	notifyTitle        = "eml"
	notifyHiddenTitle  = "New message"
	notifyNoSubject    = "(no subject)"
)

type MailSyncListener interface {
	MailboxSynced(ctx context.Context, userID, mailboxID uuid.UUID)
}

type NoopMailSyncListener struct{}

func (NoopMailSyncListener) MailboxSynced(context.Context, uuid.UUID, uuid.UUID) {}

type PushDispatcher interface {
	Enabled() bool
	SendToUser(ctx context.Context, userID uuid.UUID, message pushsub.Message) error
}

type NotificationService struct {
	notifications repository.NotificationRepository
	push          PushDispatcher
	now           func() time.Time
}

func NewNotificationService(notifications repository.NotificationRepository, push PushDispatcher) *NotificationService {
	return &NotificationService{
		notifications: notifications,
		push:          push,
		now:           time.Now,
	}
}

func (s *NotificationService) Settings(ctx context.Context, userID uuid.UUID) (domain.NotificationSettings, error) {
	settings, err := s.notifications.Settings(ctx, userID)
	if err != nil {
		return domain.NotificationSettings{}, fmt.Errorf("load notification settings: %w", err)
	}

	return settings, nil
}

func (s *NotificationService) SetShowPreviews(ctx context.Context, userID uuid.UUID, showPreviews bool) error {
	if err := s.notifications.SetShowPreviews(ctx, userID, showPreviews); err != nil {
		return fmt.Errorf("save show previews: %w", err)
	}

	return nil
}

func (s *NotificationService) SetMailboxNotify(ctx context.Context, userID, mailboxID uuid.UUID, notify bool) error {
	if err := s.notifications.SetMailboxNotify(ctx, userID, mailboxID, notify); err != nil {
		return fmt.Errorf("save mailbox notify: %w", err)
	}

	return nil
}

func (s *NotificationService) MailboxSynced(ctx context.Context, userID, mailboxID uuid.UUID) {
	if !s.push.Enabled() {
		return
	}

	claim, err := s.notifications.ClaimNewMail(ctx, userID, mailboxID)
	if err != nil {
		slog.WarnContext(ctx, "claim new mail for notification", "mailbox_id", mailboxID, "err", err)

		return
	}

	if claim.Baseline || !claim.Notify {
		return
	}

	threads := s.freshThreads(claim.Messages)
	if len(threads) == 0 {
		return
	}

	messages := s.compose(mailboxID, claim, threads)

	badge := s.badge(ctx, userID)

	for _, message := range messages {
		message.Badge = badge

		if err := s.push.SendToUser(ctx, userID, message); err != nil {
			slog.WarnContext(ctx, "send new mail notification", "mailbox_id", mailboxID, "err", err)
		}
	}
}

func (s *NotificationService) freshThreads(messages []domain.NewMail) []domain.NewMail {
	cutoff := s.now().Add(-notifyFreshness)
	newest := map[uuid.UUID]domain.NewMail{}

	for _, message := range messages {
		if message.IsRead || message.ReceivedAt.Before(cutoff) {
			continue
		}

		if current, ok := newest[message.ThreadID]; !ok || message.ReceivedAt.After(current.ReceivedAt) {
			newest[message.ThreadID] = message
		}
	}

	threads := make([]domain.NewMail, 0, len(newest))

	for _, message := range newest {
		threads = append(threads, message)
	}

	slices.SortFunc(threads, func(a, b domain.NewMail) int {
		if byTime := b.ReceivedAt.Compare(a.ReceivedAt); byTime != 0 {
			return byTime
		}

		return slices.Compare(a.ThreadID[:], b.ThreadID[:])
	})

	return threads
}

func (s *NotificationService) compose(mailboxID uuid.UUID, claim domain.NewMailClaim, threads []domain.NewMail) []pushsub.Message {
	if len(threads) > notifySummaryAbove {
		return []pushsub.Message{{
			Title: notifyTitle,
			Body:  fmt.Sprintf("%d new messages in %s", s.countMessages(claim.Messages, threads), claim.MailboxEmail),
			Tag:   "mailbox-" + mailboxID.String(),
			URL:   "/?mailbox=" + mailboxID.String(),
		}}
	}

	messages := make([]pushsub.Message, 0, len(threads))

	for _, thread := range threads {
		message := pushsub.Message{
			Title: notifyHiddenTitle,
			Body:  claim.MailboxEmail,
			Tag:   thread.ThreadID.String(),
			URL:   "/threads/" + thread.ThreadID.String(),
		}

		if claim.ShowPreviews {
			message.Title = senderOf(thread)
			message.Body = subjectOf(thread)
		}

		messages = append(messages, message)
	}

	return messages
}

func (s *NotificationService) countMessages(messages []domain.NewMail, threads []domain.NewMail) int {
	fresh := map[uuid.UUID]bool{}

	for _, thread := range threads {
		fresh[thread.ThreadID] = true
	}

	cutoff := s.now().Add(-notifyFreshness)
	count := 0

	for _, message := range messages {
		if fresh[message.ThreadID] && !message.IsRead && !message.ReceivedAt.Before(cutoff) {
			count++
		}
	}

	return count
}

func (s *NotificationService) badge(ctx context.Context, userID uuid.UUID) *int {
	unread, err := s.notifications.UnreadInboxThreads(ctx, userID)
	if err != nil {
		slog.WarnContext(ctx, "count unread inbox threads for badge", "err", err)

		return nil
	}

	return &unread
}

func senderOf(message domain.NewMail) string {
	if message.FromName != nil && *message.FromName != "" {
		return *message.FromName
	}

	return message.FromEmail
}

func subjectOf(message domain.NewMail) string {
	if message.Subject == "" {
		return notifyNoSubject
	}

	return message.Subject
}
