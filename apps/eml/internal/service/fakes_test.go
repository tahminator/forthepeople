package service

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/identity"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
)

var fixedNow = time.Date(2026, time.March, 14, 9, 30, 0, 0, time.UTC)

func fixedClock() time.Time {
	return fixedNow
}

type fakeUsers struct {
	repository.UserRepository
	findByEmail  func(ctx context.Context, email string) (domain.User, error)
	findByID     func(ctx context.Context, id uuid.UUID) (domain.User, error)
	setGoogleSub func(ctx context.Context, id uuid.UUID, googleSub string, name *string) error
}

func (f *fakeUsers) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	return f.findByEmail(ctx, email)
}

func (f *fakeUsers) FindByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return f.findByID(ctx, id)
}

func (f *fakeUsers) SetGoogleSub(ctx context.Context, id uuid.UUID, googleSub string, name *string) error {
	return f.setGoogleSub(ctx, id, googleSub, name)
}

type fakeSessions struct {
	repository.SessionRepository
	create               func(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error
	findValidByTokenHash func(ctx context.Context, tokenHash []byte) (domain.Session, error)
	delete               func(ctx context.Context, tokenHash []byte) error
	deleteExpired        func(ctx context.Context) error
}

func (f *fakeSessions) Create(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error {
	return f.create(ctx, userID, tokenHash, expiresAt)
}

func (f *fakeSessions) FindValidByTokenHash(ctx context.Context, tokenHash []byte) (domain.Session, error) {
	return f.findValidByTokenHash(ctx, tokenHash)
}

func (f *fakeSessions) Delete(ctx context.Context, tokenHash []byte) error {
	return f.delete(ctx, tokenHash)
}

func (f *fakeSessions) DeleteExpired(ctx context.Context) error {
	return f.deleteExpired(ctx)
}

type fakeIdentity struct {
	identity.IdentityProvider
	authCodeURL func(state, nonce, verifier string) string
	exchange    func(ctx context.Context, code, verifier, nonce string) (identity.Claims, error)
}

func (f *fakeIdentity) AuthCodeURL(state, nonce, verifier string) string {
	return f.authCodeURL(state, nonce, verifier)
}

func (f *fakeIdentity) Exchange(ctx context.Context, code, verifier, nonce string) (identity.Claims, error) {
	return f.exchange(ctx, code, verifier, nonce)
}

type loginRecorder struct {
	metrics.Noop
	outcomes []metrics.LoginOutcome
}

func (r *loginRecorder) LoginAttempted(outcome metrics.LoginOutcome) {
	r.outcomes = append(r.outcomes, outcome)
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
	message domain.PushMessage
}

type fakePushDispatcher struct {
	enabled bool
	sent    []sentMessage
	err     error
}

func (f *fakePushDispatcher) Enabled() bool {
	return f.enabled
}

func (f *fakePushDispatcher) SendToUser(_ context.Context, userID uuid.UUID, message domain.PushMessage) error {
	f.sent = append(f.sent, sentMessage{userID: userID, message: message})

	return f.err
}
