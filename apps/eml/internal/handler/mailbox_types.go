package handler

import (
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/secret"
)

type ServerSettings struct {
	Host     string `json:"host" minLength:"1" maxLength:"253" doc:"Server host name"`
	Port     int    `json:"port" minimum:"1" maximum:"65535"`
	Security string `json:"security" enum:"tls,starttls" doc:"Implicit TLS or STARTTLS; plain-text connections are refused"`
}

func newServerSettings(host *string, port *int, security *domain.ConnectionSecurity) *ServerSettings {
	if host == nil || port == nil || security == nil {
		return nil
	}

	return &ServerSettings{Host: *host, Port: *port, Security: string(*security)}
}

func (s ServerSettings) domain() domain.ServerSettings {
	return domain.ServerSettings{Host: s.Host, Port: s.Port, Security: domain.ConnectionSecurity(s.Security)}
}

type Mailbox struct {
	ID           uuid.UUID       `json:"id"`
	Kind         string          `json:"kind" enum:"google,imap" doc:"google for Gmail and Workspace, imap for any other mailbox"`
	Email        string          `json:"email"`
	DisplayName  *string         `json:"displayName" doc:"Name shown in eml instead of the address"`
	SenderName   *string         `json:"senderName" doc:"Name recipients see in From"`
	Color        string          `json:"color" enum:"blue,gray,indigo,teal,pink"`
	Position     int             `json:"position"`
	Status       string          `json:"status" enum:"active,needs_reauth,error"`
	IsDefault    bool            `json:"isDefault"`
	HostedDomain *string         `json:"hostedDomain" doc:"Google Workspace domain, null for personal Gmail and custom domains"`
	Username     *string         `json:"username" doc:"IMAP and SMTP username, null for Google"`
	IMAP         *ServerSettings `json:"imap" doc:"Null for Google"`
	SMTP         *ServerSettings `json:"smtp" doc:"Null for Google"`
	LastError    *string         `json:"lastError"`
	CreatedAt    time.Time       `json:"createdAt"`
}

func newMailbox(mailbox domain.Mailbox) Mailbox {
	return Mailbox{
		ID:           mailbox.ID,
		Kind:         string(mailbox.Kind),
		Email:        mailbox.Email,
		DisplayName:  mailbox.DisplayName,
		SenderName:   mailbox.SenderName,
		Color:        string(mailbox.Color),
		Position:     mailbox.Position,
		Status:       string(mailbox.Status),
		IsDefault:    mailbox.IsDefault,
		HostedDomain: mailbox.GoogleHostedDomain,
		Username:     mailbox.Username,
		IMAP:         newServerSettings(mailbox.IMAPHost, mailbox.IMAPPort, mailbox.IMAPSecurity),
		SMTP:         newServerSettings(mailbox.SMTPHost, mailbox.SMTPPort, mailbox.SMTPSecurity),
		LastError:    mailbox.LastError,
		CreatedAt:    mailbox.CreatedAt,
	}
}

type MailboxList struct {
	Items []Mailbox `json:"items" nullable:"false"`
	Limit int       `json:"limit" doc:"How many mailboxes a user can connect at once"`
}

type MailboxListOutput struct {
	Body MailboxList
}

type MailboxOutput struct {
	Body Mailbox
}

type MailboxPathInput struct {
	MailboxID string `path:"mailboxId" format:"uuid"`
}

type DiscoverMailboxBody struct {
	Email string `json:"email" minLength:"3" maxLength:"320"`
}

type DiscoverMailboxInput struct {
	Body DiscoverMailboxBody
}

type MailboxDiscovery struct {
	Provider     string          `json:"provider" enum:"google,imap" doc:"google when the address should be added with Continue with Google"`
	ProviderName *string         `json:"providerName" doc:"Mail provider's name when discovery knew it"`
	Username     string          `json:"username"`
	IMAP         *ServerSettings `json:"imap" doc:"Suggested IMAP server, null for Google"`
	SMTP         *ServerSettings `json:"smtp" doc:"Suggested SMTP server, null for Google"`
	Source       string          `json:"source" enum:"mx,autoconfig,ispdb,srv,guess" doc:"Where the suggestion came from; guess means nothing was found"`
}

func newMailboxDiscovery(result domain.MailboxDiscovery) MailboxDiscovery {
	discovery := MailboxDiscovery{
		Provider:     string(domain.MailboxKindIMAP),
		ProviderName: result.ProviderName,
		Username:     result.Username,
		Source:       string(result.Source),
	}

	if result.Google {
		discovery.Provider = string(domain.MailboxKindGoogle)

		return discovery
	}

	discovery.IMAP = &ServerSettings{Host: result.IMAP.Host, Port: result.IMAP.Port, Security: string(result.IMAP.Security)}
	discovery.SMTP = &ServerSettings{Host: result.SMTP.Host, Port: result.SMTP.Port, Security: string(result.SMTP.Security)}

	return discovery
}

type MailboxDiscoveryOutput struct {
	Body MailboxDiscovery
}

type AddIMAPMailboxBody struct {
	Email    string         `json:"email" minLength:"3" maxLength:"320"`
	Username string         `json:"username,omitempty" maxLength:"320" required:"false" doc:"Defaults to the email address"`
	Password secret.String  `json:"password" doc:"Password or app password"`
	IMAP     ServerSettings `json:"imap"`
	SMTP     ServerSettings `json:"smtp"`
}

type AddIMAPMailboxInput struct {
	Body AddIMAPMailboxBody
}

type UpdateMailboxBody struct {
	DisplayName *string `json:"displayName,omitempty" maxLength:"80" required:"false" doc:"Empty clears it"`
	SenderName  *string `json:"senderName,omitempty" maxLength:"80" required:"false" doc:"Empty clears it"`
	Color       *string `json:"color,omitempty" enum:"blue,gray,indigo,teal,pink" required:"false"`
	Position    *int    `json:"position,omitempty" minimum:"0" maximum:"1000" required:"false"`
	IsDefault   *bool   `json:"isDefault,omitempty" required:"false" doc:"true makes this the default mailbox; false is ignored"`
}

type UpdateMailboxInput struct {
	MailboxPathInput
	Body UpdateMailboxBody
}

type MailboxPasswordBody struct {
	Password secret.String `json:"password"`
}

type UpdateMailboxPasswordInput struct {
	MailboxPathInput
	Body MailboxPasswordBody
}

type ReorderMailboxesBody struct {
	MailboxIDs []uuid.UUID `json:"mailboxIds" nullable:"false" minItems:"1" maxItems:"100"`
}

type ReorderMailboxesInput struct {
	Body ReorderMailboxesBody
}
