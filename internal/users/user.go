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

type Store interface {
	FindByEmail(ctx context.Context, email string) (User, error)
	FindByID(ctx context.Context, id uuid.UUID) (User, error)
	Upsert(ctx context.Context, email string) (User, error)
	SetGoogleSub(ctx context.Context, id uuid.UUID, googleSub string, name *string) error
	SetAdmin(ctx context.Context, id uuid.UUID, isAdmin bool) error
	Count(ctx context.Context) (int, error)
	CountAdmins(ctx context.Context) (int, error)
	AcceptTerms(ctx context.Context, id uuid.UUID) (User, error)
}

type Accounts interface {
	Store
	Delete(ctx context.Context, id uuid.UUID) error
}
