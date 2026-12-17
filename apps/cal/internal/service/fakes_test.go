package service

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/pushsub"
	"github.com/tahminator/forthepeople/internal/users"
)

var fixedNow = time.Date(2026, time.March, 14, 9, 30, 0, 0, time.UTC)

func fixedClock() time.Time {
	return fixedNow
}

type fakeUsers struct {
	users.AllowList
	findByEmail  func(ctx context.Context, email string) (users.User, error)
	findByID     func(ctx context.Context, id uuid.UUID) (users.User, error)
	setGoogleSub func(ctx context.Context, id uuid.UUID, googleSub string, name *string) error
}

func (f *fakeUsers) FindByEmail(ctx context.Context, email string) (users.User, error) {
	return f.findByEmail(ctx, email)
}

func (f *fakeUsers) FindByID(ctx context.Context, id uuid.UUID) (users.User, error) {
	return f.findByID(ctx, id)
}

func (f *fakeUsers) SetGoogleSub(ctx context.Context, id uuid.UUID, googleSub string, name *string) error {
	return f.setGoogleSub(ctx, id, googleSub, name)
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
