package service

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/users"
)

func TestEventServiceRangeLiveFallbackAndRespond(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	calID := uuid.New()
	eventID := uuid.New()
	user := users.User{ID: userID}
	cipher := fakeSealer{}.EncryptBound("rt", refreshTokenContext(userID, accountID))
	account := domain.Account{ID: accountID, UserID: userID, Email: "ada@example.com", Status: domain.AccountStatusActive, RefreshTokenCiphertext: &cipher}

	ws := fixedNow.AddDate(0, 0, -5)
	we := fixedNow.AddDate(0, 0, 5)
	cal := domain.Calendar{
		ID:          calID,
		UserID:      userID,
		AccountID:   accountID,
		ExternalID:  "primary",
		AccessRole:  domain.CalendarAccessOwner,
		Visible:     true,
		WindowStart: &ws,
		WindowEnd:   &we,
	}

	stored := domain.Event{
		ID:         eventID,
		UserID:     userID,
		AccountID:  accountID,
		CalendarID: calID,
		EventData:  domain.EventData{ExternalID: "g-1", Summary: "Stored", Start: fixedNow, End: fixedNow.Add(time.Hour)},
	}

	liveCalls := 0
	var responded domain.AttendeeStatus

	provider := &fakeCalendarProvider{
		events: func(context.Context, calendar.Credentials, string, time.Time, time.Time) ([]domain.EventData, error) {
			liveCalls++

			return []domain.EventData{{ExternalID: "g-far", Summary: "Far Future", Start: we.Add(time.Hour), End: we.Add(2 * time.Hour)}}, nil
		},
		respond: func(_ context.Context, _ calendar.Credentials, _, _ string, status domain.AttendeeStatus, _ string) (domain.EventData, error) {
			responded = status

			return domain.EventData{ExternalID: "g-1", Summary: "Stored", SelfStatus: &status}, nil
		},
	}

	accountsRepo := &fakeAccounts{
		list: func(context.Context, uuid.UUID) ([]domain.Account, error) { return []domain.Account{account}, nil },
		find: func(context.Context, uuid.UUID, uuid.UUID) (domain.Account, error) { return account, nil },
	}

	svc := NewEventService(
		NewCalendarAccess(accountsRepo, fakeSealer{}, provider),
		accountsRepo,
		&fakeCalendars{
			list: func(context.Context, uuid.UUID) ([]domain.Calendar, error) { return []domain.Calendar{cal}, nil },
			find: func(context.Context, uuid.UUID, uuid.UUID) (domain.Calendar, error) { return cal, nil },
		},
		&fakeEvents{
			rangeFn: func(context.Context, uuid.UUID, domain.EventQuery) ([]domain.Event, error) {
				return []domain.Event{stored}, nil
			},
			find: func(context.Context, uuid.UUID, uuid.UUID) (domain.Event, error) { return stored, nil },
			upsert: func(_ context.Context, _, _, _ uuid.UUID, items []domain.EventData) ([]domain.Event, error) {
				return []domain.Event{{ID: eventID, UserID: userID, AccountID: accountID, CalendarID: calID, EventData: items[0]}}, nil
			},
		},
		nil,
		nil,
		metrics.Noop{},
	)

	inWindow, err := svc.Range(t.Context(), user, fixedNow, fixedNow.Add(24*time.Hour), nil, nil)
	if err != nil || len(inWindow) != 1 || liveCalls != 0 {
		t.Fatalf("inWindow = %d err=%v liveCalls=%d", len(inWindow), err, liveCalls)
	}

	wide, err := svc.Range(t.Context(), user, fixedNow, we.Add(48*time.Hour), nil, nil)
	if err != nil || len(wide) != 2 || liveCalls != 1 {
		t.Fatalf("wide = %d err=%v liveCalls=%d", len(wide), err, liveCalls)
	}

	if _, err := svc.Respond(t.Context(), user, eventID, domain.AttendeeStatusNeedsAction, ""); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("invalid rsvp err = %v", err)
	}

	updated, err := svc.Respond(t.Context(), user, eventID, domain.AttendeeStatusAccepted, "")
	if err != nil || responded != domain.AttendeeStatusAccepted || updated.SelfStatus == nil || *updated.SelfStatus != domain.AttendeeStatusAccepted {
		t.Fatalf("Respond = %+v, err = %v", updated, err)
	}
}
