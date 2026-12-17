package handler

import (
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

type CalStatus struct {
	Available   bool       `json:"available" doc:"Whether this server is set up with a cal server; the feature is hidden when false"`
	Connected   bool       `json:"connected" doc:"Whether the user connected eml to cal"`
	CalURL      string     `json:"calUrl" doc:"cal's base URL, whose origin sends the embed's messages; empty when not available"`
	ConnectedAt *time.Time `json:"connectedAt" doc:"When the user connected eml to cal, null when not connected"`
}

func newCalStatus(status domain.CalStatus) CalStatus {
	return CalStatus{
		Available:   status.Available,
		Connected:   status.ConnectedAt != nil,
		CalURL:      status.URL,
		ConnectedAt: status.ConnectedAt,
	}
}

type CalStatusOutput struct {
	Body CalStatus
}

type CreateCalEmbedBody struct {
	ICalUID   string    `json:"icalUid" minLength:"1" maxLength:"1024" doc:"The invite's UID"`
	Start     time.Time `json:"start" doc:"The invite's start, which picks the instance of a recurring event"`
	MailboxID uuid.UUID `json:"mailboxId" doc:"The mailbox that received the invite"`
}

type CreateCalEmbedInput struct {
	Body CreateCalEmbedBody
}

type CalEmbed struct {
	URL       string    `json:"url" doc:"cal's embed page with a short-lived token in the fragment"`
	ExpiresAt time.Time `json:"expiresAt" doc:"When the token in the URL expires"`
}

type CalEmbedOutput struct {
	Body CalEmbed
}
