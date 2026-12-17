package users

import (
	"context"
	"time"
	"uuid"
)

type User struct {
	ID              uuid.UUID  `db:"id"`
	Email           string     `db:"email"`
	GoogleSub       *string    `db:"google_sub"`
	Name            *string    `db:"name"`
	IsAdmin         bool       `db:"is_admin"`
	TermsAcceptedAt *time.Time `db:"terms_accepted_at"`
	CreatedAt       time.Time  `db:"created_at"`
}

func (u User) AcceptedTermsSince(termsUpdatedAt time.Time) bool {
	return u.TermsAcceptedAt != nil && !u.TermsAcceptedAt.Before(termsUpdatedAt)
}

type Update struct {
	Email   string
	IsAdmin bool
}

type Store interface {
	FindByEmail(ctx context.Context, email string) (User, error)
	FindByID(ctx context.Context, id uuid.UUID) (User, error)
	Upsert(ctx context.Context, email string) (User, error)
	SetGoogleSub(ctx context.Context, id uuid.UUID, googleSub string, name *string) error
	Count(ctx context.Context) (int, error)
	CountAdmins(ctx context.Context) (int, error)
	AcceptTerms(ctx context.Context, id uuid.UUID) (User, error)
}

type AllowList interface {
	Store
	List(ctx context.Context, limit, offset int) ([]User, int, error)
	Create(ctx context.Context, email string, isAdmin bool) (User, error)
	Update(ctx context.Context, id uuid.UUID, input Update) (User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
