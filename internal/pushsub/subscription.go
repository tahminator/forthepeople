package pushsub

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/push"
)

type Subscription struct {
	ID            uuid.UUID  `db:"id"`
	UserID        uuid.UUID  `db:"user_id"`
	Endpoint      string     `db:"endpoint"`
	P256DH        string     `db:"p256dh"`
	Auth          string     `db:"auth"`
	CreatedAt     time.Time  `db:"created_at"`
	LastSuccessAt *time.Time `db:"last_success_at"`
}

func (s Subscription) Target() push.Target {
	return push.Target{Endpoint: s.Endpoint, P256DH: s.P256DH, Auth: s.Auth}
}

type Message struct {
	Title string
	Body  string
	Tag   string
	URL   string
	Badge *int
}

type Store interface {
	Upsert(ctx context.Context, userID uuid.UUID, subscription Subscription) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]Subscription, error)
	Delete(ctx context.Context, userID uuid.UUID, endpoint string) error
	DeleteByEndpoint(ctx context.Context, endpoint string) error
	MarkSuccess(ctx context.Context, id uuid.UUID, at time.Time) error
}
