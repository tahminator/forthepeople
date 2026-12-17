package handler

import (
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/httpkit"
)

type Address struct {
	Name  string `json:"name" doc:"Display name, empty when the message had none"`
	Email string `json:"email" format:"email"`
}

func newAddress(address domain.Address) Address {
	return Address{Name: address.Name, Email: address.Email}
}

func newAddresses(addresses []domain.Address) []Address {
	return httpkit.MapItems(addresses, newAddress)
}

func (a Address) domain() domain.Address {
	return domain.Address{Name: a.Name, Email: a.Email}
}

func domainAddresses(addresses []Address) []domain.Address {
	return httpkit.MapItems(addresses, Address.domain)
}

type ThreadSummary struct {
	ID             uuid.UUID `json:"id"`
	MailboxID      uuid.UUID `json:"mailboxId"`
	LatestID       uuid.UUID `json:"latestMessageId"`
	From           Address   `json:"from" doc:"Sender of the newest message"`
	Participants   []Address `json:"participants" nullable:"false" doc:"Distinct senders in the thread, oldest first"`
	To             []Address `json:"to" nullable:"false" doc:"Recipients of the newest message, for Sent"`
	Subject        string    `json:"subject"`
	Snippet        string    `json:"snippet"`
	ReceivedAt     time.Time `json:"receivedAt"`
	MessageCount   int       `json:"messageCount"`
	UnreadCount    int       `json:"unreadCount"`
	IsStarred      bool      `json:"isStarred"`
	HasAttachments bool      `json:"hasAttachments"`
}

func newThreadSummary(summary domain.ThreadSummary) ThreadSummary {
	return ThreadSummary{
		ID:             summary.ThreadID,
		MailboxID:      summary.MailboxID,
		LatestID:       summary.Latest.ID,
		From:           Address{Name: deref(summary.Latest.FromName), Email: summary.Latest.FromEmail},
		Participants:   newAddresses(summary.Participants),
		To:             newAddresses(summary.Latest.To),
		Subject:        summary.Latest.Subject,
		Snippet:        summary.Latest.Snippet,
		ReceivedAt:     summary.Latest.ReceivedAt,
		MessageCount:   summary.MessageCount,
		UnreadCount:    summary.UnreadCount,
		IsStarred:      summary.IsStarred,
		HasAttachments: summary.HasAttachments,
	}
}

type CursorPage[T any] struct {
	Items      []T     `json:"items" nullable:"false"`
	NextCursor *string `json:"nextCursor" doc:"Pass as cursor to get the next page; null on the last page"`
}

type CursorPageOutput[T any] struct {
	Body CursorPage[T]
}

type ListThreadsInput struct {
	Mailbox     string `query:"mailbox" default:"all" doc:"A mailbox ID, or all for every mailbox"`
	Folder      string `query:"folder" default:"inbox" enum:"inbox,sent,archive,trash,spam,starred" doc:"Which folder to list"`
	Q           string `query:"q" maxLength:"500" doc:"Search text; supports from:, to:, cc:, subject:, contains:, filename:, is:unread, is:read, is:starred, is:important, has:, in:<folder>, before:YYYY-MM-DD, after:YYYY-MM-DD, newer_than:, older_than:, larger:, smaller: and - negation"`
	Unread      bool   `query:"unread" doc:"Only threads with unread mail"`
	Starred     bool   `query:"starred" doc:"Only starred threads"`
	Important   bool   `query:"important" doc:"Only important threads"`
	Attachments bool   `query:"attachments" doc:"Only threads with attachments"`
	Cursor      string `query:"cursor" maxLength:"200"`
}

type ThreadPathInput struct {
	ThreadID string `path:"threadId" format:"uuid"`
}

type Attachment struct {
	ID        uuid.UUID `json:"id"`
	Filename  string    `json:"filename"`
	MIMEType  string    `json:"mimeType"`
	SizeBytes int64     `json:"sizeBytes"`
	IsInline  bool      `json:"isInline"`
}

