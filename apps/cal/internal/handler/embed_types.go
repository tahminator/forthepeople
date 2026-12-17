package handler

import (
	"time"

	"github.com/tahminator/forthepeople/apps/cal/internal/service"
)

type MintEmbedBody struct {
	ICalUID      string     `json:"icalUid" minLength:"1" maxLength:"500"`
	AccountEmail string     `json:"accountEmail,omitempty" maxLength:"320" required:"false"`
	Start        *time.Time `json:"start,omitempty" required:"false"`
	Origin       string     `json:"origin" minLength:"1" maxLength:"255"`
}

type MintEmbedInput struct {
	Authorization string `header:"Authorization" doc:"Bearer OAuth access token with cal:embed scope"`
	Body          MintEmbedBody
}

type MintEmbedResponse struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type MintEmbedOutput struct {
	Body MintEmbedResponse
}

type CalendarSummary struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type EmbedEvent struct {
	Event        Event           `json:"event"`
	Calendar     CalendarSummary `json:"calendar"`
	AccountEmail string          `json:"accountEmail"`
	CanRespond   bool            `json:"canRespond"`
	AppURL       string          `json:"appUrl"`
	ParentOrigin string          `json:"parentOrigin"`
}

type EmbedEventOutput struct {
	Body EmbedEvent
}

type EmbedTokenInput struct {
	Authorization string `header:"Authorization" doc:"Bearer embed token"`
}

type EmbedRSVPBody struct {
	Status  string `json:"status" enum:"accepted,tentative,declined"`
	Comment string `json:"comment,omitempty" maxLength:"1000" doc:"Optional note sent to the organizer with the response"`
}

type EmbedRSVPInput struct {
	Authorization string `header:"Authorization" doc:"Bearer embed token"`
	Body          EmbedRSVPBody
}

func newEmbedEvent(view service.EmbedEventView) EmbedEvent {
	return EmbedEvent{
		Event: newEvent(view.Event),
		Calendar: CalendarSummary{
			Name:  view.Calendar.Name,
			Color: view.Calendar.Color,
		},
		AccountEmail: view.AccountEmail,
		CanRespond:   view.CanRespond,
		AppURL:       view.AppURL,
		ParentOrigin: view.ParentOrigin,
	}
}
