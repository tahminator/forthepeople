package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/users"
)

func TestEmbedServiceMintVerifyAndLiveEvent(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	calendarID := uuid.New()
	eventID := uuid.New()
	accepted := domain.TermsUpdatedAt.Add(time.Hour)
	user := users.User{ID: userID, Email: "ada@example.com", TermsAcceptedAt: &accepted}
	cipher := fakeSealer{}.EncryptBound("rt", refreshTokenContext(userID, accountID))
	account := domain.Account{ID: accountID, UserID: userID, Email: "ada@example.com", RefreshTokenCiphertext: &cipher}
	cal := domain.Calendar{ID: calendarID, UserID: userID, AccountID: accountID, ExternalID: "primary", Name: "Ada", Color: "#0066cc"}
	storedEvent := domain.Event{
		ID:         eventID,
		UserID:     userID,
		AccountID:  accountID,
		CalendarID: calendarID,
		EventData:  domain.EventData{ExternalID: "g-1", ICalUID: "uid-1", Summary: "Stored Title", Start: fixedNow, End: fixedNow.Add(time.Hour)},
	}

	upserted := false
	provider := &fakeCalendarProvider{
		event: func(context.Context, calendar.Credentials, string, string) (domain.EventData, error) {
			return domain.EventData{ExternalID: "g-1", ICalUID: "uid-1", Summary: "Live Title", Start: fixedNow, End: fixedNow.Add(time.Hour)}, nil
		},
	}

	svc := NewEmbedService(EmbedDependencies{
		SecretKey:      []byte("0123456789abcdef0123456789abcdef"),
		PublicURL:      "https://cal.example.test",
		AllowedOrigins: []string{"https://eml.example.test"},
		TokenTTL:       time.Hour,
		Users: &fakeUsers{findByID: func(context.Context, uuid.UUID) (users.User, error) {
			return user, nil
		}},
		Accounts: &fakeAccounts{find: func(context.Context, uuid.UUID, uuid.UUID) (domain.Account, error) {
			return account, nil
		}},
		Calendars: &fakeCalendars{find: func(context.Context, uuid.UUID, uuid.UUID) (domain.Calendar, error) {
			return cal, nil
		}},
		Events: &fakeEvents{
			find: func(context.Context, uuid.UUID, uuid.UUID) (domain.Event, error) {
				return storedEvent, nil
			},
			findByICalUID: func(context.Context, uuid.UUID, string) ([]domain.ICalEvent, error) {
				return []domain.ICalEvent{{Event: storedEvent, AccountEmail: "ada@example.com"}}, nil
			},
			upsert: func(_ context.Context, _, _, _ uuid.UUID, events []domain.EventData) ([]domain.Event, error) {
				upserted = true

				return []domain.Event{{ID: eventID, UserID: userID, AccountID: accountID, CalendarID: calendarID, EventData: events[0]}}, nil
			},
		},
		Access:   NewCalendarAccess(&fakeAccounts{}, fakeSealer{}, provider),
		Recorder: metrics.Noop{},
		Now:      fixedClock,
	})

	if _, err := svc.Mint(t.Context(), user, "uid-1", "", nil, "https://evil.example.test"); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("bad origin err = %v, want ErrInvalid", err)
	}

	minted, err := svc.Mint(t.Context(), user, "uid-1", "", nil, "https://eml.example.test")
	if err != nil {
		t.Fatalf("Mint: %v", err)
	}

	_, token, _ := strings.Cut(minted.URL, "#token=")

	claims, err := svc.Verify(token)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}

	view, err := svc.Event(t.Context(), claims)
	if err != nil {
		t.Fatalf("Event: %v", err)
	}

	if view.Event.Summary != "Live Title" || !upserted || view.ParentOrigin != "https://eml.example.test" {
		t.Errorf("view = %+v, upserted = %v", view, upserted)
	}

	if _, err := svc.Verify(token + "tamper"); !errors.Is(err, oauth.ErrInvalidAccessToken) {
		t.Errorf("tampered err = %v, want ErrInvalidToken", err)
	}

	svc.now = func() time.Time { return fixedNow.Add(2 * time.Hour) }
	if _, err := svc.Verify(token); !errors.Is(err, ErrEmbedExpired) {
		t.Errorf("expired err = %v, want ErrEmbedExpired", err)
	}
}
