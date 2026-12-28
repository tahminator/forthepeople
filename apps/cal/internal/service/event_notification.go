package service

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pushsub"
)

const (
	notifySummaryAbove  = 5
	notifyAppTitle      = "cal"
	notifyHiddenInvite  = "New invitation"
	notifyHiddenRemind  = "Upcoming event"
	notifyUntitledEvent = "Untitled event"
	reminderGraceWindow = 2 * time.Hour
	reminderLateWindow  = 5 * time.Minute
)

type PushDispatcher interface {
	Enabled() bool
	SendToUser(ctx context.Context, userID uuid.UUID, message pushsub.Message) error
}

type NotificationService struct {
	notifications repository.EventNotificationRepository
	push          PushDispatcher
	now           func() time.Time
}

func NewNotificationService(notifications repository.EventNotificationRepository, push PushDispatcher) *NotificationService {
	return &NotificationService{
		notifications: notifications,
		push:          push,
		now:           time.Now,
	}
}

func (s *NotificationService) Settings(ctx context.Context, userID uuid.UUID) (domain.EventNotificationSettings, error) {
	settings, err := s.notifications.Settings(ctx, userID)
	if err != nil {
		return domain.EventNotificationSettings{}, fmt.Errorf("load notification settings: %w", err)
	}

	return settings, nil
}

func (s *NotificationService) SetShowPreviews(ctx context.Context, userID uuid.UUID, showPreviews bool) error {
	if err := s.notifications.SetShowPreviews(ctx, userID, showPreviews); err != nil {
		return fmt.Errorf("save show previews: %w", err)
	}

	return nil
}

func (s *NotificationService) SetReminderMinutes(ctx context.Context, userID uuid.UUID, minutes *int) error {
	if minutes != nil {
		switch *minutes {
		case 0, 5, 10, 15, 30, 60:
		default:
			return fmt.Errorf("%w: reminderMinutes must be 0, 5, 10, 15, 30, 60 or -1 for off", errs.ErrInvalid)
		}
	}

	if err := s.notifications.SetReminderMinutes(ctx, userID, minutes); err != nil {
		return fmt.Errorf("save reminder minutes: %w", err)
	}

	return nil
}

func (s *NotificationService) SetAccountNotify(ctx context.Context, userID, accountID uuid.UUID, notify bool) error {
	if err := s.notifications.SetAccountNotify(ctx, userID, accountID, notify); err != nil {
		return fmt.Errorf("save account notify: %w", err)
	}

	return nil
}

func (s *NotificationService) AccountSynced(ctx context.Context, userID, accountID uuid.UUID) {
	if !s.push.Enabled() {
		return
	}

	claim, err := s.notifications.ClaimInvitations(ctx, userID, accountID)
	if err != nil {
		slog.WarnContext(ctx, "claim invitations for notification", "account_id", accountID, "err", err)

		return
	}

	if claim.Baseline || !claim.Notify || len(claim.Events) == 0 {
		return
	}

	grouped := groupInvitationSeries(claim.Events)
	messages := composeInvitationMessages(accountID, claim, grouped)
	badge := s.badge(ctx, userID)

	for _, message := range messages {
		message.Badge = badge

		if err := s.push.SendToUser(ctx, userID, message); err != nil {
			slog.WarnContext(ctx, "send invitation notification", "account_id", accountID, "err", err)
		}
	}
}

func (s *NotificationService) SendReminders(ctx context.Context, now time.Time) {
	if !s.push.Enabled() {
		return
	}

	claims, err := s.notifications.ClaimReminders(ctx, now.UTC(), reminderGraceWindow, reminderLateWindow)
	if err != nil {
		slog.WarnContext(ctx, "claim reminders", "err", err)

		return
	}

	badges := map[uuid.UUID]*int{}

	for _, claim := range claims {
		if !claim.Send {
			continue
		}

		badge, cached := badges[claim.Event.UserID]
		if !cached {
			badge = s.badge(ctx, claim.Event.UserID)
			badges[claim.Event.UserID] = badge
		}

		message := composeReminderMessage(claim)
		message.Badge = badge

		if err := s.push.SendToUser(ctx, claim.Event.UserID, message); err != nil {
			slog.WarnContext(ctx, "send reminder notification", "event_id", claim.Event.ID, "err", err)
		}
	}
}

func (s *NotificationService) badge(ctx context.Context, userID uuid.UUID) *int {
	pending, err := s.notifications.PendingInvitationCount(ctx, userID)
	if err != nil {
		slog.WarnContext(ctx, "count pending invitations for badge", "err", err)

		return nil
	}

	return &pending
}

