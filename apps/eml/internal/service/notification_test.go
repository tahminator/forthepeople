package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
)

type notificationFixture struct {
	service       *NotificationService
	notifications *fakeNotifications
	push          *fakePushDispatcher
	userID        uuid.UUID
	mailboxID     uuid.UUID
}

func newNotificationFixture(enabled bool, claim domain.NewMailClaim) *notificationFixture {
	f := &notificationFixture{
		notifications: &fakeNotifications{claim: claim, unread: 3},
		push:          &fakePushDispatcher{enabled: enabled},
		userID:        uuid.New(),
		mailboxID:     uuid.New(),
	}

	f.service = NewNotificationService(f.notifications, f.push)
	f.service.now = fixedClock

	return f
}

func freshMail(thread uuid.UUID, name, subject string, age time.Duration) domain.NewMail {
	mail := domain.NewMail{ThreadID: thread, FromEmail: "sender@example.com", Subject: subject, ReceivedAt: fixedNow.Add(-age)}

	if name != "" {
		mail.FromName = &name
	}

	return mail
}

func activeClaim(messages ...domain.NewMail) domain.NewMailClaim {
	return domain.NewMailClaim{Notify: true, ShowPreviews: true, MailboxEmail: "work@company.com", Messages: messages}
}

func TestMailboxSyncedSkips(t *testing.T) {
	thread := uuid.New()
	read := freshMail(thread, "Grace", "Hello", time.Minute)
	read.IsRead = true

	tests := []struct {
		name    string
		enabled bool
		claim   domain.NewMailClaim
		claims  int
	}{
		{name: "first sync", enabled: true, claim: domain.NewMailClaim{Baseline: true, Notify: true, Messages: []domain.NewMail{freshMail(thread, "Grace", "Hello", time.Minute)}}, claims: 1},
		{name: "old mail", enabled: true, claim: activeClaim(freshMail(thread, "Grace", "Hello", 2*time.Hour)), claims: 1},
		{name: "read mail", enabled: true, claim: activeClaim(read), claims: 1},
		{name: "muted mailbox", enabled: true, claim: domain.NewMailClaim{Notify: false, Messages: []domain.NewMail{freshMail(thread, "Grace", "Hello", time.Minute)}}, claims: 1},
		{name: "push disabled", enabled: false, claim: activeClaim(freshMail(thread, "Grace", "Hello", time.Minute)), claims: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newNotificationFixture(tt.enabled, tt.claim)

			f.service.MailboxSynced(t.Context(), f.userID, f.mailboxID)

			if len(f.push.sent) != 0 || f.notifications.claims != tt.claims {
				t.Errorf("sent %d, claims %d; want 0 sent and %d claims", len(f.push.sent), f.notifications.claims, tt.claims)
			}
		})
	}
}

func TestMailboxSyncedNotifiesPerThread(t *testing.T) {
	first, second := uuid.New(), uuid.New()
	claim := activeClaim(
		freshMail(second, "", "", time.Minute),
		freshMail(first, "Grace", "Lunch?", 2*time.Minute),
		freshMail(first, "Grace", "Lunch? Re: Re:", 10*time.Minute),
	)
	f := newNotificationFixture(true, claim)

	f.service.MailboxSynced(t.Context(), f.userID, f.mailboxID)

	if len(f.push.sent) != 2 {
		t.Fatalf("sent %d messages, want 2: %+v", len(f.push.sent), f.push.sent)
	}

	wantSecond := domain.PushMessage{Title: "sender@example.com", Body: "(no subject)", Tag: second.String(), URL: "/threads/" + second.String()}
	wantFirst := domain.PushMessage{Title: "Grace", Body: "Lunch?", Tag: first.String(), URL: "/threads/" + first.String()}

	for i, want := range []domain.PushMessage{wantSecond, wantFirst} {
		got := f.push.sent[i]

		if got.userID != f.userID || got.message.Badge == nil || *got.message.Badge != 3 {
			t.Errorf("message %d user %s badge %v, want %s and badge 3", i, got.userID, got.message.Badge, f.userID)
		}

		got.message.Badge = nil

		if got.message != want {
			t.Errorf("message %d = %+v, want %+v", i, got.message, want)
		}
	}
}

func TestMailboxSyncedSummaryThreshold(t *testing.T) {
	tests := []struct {
		name     string
		threads  int
		extra    int
		wantSent int
		wantBody string
	}{
		{name: "five threads stay separate", threads: 5, wantSent: 5},
		{name: "six threads become one summary", threads: 6, wantSent: 1, wantBody: "6 new messages in work@company.com"},
		{name: "summary counts messages", threads: 6, extra: 2, wantSent: 1, wantBody: "8 new messages in work@company.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var messages []domain.NewMail

			for i := range tt.threads {
				thread := uuid.New()
				messages = append(messages, freshMail(thread, "Grace", fmt.Sprintf("Subject %d", i), time.Duration(i+1)*time.Minute))

				if i < tt.extra {
					messages = append(messages, freshMail(thread, "Grace", "Follow up", time.Duration(i+1)*time.Second))
				}
			}

			f := newNotificationFixture(true, activeClaim(messages...))

			f.service.MailboxSynced(t.Context(), f.userID, f.mailboxID)

			if len(f.push.sent) != tt.wantSent {
				t.Fatalf("sent %d, want %d", len(f.push.sent), tt.wantSent)
			}

			if tt.wantBody == "" {
				return
			}

			got := f.push.sent[0].message
			id := f.mailboxID.String()

			if got.Title != "eml" || got.Body != tt.wantBody || got.Tag != "mailbox-"+id || got.URL != "/?mailbox="+id || got.Badge == nil || *got.Badge != 3 {
				t.Errorf("summary = %+v, want eml / %q / mailbox-%s / /?mailbox=%s with badge 3", got, tt.wantBody, id, id)
			}
		})
	}
}

