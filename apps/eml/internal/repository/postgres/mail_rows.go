package postgres

import (
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/snippet"
)

type addressJSON struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type addressList []addressJSON

func newAddressList(addresses []domain.Address) addressList {
	list := make(addressList, 0, len(addresses))

	for _, address := range addresses {
		list = append(list, addressJSON{Name: address.Name, Email: address.Email})
	}

	return list
}

func (l addressList) domain() []domain.Address {
	addresses := make([]domain.Address, 0, len(l))

	for _, address := range l {
		addresses = append(addresses, domain.Address{Name: address.Name, Email: address.Email})
	}

	return addresses
}

const messageColumns = `
    m.id,
    m.user_id,
    m.mailbox_id,
    m.thread_id,
    m.external_id,
    m.message_id_header,
    m.in_reply_to,
    m."references"   AS message_references,
    m.from_name,
    m.from_email,
    m."to"           AS recipients,
    m.cc,
    m.reply_to,
    m.subject,
    m.snippet,
    m.sent_at,
    m.received_at,
    m.is_read,
    m.is_starred,
    m.has_attachments,
    m.size_bytes
`

type messageRow struct {
	ID                uuid.UUID   `db:"id"`
	UserID            uuid.UUID   `db:"user_id"`
	MailboxID         uuid.UUID   `db:"mailbox_id"`
	ThreadID          uuid.UUID   `db:"thread_id"`
	ExternalID        string      `db:"external_id"`
	MessageIDHeader   *string     `db:"message_id_header"`
	InReplyTo         *string     `db:"in_reply_to"`
	MessageReferences []string    `db:"message_references"`
	FromName          *string     `db:"from_name"`
	FromEmail         string      `db:"from_email"`
	Recipients        addressList `db:"recipients"`
	Cc                addressList `db:"cc"`
	ReplyTo           addressList `db:"reply_to"`
	Subject           string      `db:"subject"`
	Snippet           string      `db:"snippet"`
	SentAt            *time.Time  `db:"sent_at"`
	ReceivedAt        time.Time   `db:"received_at"`
	IsRead            bool        `db:"is_read"`
	IsStarred         bool        `db:"is_starred"`
	HasAttachments    bool        `db:"has_attachments"`
	SizeBytes         int64       `db:"size_bytes"`
}

func (r messageRow) domain() domain.Message {
	preview, _ := snippet.Clean(r.Snippet)

	return domain.Message{
		ID:              r.ID,
		UserID:          r.UserID,
		MailboxID:       r.MailboxID,
		ThreadID:        r.ThreadID,
		ExternalID:      r.ExternalID,
		MessageIDHeader: r.MessageIDHeader,
		InReplyTo:       r.InReplyTo,
		References:      r.MessageReferences,
		FromName:        r.FromName,
		FromEmail:       r.FromEmail,
		To:              r.Recipients.domain(),
		Cc:              r.Cc.domain(),
		ReplyTo:         r.ReplyTo.domain(),
		Subject:         r.Subject,
		Snippet:         preview,
		SentAt:          r.SentAt,
		ReceivedAt:      r.ReceivedAt,
		IsRead:          r.IsRead,
		IsStarred:       r.IsStarred,
		HasAttachments:  r.HasAttachments,
		SizeBytes:       r.SizeBytes,
	}
}

type locationJSON struct {
	FolderExternalID string  `json:"folderExternalId"`
	Role             string  `json:"role"`
	UID              *string `json:"uid"`
}

type locationList []locationJSON

func (l locationList) domain() []domain.MessageLocation {
	locations := make([]domain.MessageLocation, 0, len(l))

	for _, location := range l {
		locations = append(locations, domain.MessageLocation{
			FolderExternalID: location.FolderExternalID,
			Role:             domain.FolderRole(location.Role),
			UID:              location.UID,
		})
	}

	return locations
}

type messageLocationRow struct {
	messageRow
	ThreadKey string       `db:"thread_key"`
	Locations locationList `db:"locations"`
}

func (r messageLocationRow) domain() domain.MessageWithLocations {
	return domain.MessageWithLocations{
		Message:   r.messageRow.domain(),
		ThreadKey: r.ThreadKey,
		Locations: r.Locations.domain(),
	}
}

type attachmentRow struct {
	ID         uuid.UUID `db:"id"`
	MessageID  uuid.UUID `db:"message_id"`
	ExternalID string    `db:"external_id"`
	Filename   string    `db:"filename"`
	MIMEType   string    `db:"mime_type"`
	SizeBytes  int64     `db:"size_bytes"`
	ContentID  *string   `db:"content_id"`
	IsInline   bool      `db:"is_inline"`
}

func (r attachmentRow) domain() domain.Attachment {
	return domain.Attachment(r)
}
