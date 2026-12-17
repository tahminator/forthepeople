package service

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
)

type fakeEventNotifications struct {
	repository.EventNotificationRepository
	claimInvitations domain.InvitationClaim
	claims           []domain.ReminderClaim
	pending          int
	setReminder      *int
}

func (f *fakeEventNotifications) SetReminderMinutes(_ context.Context, _ uuid.UUID, minutes *int) error {
	f.setReminder = minutes

	return nil
}

func (f *fakeEventNotifications) ClaimInvitations(context.Context, uuid.UUID, uuid.UUID) (domain.InvitationClaim, error) {
	return f.claimInvitations, nil
}

func (f *fakeEventNotifications) PendingInvitationCount(context.Context, uuid.UUID) (int, error) {
	return f.pending, nil
}

func (f *fakeEventNotifications) ClaimReminders(context.Context, time.Time, time.Duration, time.Duration) ([]domain.ReminderClaim, error) {
	return f.claims, nil
}

func TestNotificationServiceReminderOptions(t *testing.T) {
	repo := &fakeEventNotifications{}
	svc := NewNotificationService(repo, &fakePushDispatcher{})
	userID := uuid.New()

	invalid := 12
	if err := svc.SetReminderMinutes(t.Context(), userID, &invalid); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("SetReminderMinutes(12) = %v, want ErrInvalid", err)
	}

	valid := 15
	if err := svc.SetReminderMinutes(t.Context(), userID, &valid); err != nil {
		t.Fatalf("SetReminderMinutes(15) = %v", err)
	}

	if repo.setReminder == nil || *repo.setReminder != 15 {
		t.Errorf("saved reminder = %v, want 15", repo.setReminder)
	}
}

func TestNotificationServiceAccountSyncedAndReminders(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	push := &fakePushDispatcher{enabled: true}
	master := "series-1"
	repo := &fakeEventNotifications{
		pending: 2,
		claimInvitations: domain.InvitationClaim{
			Notify:       true,
			AccountEmail: "work@example.com",
			ShowPreviews: false,
			Events: []domain.Event{
				{ID: uuid.New(), UserID: userID, AccountID: accountID, EventData: domain.EventData{Summary: "Standup", RecurringEventID: &master, Start: fixedNow}},
				{ID: uuid.New(), UserID: userID, AccountID: accountID, EventData: domain.EventData{Summary: "Standup", RecurringEventID: &master, Start: fixedNow.Add(24 * time.Hour)}},
			},
		},
		claims: []domain.ReminderClaim{
			{
				Send:            true,
				AccountEmail:    "work@example.com",
				ShowPreviews:    true,
				ReminderMinutes: 10,
				Event:           domain.Event{ID: uuid.New(), UserID: userID, AccountID: accountID, EventData: domain.EventData{Summary: "Design Review", Start: fixedNow.Add(10 * time.Minute)}},
			},
		},
	}

	svc := NewNotificationService(repo, push)
	svc.AccountSynced(t.Context(), userID, accountID)

	if len(push.sent) != 1 || push.sent[0].message.Title != notifyHiddenInvite {
		t.Fatalf("sent invitations = %+v, want 1 hidden invitation", push.sent)
	}

	push.sent = nil
	svc.SendReminders(t.Context(), fixedNow)

	if len(push.sent) != 1 || push.sent[0].message.Title != "In 10 min: Design Review" {
		t.Fatalf("sent reminders = %+v, want In 10 min: Design Review", push.sent)
	}
}