func TestMailboxSyncedPreviewsOff(t *testing.T) {
	thread := uuid.New()
	claim := activeClaim(freshMail(thread, "Grace", "Secret plans", time.Minute))
	claim.ShowPreviews = false
	f := newNotificationFixture(true, claim)

	f.service.MailboxSynced(t.Context(), f.userID, f.mailboxID)

	if len(f.push.sent) != 1 {
		t.Fatalf("sent %d, want 1", len(f.push.sent))
	}

	got := f.push.sent[0].message

	if got.Title != "New message" || got.Body != "work@company.com" || got.Tag != thread.String() || got.URL != "/threads/"+thread.String() {
		t.Errorf("message = %+v, want hidden preview for the thread", got)
	}
}

func TestMailboxSyncedBadgeFailureStillSends(t *testing.T) {
	f := newNotificationFixture(true, activeClaim(freshMail(uuid.New(), "Grace", "Hi", time.Minute)))
	f.notifications.unreadErr = errors.New("db down")

	f.service.MailboxSynced(t.Context(), f.userID, f.mailboxID)

	if len(f.push.sent) != 1 || f.push.sent[0].message.Badge != nil {
		t.Errorf("sent %+v, want one message without a badge", f.push.sent)
	}
}

func TestMailboxSyncedClaimFailureSendsNothing(t *testing.T) {
	f := newNotificationFixture(true, domain.NewMailClaim{})
	f.notifications.claimErr = errors.New("db down")

	f.service.MailboxSynced(t.Context(), f.userID, f.mailboxID)

	if len(f.push.sent) != 0 {
		t.Errorf("sent %d, want 0", len(f.push.sent))
	}
}

func TestNotificationPayloadHasNoBodyText(t *testing.T) {
	subscriptions := &fakePushSubscriptions{subscriptions: []domain.PushSubscription{newPushSubscription("https://push.example.com/a")}, marked: map[uuid.UUID]time.Time{}}
	sender := &fakePushSender{errs: map[string]error{}}
	pushService := NewPushService(subscriptions, sender, PushConfig{Enabled: true}, nil, metrics.Noop{})
	thread := uuid.New()
	notifications := &fakeNotifications{claim: activeClaim(freshMail(thread, "Grace", "Lunch?", time.Minute)), unread: 0}
	service := NewNotificationService(notifications, pushService)
	service.now = fixedClock

	service.MailboxSynced(t.Context(), uuid.New(), uuid.New())

	if len(sender.sent) != 1 {
		t.Fatalf("sent %d, want 1", len(sender.sent))
	}

	var payload map[string]any

	if err := json.Unmarshal(sender.sent[0].payload, &payload); err != nil {
		t.Fatalf("decode payload: %v", err)
	}

	want := map[string]any{"title": "Grace", "body": "Lunch?", "tag": thread.String(), "url": "/threads/" + thread.String(), "badge": float64(0)}

	if len(payload) != len(want) {
		t.Fatalf("payload %v, want keys %v", payload, want)
	}

	for key, value := range want {
		if payload[key] != value {
			t.Errorf("payload[%q] = %v, want %v", key, payload[key], value)
		}
	}

	if strings.Contains(string(sender.sent[0].payload), "snippet") {
		t.Errorf("payload %s mentions a snippet", sender.sent[0].payload)
	}
}

func TestPushPayloadOmitsBadgeWhenUnset(t *testing.T) {
	f := newPushFixture(true, newPushSubscription("https://push.example.com/a"))

	if err := f.service.SendToUser(t.Context(), uuid.New(), domain.PushMessage{Title: "t", Body: "b", Tag: "x", URL: "/"}); err != nil {
		t.Fatalf("SendToUser: %v", err)
	}

	if strings.Contains(string(f.sender.sent[0].payload), "badge") {
		t.Errorf("payload %s includes a badge", f.sender.sent[0].payload)
	}
}

func TestNotificationSettingsWrites(t *testing.T) {
	f := newNotificationFixture(true, domain.NewMailClaim{})
	mailboxID := uuid.New()

	if err := f.service.SetShowPreviews(t.Context(), f.userID, false); err != nil || f.notifications.previews == nil || *f.notifications.previews {
		t.Errorf("SetShowPreviews err %v previews %v, want nil and false", err, f.notifications.previews)
	}

	if err := f.service.SetMailboxNotify(t.Context(), f.userID, mailboxID, false); err != nil || f.notifications.mailboxID != mailboxID || *f.notifications.mailboxFlag {
		t.Errorf("SetMailboxNotify err %v id %s flag %v, want nil, %s and false", err, f.notifications.mailboxID, f.notifications.mailboxFlag, mailboxID)
	}

	f.notifications.setErr = domain.ErrNotFound

	if err := f.service.SetMailboxNotify(t.Context(), f.userID, mailboxID, true); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("SetMailboxNotify err = %v, want ErrNotFound", err)
	}
}

var _ MailSyncListener = (*NotificationService)(nil)

var _ MailSyncListener = NoopMailSyncListener{}
