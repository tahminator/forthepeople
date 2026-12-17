package handler_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/handler"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

type fakeHandlerAccounts struct {
	repository.AccountRepository
	list func(ctx context.Context, userID uuid.UUID) ([]domain.Account, error)
}

func (f *fakeHandlerAccounts) List(ctx context.Context, userID uuid.UUID) ([]domain.Account, error) {
	return f.list(ctx, userID)
}

type fakeHandlerCalendars struct {
	repository.CalendarRepository
	update func(ctx context.Context, userID, id uuid.UUID, update domain.CalendarUpdate) (domain.Calendar, error)
}

func (f *fakeHandlerCalendars) Update(ctx context.Context, userID, id uuid.UUID, update domain.CalendarUpdate) (domain.Calendar, error) {
	return f.update(ctx, userID, id, update)
}

type fakeHandlerEvents struct {
	repository.EventRepository
	findByICalUID func(ctx context.Context, userID uuid.UUID, icalUID string) ([]domain.ICalEvent, error)
}

func (f *fakeHandlerEvents) FindByICalUID(ctx context.Context, userID uuid.UUID, icalUID string) ([]domain.ICalEvent, error) {
	return f.findByICalUID(ctx, userID, icalUID)
}

type fakeEmbedOAuth struct {
	grant oauth.AccessGrant
	err   error
}

func (f fakeEmbedOAuth) VerifyAccessTokenFor(context.Context, string, string) (oauth.AccessGrant, error) {
	return f.grant, f.err
}

func TestAccountsHandlerHidesSecrets(t *testing.T) {
	user := newUser()
	secretCipher := "super-secret-refresh-token"
	accSvc := service.NewAccountService(
		&fakeHandlerAccounts{list: func(context.Context, uuid.UUID) ([]domain.Account, error) {
			return []domain.Account{{
				ID:                     uuid.New(),
				UserID:                 user.ID,
				Email:                  "ada@example.com",
				Color:                  domain.AccountColorBlue,
				Status:                 domain.AccountStatusActive,
				RefreshTokenCiphertext: &secretCipher,
			}}, nil
		}},
		nil,
		nil,
		nil,
		nil,
	)

	api := newAPI(t, user, handler.NewAccountHandler(accSvc, nil, session.CookieConfig{}))
	rec := api.Get("/api/accounts")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	out := decode[handler.AccountList](t, rec)
	if len(out.Items) != 1 || out.Items[0].Email != "ada@example.com" {
		t.Fatalf("accounts = %+v", out)
	}

	if strings.Contains(rec.Body.String(), secretCipher) || strings.Contains(rec.Body.String(), "refreshTokenCiphertext") || strings.Contains(rec.Body.String(), "googleSub") {
		t.Errorf("response leaked internal fields: %s", rec.Body.String())
	}
}

func TestCalendarsHandlerNotFoundAcrossTenants(t *testing.T) {
	user := newUser()
	calSvc := service.NewCalendarService(&fakeHandlerCalendars{
		update: func(context.Context, uuid.UUID, uuid.UUID, domain.CalendarUpdate) (domain.Calendar, error) {
			return domain.Calendar{}, errs.ErrNotFound
		},
	})

	api := newAPI(t, user, handler.NewCalendarHandler(calSvc))
	rec := api.Patch("/api/calendars/"+uuid.New().String(), map[string]any{"visible": false})

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestEmbedHandlerDisabledScopeAndExpiredResponses(t *testing.T) {
	_, apiDisabled := humatest.New(t)
	disabled := service.NewEmbedService(service.EmbedDependencies{SecretKey: []byte("0123456789abcdef0123456789abcdef"), Recorder: metrics.Noop{}})
	handler.NewEmbedHandler(disabled, fakeEmbedOAuth{}, "https://cal.example.test/api/embeds", nil).Register(apiDisabled)

	if rec := apiDisabled.Post("/api/embeds", "Authorization: Bearer tok", map[string]any{"icalUid": "1", "origin": "https://eml.example.test"}); rec.Code != http.StatusNotFound {
		t.Fatalf("disabled status = %d, want 404", rec.Code)
	}

	accepted := domain.TermsUpdatedAt.Add(time.Hour)
	now := time.Date(2026, time.March, 14, 12, 0, 0, 0, time.UTC)
	user := users.User{ID: uuid.New(), TermsAcceptedAt: &accepted}
	embeds := service.NewEmbedService(service.EmbedDependencies{
		SecretKey:      []byte("0123456789abcdef0123456789abcdef"),
		PublicURL:      "https://cal.example.test",
		AllowedOrigins: []string{"https://eml.example.test"},
		TokenTTL:       time.Hour,
		Events: &fakeHandlerEvents{
			findByICalUID: func(context.Context, uuid.UUID, string) ([]domain.ICalEvent, error) {
				return []domain.ICalEvent{{Event: domain.Event{ID: uuid.New(), EventData: domain.EventData{ICalUID: "uid-1", Start: now}}}}, nil
			},
		},
		Recorder: metrics.Noop{},
		Now:      func() time.Time { return now },
	})

	_, apiForbidden := humatest.New(t)
	handler.NewEmbedHandler(embeds, fakeEmbedOAuth{grant: oauth.AccessGrant{User: user, Scopes: []oauth.Scope{domain.ScopeRead}}}, "https://cal.example.test/api/embeds", nil).Register(apiForbidden)

	if rec := apiForbidden.Post("/api/embeds", "Authorization: Bearer tok", map[string]any{"icalUid": "uid-1", "origin": "https://eml.example.test"}); rec.Code != http.StatusForbidden {
		t.Errorf("missing scope status = %d, want 403", rec.Code)
	}

	_, apiEnabled := humatest.New(t)
	handler.NewEmbedHandler(embeds, fakeEmbedOAuth{grant: oauth.AccessGrant{User: user, Scopes: []oauth.Scope{domain.ScopeEmbed}}}, "https://cal.example.test/api/embeds", nil).Register(apiEnabled)

	mintRec := apiEnabled.Post("/api/embeds", "Authorization: Bearer tok", map[string]any{"icalUid": "uid-1", "origin": "https://eml.example.test"})
	if mintRec.Code != http.StatusCreated {
		t.Fatalf("mint status = %d, body = %s", mintRec.Code, mintRec.Body.String())
	}

	minted := decode[handler.MintEmbedResponse](t, mintRec)
	_, token, _ := strings.Cut(minted.URL, "#token=")

	now = now.Add(2 * time.Hour)

	expiredRec := apiEnabled.Get("/api/embed/event", "Authorization: Bearer "+token)
	if expiredRec.Code != http.StatusUnauthorized || !strings.Contains(expiredRec.Body.String(), `"status":"expired"`) {
		t.Errorf("expired response = %d %s, want 401 with status expired", expiredRec.Code, expiredRec.Body.String())
	}
}
