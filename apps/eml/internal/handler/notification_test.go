package handler_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/handler"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pushsub"
)

type fakeNotifications struct {
	repository.NotificationRepository
	settings domain.NotificationSettings
	owned    uuid.UUID
	previews bool
	notify   map[uuid.UUID]bool
}

func (f *fakeNotifications) Settings(context.Context, uuid.UUID) (domain.NotificationSettings, error) {
	return domain.NotificationSettings{ShowPreviews: f.previews, Mailboxes: f.settings.Mailboxes}, nil
}

func (f *fakeNotifications) SetShowPreviews(_ context.Context, _ uuid.UUID, showPreviews bool) error {
	f.previews = showPreviews

	return nil
}

func (f *fakeNotifications) SetMailboxNotify(_ context.Context, _, mailboxID uuid.UUID, notify bool) error {
	if mailboxID != f.owned {
		return errs.ErrNotFound
	}

	f.notify[mailboxID] = notify

	return nil
}

type idleDispatcher struct{}

func (idleDispatcher) Enabled() bool {
	return false
}

func (idleDispatcher) SendToUser(context.Context, uuid.UUID, pushsub.Message) error {
	return nil
}

func newNotificationHandler(notifications *fakeNotifications) *handler.NotificationHandler {
	return handler.NewNotificationHandler(service.NewNotificationService(notifications, idleDispatcher{}))
}

func TestNotificationSettingsListsMailboxesInOrder(t *testing.T) {
	first, second := uuid.New(), uuid.New()
	notifications := &fakeNotifications{
		settings: domain.NotificationSettings{Mailboxes: []domain.MailboxNotification{{MailboxID: first, Notify: true}, {MailboxID: second, Notify: false}}},
		previews: true,
	}
	api := newAPI(t, newUser(), newNotificationHandler(notifications))

	rec := api.Get("/api/notifications/settings")

	want := `{"showPreviews":true,"mailboxes":[{"mailboxId":"` + first.String() + `","notify":true},{"mailboxId":"` + second.String() + `","notify":false}]}`

	if rec.Code != http.StatusOK || !strings.Contains(strings.ReplaceAll(rec.Body.String(), "\n", ""), want) {
		t.Errorf("status %d body %s, want 200 containing %s", rec.Code, rec.Body.String(), want)
	}
}

func TestNotificationSettingsWithoutMailboxesIsEmptyArray(t *testing.T) {
	notifications := &fakeNotifications{previews: true}
	api := newAPI(t, newUser(), newNotificationHandler(notifications))

	body := decode[map[string]any](t, api.Get("/api/notifications/settings"))

	mailboxes, ok := body["mailboxes"].([]any)
	if !ok || len(mailboxes) != 0 {
		t.Errorf("mailboxes = %v, want an empty array", body["mailboxes"])
	}
}

func TestPatchNotificationSettingsReturnsUpdatedSettings(t *testing.T) {
	notifications := &fakeNotifications{previews: true}
	api := newAPI(t, newUser(), newNotificationHandler(notifications))

	rec := api.Patch("/api/notifications/settings", strings.NewReader(`{"showPreviews":false}`))

	body := decode[map[string]any](t, rec)

	if rec.Code != http.StatusOK || body["showPreviews"] != false || notifications.previews {
		t.Errorf("status %d body %s, want 200 with showPreviews false", rec.Code, rec.Body.String())
	}
}

func TestPutMailboxNotification(t *testing.T) {
	owned := uuid.New()

	tests := []struct {
		name       string
		mailboxID  string
		body       string
		wantStatus int
		wantSaved  bool
	}{
		{name: "own mailbox", mailboxID: owned.String(), body: `{"notify":false}`, wantStatus: http.StatusNoContent, wantSaved: true},
		{name: "someone else's mailbox", mailboxID: uuid.New().String(), body: `{"notify":false}`, wantStatus: http.StatusNotFound},
		{name: "not a uuid", mailboxID: "nope", body: `{"notify":false}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "missing notify", mailboxID: owned.String(), body: `{}`, wantStatus: http.StatusUnprocessableEntity},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notifications := &fakeNotifications{owned: owned, notify: map[uuid.UUID]bool{owned: true}}
			api := newAPI(t, newUser(), newNotificationHandler(notifications))

			rec := api.Put("/api/notifications/mailboxes/"+tt.mailboxID, strings.NewReader(tt.body))

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d; body %s", rec.Code, tt.wantStatus, rec.Body.String())
			}

			if saved := !notifications.notify[owned]; saved != tt.wantSaved {
				t.Errorf("mailbox muted = %v, want %v", saved, tt.wantSaved)
			}
		})
	}
}