func groupInvitationSeries(events []domain.Event) []domain.Event {
	grouped := map[string]domain.Event{}

	for _, event := range events {
		key := invitationSeriesKey(event)

		if current, ok := grouped[key]; !ok || event.Start.Before(current.Start) {
			grouped[key] = event
		}
	}

	result := make([]domain.Event, 0, len(grouped))
	for _, event := range grouped {
		result = append(result, event)
	}

	slices.SortFunc(result, func(a, b domain.Event) int {
		if byStart := a.Start.Compare(b.Start); byStart != 0 {
			return byStart
		}

		return slices.Compare(a.ID[:], b.ID[:])
	})

	return result
}

func invitationSeriesKey(event domain.Event) string {
	if event.RecurringEventID != nil && *event.RecurringEventID != "" {
		return *event.RecurringEventID
	}

	return event.ID.String()
}

func composeInvitationMessages(accountID uuid.UUID, claim domain.InvitationClaim, events []domain.Event) []pushsub.Message {
	if len(events) > notifySummaryAbove {
		return []pushsub.Message{{
			Title: notifyAppTitle,
			Body:  fmt.Sprintf("%d new invitations in %s", len(events), claim.AccountEmail),
			Tag:   "account-" + accountID.String(),
			URL:   "/schedule?account=" + accountID.String(),
		}}
	}

	messages := make([]pushsub.Message, 0, len(events))

	for _, event := range events {
		message := pushsub.Message{
			Title: notifyHiddenInvite,
			Body:  claim.AccountEmail,
			Tag:   "invite-" + invitationSeriesKey(event),
			URL:   "/events/" + event.ID.String(),
		}

		if claim.ShowPreviews {
			message.Title = eventSummaryOf(event)
			message.Body = invitationPreviewBody(event)
		}

		messages = append(messages, message)
	}

	return messages
}

func composeReminderMessage(claim domain.ReminderClaim) pushsub.Message {
	event := claim.Event
	message := pushsub.Message{
		Title: notifyHiddenRemind,
		Body:  claim.AccountEmail,
		Tag:   "reminder-" + event.ID.String(),
		URL:   "/events/" + event.ID.String(),
	}

	if !claim.ShowPreviews {
		return message
	}

	summary := eventSummaryOf(event)
	if claim.ReminderMinutes == 0 {
		message.Title = "Now: " + summary
	} else {
		message.Title = fmt.Sprintf("In %d min: %s", claim.ReminderMinutes, summary)
	}

	message.Body = reminderPreviewBody(event)

	return message
}

func eventSummaryOf(event domain.Event) string {
	if event.Summary == "" {
		return notifyUntitledEvent
	}

	return event.Summary
}

func invitationPreviewBody(event domain.Event) string {
	when := formatNotificationWhen(event)
	who := organizerLabel(event)

	if who == "" {
		return when
	}

	return when + " · " + who
}

func reminderPreviewBody(event domain.Event) string {
	when := formatNotificationTimeOnly(event)

	if event.Location == "" {
		return when
	}

	return when + " · " + event.Location
}

func formatNotificationWhen(event domain.Event) string {
	loc := eventLocation(event)
	start := event.Start.In(loc)
	end := event.End.In(loc)

	if event.AllDay {
		return event.Start.UTC().Format("Mon, Jan 2") + " · All day"
	}

	if start.Format("2006-01-02") == end.Format("2006-01-02") {
		return fmt.Sprintf("%s, %s – %s", start.Format("Mon, Jan 2"), start.Format("15:04"), end.Format("15:04"))
	}

	return fmt.Sprintf("%s – %s", start.Format("Mon, Jan 2, 15:04"), end.Format("Mon, Jan 2, 15:04"))
}

func formatNotificationTimeOnly(event domain.Event) string {
	loc := eventLocation(event)
	start := event.Start.In(loc)
	end := event.End.In(loc)

	return fmt.Sprintf("%s – %s", start.Format("15:04"), end.Format("15:04"))
}

func eventLocation(event domain.Event) *time.Location {
	if event.TimeZone == "" {
		return time.UTC
	}

	loc, err := time.LoadLocation(event.TimeZone)
	if err != nil {
		return time.UTC
	}

	return loc
}

func organizerLabel(event domain.Event) string {
	if event.Organizer == nil {
		return ""
	}

	if event.Organizer.Name != "" {
		return event.Organizer.Name
	}

	return event.Organizer.Email
}