func newAttachment(attachment domain.Attachment) Attachment {
	return Attachment{
		ID:        attachment.ID,
		Filename:  attachment.Filename,
		MIMEType:  attachment.MIMEType,
		SizeBytes: attachment.SizeBytes,
		IsInline:  attachment.IsInline,
	}
}

type Message struct {
	ID          uuid.UUID    `json:"id"`
	From        Address      `json:"from"`
	To          []Address    `json:"to" nullable:"false"`
	Cc          []Address    `json:"cc" nullable:"false"`
	ReplyTo     []Address    `json:"replyTo" nullable:"false"`
	Subject     string       `json:"subject"`
	Snippet     string       `json:"snippet"`
	SentAt      *time.Time   `json:"sentAt"`
	ReceivedAt  time.Time    `json:"receivedAt"`
	IsRead      bool         `json:"isRead"`
	IsStarred   bool         `json:"isStarred"`
	Attachments []Attachment `json:"attachments" nullable:"false"`
}

func newMessage(message domain.ThreadMessage) Message {
	return Message{
		ID:          message.ID,
		From:        Address{Name: deref(message.FromName), Email: message.FromEmail},
		To:          newAddresses(message.To),
		Cc:          newAddresses(message.Cc),
		ReplyTo:     newAddresses(message.ReplyTo),
		Subject:     message.Subject,
		Snippet:     message.Snippet,
		SentAt:      message.SentAt,
		ReceivedAt:  message.ReceivedAt,
		IsRead:      message.IsRead,
		IsStarred:   message.IsStarred,
		Attachments: httpkit.MapItems(message.Attachments, newAttachment),
	}
}

type Thread struct {
	ID        uuid.UUID `json:"id"`
	MailboxID uuid.UUID `json:"mailboxId"`
	Subject   string    `json:"subject"`
	IsStarred bool      `json:"isStarred"`
	Messages  []Message `json:"messages" nullable:"false" doc:"Oldest first"`
}

func newThread(thread domain.ThreadDetail) Thread {
	return Thread{
		ID:        thread.ID,
		MailboxID: thread.MailboxID,
		Subject:   thread.Subject,
		IsStarred: thread.IsStarred,
		Messages:  httpkit.MapItems(thread.Messages, newMessage),
	}
}

type ThreadOutput struct {
	Body Thread
}

type UpdateThreadBody struct {
	Read    *bool `json:"read,omitempty" required:"false"`
	Starred *bool `json:"starred,omitempty" required:"false"`
}

type UpdateThreadInput struct {
	ThreadPathInput
	Body UpdateThreadBody
}

type MoveThreadBody struct {
	To string `json:"to" enum:"inbox,archive,trash,spam"`
}

type MoveThreadInput struct {
	ThreadPathInput
	Body MoveThreadBody
}

type MessagePathInput struct {
	MessageID string `path:"messageId" format:"uuid"`
}

type MessageBodyInput struct {
	MessagePathInput
	Images bool `query:"images" doc:"Rewrite remote images through the image proxy so they load"`
}

type CalendarAttendee struct {
	Name     string `json:"name" doc:"Display name, empty when the invite had none"`
	Email    string `json:"email"`
	Status   string `json:"status" enum:"accepted,declined,tentative,needs-action"`
	Optional bool   `json:"optional"`
}

func newCalendarAttendee(attendee domain.CalendarAttendee) CalendarAttendee {
	return CalendarAttendee{
		Name:     attendee.Name,
		Email:    attendee.Email,
		Status:   string(attendee.Status),
		Optional: attendee.Optional,
	}
}

