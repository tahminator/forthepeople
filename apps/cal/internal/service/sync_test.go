package service

import (
	"context"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/internal/users"
)

func TestSyncServiceFullAnd410ResyncAndReauth(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	calID := uuid.New()
	user := users.User{ID: userID}
	cipher := fakeSealer{}.EncryptBound("rt", refreshTokenContext(userID, accountID))
	account := domain.Account{
		ID:                     accountID,
		UserID:                 userID,
		Email:                  "ada@example.com",
		Status:                 domain.AccountStatusActive,
		RefreshTokenCiphertext: &cipher,
	}

	syncToken := "tok-old"
	ws := fixedNow.AddDate(0, 0, -90)
	storedCal := domain.Calendar{
		ID:          calID,
		UserID:      userID,
		AccountID:   accountID,
		ExternalID:  "primary",
		SyncToken:   &syncToken,
		WindowStart: &ws,
	}

	var (
		clearedToken bool
		deletedExt   []string
		savedToken   string
		syncCalls    int
		notified     int
	)

	provider := &fakeCalendarProvider{
		calendars: func(context.Context, calendar.Credentials) ([]domain.CalendarUpsert, error) {
			return []domain.CalendarUpsert{{ExternalID: "primary", Name: "Ada", Selected: true}}, nil
		},
		syncEvents: func(_ context.Context, _ calendar.Credentials, _ string, req calendar.SyncRequest) (calendar.SyncPage, error) {
			syncCalls++
			if req.SyncToken == "tok-old" {
				return calendar.SyncPage{}, calendar.ErrSyncExpired
			}

			return calendar.SyncPage{
				Events:        []domain.EventData{{ExternalID: "ev-1", Summary: "Standup", Start: fixedNow, End: fixedNow.Add(time.Hour)}},
				Removed:       []string{"ev-gone"},
				NextSyncToken: "tok-new",
			}, nil
		},
	}

	svc := NewSyncService(
		NewCalendarAccess(&fakeAccounts{}, fakeSealer{}, provider),
		&fakeAccounts{
			find: func(context.Context, uuid.UUID, uuid.UUID) (domain.Account, error) { return account, nil },
		},
		&fakeCalendars{
			upsert: func(context.Context, uuid.UUID, uuid.UUID, []domain.CalendarUpsert) ([]domain.Calendar, error) {
				return []domain.Calendar{storedCal}, nil
			},
			clearSyncToken: func(context.Context, uuid.UUID, uuid.UUID) error {
				clearedToken = true

				return nil
			},
			saveSyncState: func(_ context.Context, _, _ uuid.UUID, state domain.CalendarSyncState) error {
				if state.SyncToken != nil {
					savedToken = *state.SyncToken
				}

				return nil
			},
		},
		&fakeEvents{
			deleteExternal: func(_ context.Context, _, _ uuid.UUID, ids []string) error {
				deletedExt = append(deletedExt, ids...)

				return nil
			},
		},
		nil,
		metrics.Noop{},
		SyncSettings{Cooldown: time.Second, PastDays: 90, FutureDays: 365},
		fixedClock,
		syncNotifyFunc(func(context.Context, uuid.UUID, uuid.UUID) { notified++ }),
	)

	results, err := svc.SyncNow(t.Context(), user, &accountID)
	if err != nil {
		t.Fatalf("SyncNow: %v", err)
	}

	if len(results) != 1 || results[0].Outcome != SyncOutcomeSynced {
		t.Fatalf("results = %+v", results)
	}

	if !clearedToken || syncCalls != 2 || savedToken != "tok-new" || !slices.Equal(deletedExt, []string{"ev-gone"}) || notified != 1 {
		t.Errorf("cleared=%v calls=%d saved=%q deleted=%v notified=%d", clearedToken, syncCalls, savedToken, deletedExt, notified)
	}

	var markedStatus domain.AccountStatus
	provider.calendars = func(context.Context, calendar.Credentials) ([]domain.CalendarUpsert, error) {
		return nil, calendar.ErrReauthRequired
	}
	svc.accounts = &fakeAccounts{
		find: func(context.Context, uuid.UUID, uuid.UUID) (domain.Account, error) { return account, nil },
		setSyncState: func(_ context.Context, _, _ uuid.UUID, result domain.AccountSyncResult) error {
			markedStatus = result.Status

			return nil
		},
	}

	results, err = svc.SyncNow(t.Context(), user, &accountID)
	if err != nil || results[0].Outcome != SyncOutcomeNeedsReauth || markedStatus != domain.AccountStatusNeedsReauth {
		t.Errorf("reauth results=%+v err=%v status=%s", results, err, markedStatus)
	}
}

type syncNotifyFunc func(ctx context.Context, userID, accountID uuid.UUID)

func (f syncNotifyFunc) AccountSynced(ctx context.Context, userID, accountID uuid.UUID) {
	f(ctx, userID, accountID)
}
