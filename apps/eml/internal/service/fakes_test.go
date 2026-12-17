package service

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/internal/pushsub"
	"github.com/tahminator/forthepeople/internal/ratelimit"
)

var fixedNow = time.Date(2026, time.March, 14, 9, 30, 0, 0, time.UTC)

func fixedClock() time.Time {
	return fixedNow
}

type fakeNotifications struct {
	repository.NotificationRepository
	claim       domain.NewMailClaim
	claimErr    error
	claims      int
	unread      int
	unreadErr   error
	settings    domain.NotificationSettings
	previews    *bool
	mailboxID   uuid.UUID
	mailboxFlag *bool
	setErr      error
}

func (f *fakeNotifications) Settings(context.Context, uuid.UUID) (domain.NotificationSettings, error) {
	return f.settings, nil
}

func (f *fakeNotifications) SetShowPreviews(_ context.Context, _ uuid.UUID, showPreviews bool) error {
	f.previews = &showPreviews

	return f.setErr
}

func (f *fakeNotifications) SetMailboxNotify(_ context.Context, _, mailboxID uuid.UUID, notify bool) error {
	f.mailboxID = mailboxID
	f.mailboxFlag = &notify

	return f.setErr
}

func (f *fakeNotifications) ClaimNewMail(context.Context, uuid.UUID, uuid.UUID) (domain.NewMailClaim, error) {
	f.claims++

	return f.claim, f.claimErr
}

func (f *fakeNotifications) UnreadInboxThreads(context.Context, uuid.UUID) (int, error) {
	return f.unread, f.unreadErr
}

type sentMessage struct {
	userID  uuid.UUID
	message pushsub.Message
}

type fakePushDispatcher struct {
	enabled bool
	sent    []sentMessage
	err     error
}

func (f *fakePushDispatcher) Enabled() bool {
	return f.enabled
}

func (f *fakePushDispatcher) SendToUser(_ context.Context, userID uuid.UUID, message pushsub.Message) error {
	f.sent = append(f.sent, sentMessage{userID: userID, message: message})

	return f.err
}

type fakeRateLimits struct {
	ratelimit.Store
	hit      ratelimit.Hit
	err      error
	hits     []string
	released []string
}

func (f *fakeRateLimits) Hit(_ context.Context, scope ratelimit.Scope, key string, _ time.Duration) (ratelimit.Hit, error) {
	f.hits = append(f.hits, string(scope)+":"+key)

	return f.hit, f.err
}

func (f *fakeRateLimits) Release(_ context.Context, scope ratelimit.Scope, key string) error {
	f.released = append(f.released, string(scope)+":"+key)

	return nil
}

func (f *fakeRateLimits) DeleteExpired(context.Context) error {
	return nil
}