type CalendarEvent struct {
	UID           string             `json:"uid"`
	Method        string             `json:"method" doc:"iTIP method of the invite, such as REQUEST or CANCEL; empty when missing"`
	Status        string             `json:"status" doc:"Event status, such as CONFIRMED or CANCELLED; empty when missing"`
	Summary       string             `json:"summary"`
	Description   string             `json:"description" doc:"Untrusted plain text"`
	Location      string             `json:"location" doc:"Untrusted plain text"`
	ConferenceURL string             `json:"conferenceUrl" doc:"Validated http or https meeting link, empty when there is none"`
	Start         time.Time          `json:"start" doc:"For all-day events, midnight UTC of the first day"`
	End           time.Time          `json:"end" doc:"Exclusive; for all-day events, midnight UTC of the day after the last"`
	AllDay        bool               `json:"allDay"`
	Timezone      string             `json:"timezone" doc:"IANA zone the event was scheduled in, UTC for UTC times, empty when floating or all-day"`
	IsRecurring   bool               `json:"isRecurring"`
	Recurrence    string             `json:"recurrence" doc:"Human-readable repeat rule, empty when the event does not repeat"`
	Organizer     *Address           `json:"organizer,omitempty" doc:"Omitted when the invite names no organizer"`
	Attendees     []CalendarAttendee `json:"attendees" nullable:"false"`
}

func newCalendarEvent(event *domain.CalendarEvent) *CalendarEvent {
	if event == nil {
		return nil
	}

	var organizer *Address

	if event.Organizer != nil {
		address := newAddress(*event.Organizer)
		organizer = &address
	}

	return &CalendarEvent{
		UID:           event.UID,
		Method:        event.Method,
		Status:        event.Status,
		Summary:       event.Summary,
		Description:   event.Description,
		Location:      event.Location,
		ConferenceURL: event.ConferenceURL,
		Start:         event.Start,
		End:           event.End,
		AllDay:        event.AllDay,
		Timezone:      event.Timezone,
		IsRecurring:   event.IsRecurring,
		Recurrence:    event.Recurrence,
		Organizer:     organizer,
		Attendees:     httpkit.MapItems(event.Attendees, newCalendarAttendee),
	}
}

type MessageBody struct {
	HTML            *string            `json:"html" doc:"Sanitized HTML for the sandboxed frame, null for plain-text mail"`
	Text            *string            `json:"text"`
	HasRemoteImages bool               `json:"hasRemoteImages" doc:"The HTML references remote images that are blocked"`
	ImagesAllowed   bool               `json:"imagesAllowed" doc:"Remote images were loaded, by request or because the sender is trusted"`
	Attachments     []Attachment       `json:"attachments" nullable:"false"`
	CalendarEvent   *CalendarEvent     `json:"calendarEvent,omitempty" doc:"The calendar invite carried by the message, omitted when there is none"`
	Unsubscribe     *UnsubscribeOption `json:"unsubscribe,omitempty" doc:"How to unsubscribe from the list that sent the message, omitted when the sender offers no way"`
}

func newMessageBody(body domain.MessageBody) MessageBody {
	return MessageBody{
		HTML:            body.HTML,
		Text:            body.Text,
		HasRemoteImages: body.HasRemoteImages,
		ImagesAllowed:   body.ImagesAllowed,
		Attachments:     httpkit.MapItems(body.Attachments, newAttachment),
		CalendarEvent:   newCalendarEvent(body.CalendarEvent),
		Unsubscribe:     newUnsubscribeOption(body.Unsubscribe),
	}
}

type MessageBodyOutput struct {
	Body MessageBody
}

type AllowImagesBody struct {
	Email string `json:"email" minLength:"3" maxLength:"320"`
}

type AllowImagesInput struct {
	Body AllowImagesBody
}

type SyncInput struct {
	Mailbox string `query:"mailbox" default:"all" doc:"A mailbox ID, or all"`
}

type MailboxSync struct {
	MailboxID         uuid.UUID `json:"mailboxId"`
	Outcome           string    `json:"outcome" enum:"synced,throttled,needs_reauth,failed"`
	RetryAfterSeconds int       `json:"retryAfterSeconds" doc:"Seconds until this mailbox can sync again when throttled"`
}

type SyncResult struct {
	Mailboxes []MailboxSync `json:"mailboxes" nullable:"false"`
}

type SyncOutput struct {
	Body SyncResult
}

type UnreadCount struct {
	MailboxID uuid.UUID `json:"mailboxId"`
	Threads   int       `json:"threads"`
}

type UnreadCounts struct {
	Total     int           `json:"total"`
	Mailboxes []UnreadCount `json:"mailboxes" nullable:"false"`
}

type UnreadCountsOutput struct {
	Body UnreadCounts
}
