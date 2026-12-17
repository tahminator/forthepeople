package service

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/internal/secret"
	"github.com/tahminator/forthepeople/internal/users"
)

func TestAccountServiceFinishGoogleValidationAndColors(t *testing.T) {
	user := users.User{ID: uuid.New(), Email: "ada@example.com"}
	revoked := 0
	var created domain.NewAccount

	auth := fakeAuthorizer{
		requiredScopes: []string{"scope:events", "scope:cal"},
		exchange: func(context.Context, string, string, string) (calendar.GoogleGrant, error) {
			return calendar.GoogleGrant{
				Subject:       "sub-1",
				Email:         "work@example.com",
				EmailVerified: true,
				RefreshToken:  secret.New("tok-1"),
				Scopes:        []string{"scope:events"},
			}, nil
		},
		revoke: func(context.Context, secret.String) error {
			revoked++

			return nil
		},
	}

	svc := NewAccountService(&fakeAccounts{}, fakeSealer{}, auth, &fakeCalendarProvider{}, nil)

	start, err := svc.StartGoogle(t.Context(), user, nil, "")
	if err != nil {
		t.Fatalf("StartGoogle: %v", err)
	}

	if _, err := svc.FinishGoogle(t.Context(), user, GoogleAccountCallback{
		Code:    "code",
		State:   start.Pending.State,
		Pending: start.Pending,
	}); !errors.Is(err, ErrGoogleScopes) {
		t.Fatalf("missing scope err = %v, want ErrGoogleScopes", err)
	}

	if revoked != 1 {
		t.Errorf("revoked = %d, want 1", revoked)
	}

	auth.exchange = func(context.Context, string, string, string) (calendar.GoogleGrant, error) {
		return calendar.GoogleGrant{
			Subject:       "sub-1",
			Email:         "work@example.com",
			EmailVerified: true,
			RefreshToken:  secret.New("tok-2"),
			Scopes:        []string{"scope:events", "scope:cal"},
		}, nil
	}

	accountsRepo := &fakeAccounts{
		list: func(context.Context, uuid.UUID) ([]domain.Account, error) {
			return []domain.Account{{ID: uuid.New(), Color: domain.AccountColorBlue}}, nil
		},
		create: func(_ context.Context, _ uuid.UUID, account domain.NewAccount, _ int) (domain.Account, error) {
			created = account

			return domain.Account{ID: account.ID, Email: account.Email, Color: account.Color}, nil
		},
	}

	svc = NewAccountService(accountsRepo, fakeSealer{}, auth, &fakeCalendarProvider{}, nil)

	saved, err := svc.FinishGoogle(t.Context(), user, GoogleAccountCallback{
		Code:    "code",
		State:   start.Pending.State,
		Pending: start.Pending,
	})
	if err != nil {
		t.Fatalf("FinishGoogle: %v", err)
	}

	if saved.Color != domain.AccountColorGray || created.Credentials.RefreshTokenCiphertext == "" {
		t.Errorf("saved = %+v, created = %+v", saved, created)
	}
}
