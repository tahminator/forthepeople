package users

import (
	"time"
	"uuid"
)

type user struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email" format:"email"`
	Name          *string   `json:"name"`
	IsAdmin       bool      `json:"isAdmin"`
	TermsAccepted bool      `json:"termsAccepted" doc:"Whether the user has accepted the current terms; every other endpoint answers 403 until they do"`
}

func newUser(u User, termsUpdatedAt time.Time) user {
	return user{
		ID:            u.ID,
		Email:         u.Email,
		Name:          u.Name,
		IsAdmin:       u.IsAdmin,
		TermsAccepted: u.AcceptedTermsSince(termsUpdatedAt),
	}
}

type MeOutput struct {
	Body user
}
