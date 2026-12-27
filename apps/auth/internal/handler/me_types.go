package handler

import (
	"net/http"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
)

type AppAccess struct {
	App     string `json:"app" doc:"The app's name, such as cal"`
	URL     string `json:"url" format:"uri"`
	IsAdmin bool   `json:"isAdmin" doc:"Whether this person is an admin in the app"`
}

type Me struct {
	ID      uuid.UUID   `json:"id"`
	Email   string      `json:"email" format:"email"`
	Name    *string     `json:"name"`
	IsAdmin bool        `json:"isAdmin" doc:"Global admin: manages everyone's access to every app"`
	Apps    []AppAccess `json:"apps" nullable:"false" doc:"Apps this person can sign in to"`
	Manages []string    `json:"manages" nullable:"false" doc:"Apps whose access this person can manage"`
}

type MeOutput struct {
	Body Me
}

type SessionCookieInput struct {
	Session string `cookie:"auth_session"`
}

type ClearedCookieOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
}

type DeleteAccountBody struct {
	Confirmation string `json:"confirmation" maxLength:"100" doc:"Must be the exact phrase \"I want to delete my account\""`
}

type DeleteAccountInput struct {
	Body DeleteAccountBody
}

func newMe(member domain.Member, clients domain.Clients, manages []string) Me {
	apps := []AppAccess{}
	for _, client := range clients {
		if _, ok := member.AccessTo(client.ID); ok {
			apps = append(apps, AppAccess{App: client.ID, URL: client.URL, IsAdmin: member.AdminOf(client.ID)})
		}
	}

	if manages == nil {
		manages = []string{}
	}

	return Me{
		ID:      member.ID,
		Email:   member.Email,
		Name:    member.Name,
		IsAdmin: member.IsAdmin,
		Apps:    apps,
		Manages: manages,
	}
}
