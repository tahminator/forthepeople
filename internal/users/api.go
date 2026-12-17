package users

import (
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/httpkit"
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

type AllowedUser struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email" format:"email"`
	Name          *string   `json:"name" doc:"Google profile name, null until the user signs in"`
	IsAdmin       bool      `json:"isAdmin"`
	SignedIn      bool      `json:"signedIn" doc:"Whether the user has signed in with Google; the email can only change before then"`
	TermsAccepted bool      `json:"termsAccepted"`
	CreatedAt     time.Time `json:"createdAt"`
}

func newAllowedUser(u User, termsUpdatedAt time.Time) AllowedUser {
	return AllowedUser{
		ID:            u.ID,
		Email:         u.Email,
		Name:          u.Name,
		IsAdmin:       u.IsAdmin,
		SignedIn:      u.GoogleSub != nil,
		TermsAccepted: u.AcceptedTermsSince(termsUpdatedAt),
		CreatedAt:     u.CreatedAt,
	}
}

type AllowedUserBody struct {
	Email   string `json:"email" format:"email" maxLength:"320"`
	IsAdmin bool   `json:"isAdmin"`
}

type ListAllowedUsersInput struct {
	httpkit.PageParams
}

type CreateAllowedUserInput struct {
	Body AllowedUserBody
}

type AllowedUserPathInput struct {
	UserID string `path:"userId" format:"uuid"`
}

type UpdateAllowedUserInput struct {
	AllowedUserPathInput
	Body AllowedUserBody
}

type AllowedUserOutput struct {
	Body AllowedUser
}

type MeOutput struct {
	Body user
}
