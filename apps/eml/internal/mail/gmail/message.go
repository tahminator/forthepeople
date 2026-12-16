package gmail

import (
	"context"
	"html"
	stdmime "mime"
	netmail "net/mail"
	"slices"
	"strings"
	"time"

	gmailapi "google.golang.org/api/gmail/v1"
	"google.golang.org/api/googleapi"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/snippet"
)

const partFields = "partId,mimeType,filename,headers,body/attachmentId,body/size"

var messageFields = googleapi.Field("id,threadId,labelIds,snippet,internalDate,sizeEstimate,payload(" +
	partFields + ",parts(" + partFields + ",parts(" + partFields + ",parts(" + partFields + ",parts))))")

var headerDecoder = stdmime.WordDecoder{}

func fetchMessage(ctx context.Context, service *gmailapi.Service, id string) (*gmailapi.Message, error) {
	return service.Users.Messages.Get("me", id).Format("full").Fields(messageFields).Context(ctx).Do()
}

func fetchLabels(ctx context.Context, service *gmailapi.Service, id string) (*gmailapi.Message, error) {
	return service.Users.Messages.Get("me", id).Format("minimal").Fields("id,labelIds").Context(ctx).Do()
}

func header(part *gmailapi.MessagePart, name string) string {
	if part == nil {
		return ""
	}

	for _, h := range part.Headers {
		if strings.EqualFold(h.Name, name) {
			return strings.TrimSpace(h.Value)
		}
	}

	return ""
}

func decodeHeader(value string) string {
	decoded, err := headerDecoder.DecodeHeader(value)
	if err != nil {
		return value
	}

	return decoded
}

func optionalHeader(part *gmailapi.MessagePart, name string) *string {
	value := header(part, name)
	if value == "" {
		return nil
	}

	return &value
}

func parseAddress(value string) domain.Address {
	if value == "" {
		return domain.Address{}
	}

	address, err := netmail.ParseAddress(value)
	if err != nil {
		return domain.Address{Email: decodeHeader(value)}
	}

	return domain.Address{Name: address.Name, Email: address.Address}
}

func parseAddressList(value string) []domain.Address {
	if value == "" {
		return nil
	}

	list, err := netmail.ParseAddressList(value)
	if err != nil {
		var addresses []domain.Address

		for item := range strings.SplitSeq(value, ",") {
			if item = strings.TrimSpace(item); item != "" {
				addresses = append(addresses, parseAddress(item))
			}
		}

		return addresses
	}

	addresses := make([]domain.Address, 0, len(list))

	for _, address := range list {
		addresses = append(addresses, domain.Address{Name: address.Name, Email: address.Address})
	}

	return addresses
}

func remoteMessage(message *gmailapi.Message, folders folderSet) mail.RemoteMessage {
	payload := message.Payload
	preview, _ := snippet.Clean(html.UnescapeString(message.Snippet))

	remote := mail.RemoteMessage{
		ExternalID:      message.Id,
		MessageIDHeader: optionalHeader(payload, "Message-ID"),
		InReplyTo:       optionalHeader(payload, "In-Reply-To"),
		References:      strings.Fields(header(payload, "References")),
		From:            parseAddress(header(payload, "From")),
		To:              parseAddressList(header(payload, "To")),
		Cc:              parseAddressList(header(payload, "Cc")),
		ReplyTo:         parseAddressList(header(payload, "Reply-To")),
		Subject:         decodeHeader(header(payload, "Subject")),
		Snippet:         preview,
		ReceivedAt:      time.UnixMilli(message.InternalDate).UTC(),
		IsRead:          !slices.Contains(message.LabelIds, labelUnread),
		IsStarred:       slices.Contains(message.LabelIds, labelStarred),
		SizeBytes:       message.SizeEstimate,
		Folders:         folders.memberships(message.LabelIds),
		Attachments:     attachments(payload),
	}

	if message.ThreadId != "" {
		remote.ThreadKey = &message.ThreadId
	}

	if sentAt, err := netmail.ParseDate(header(payload, "Date")); err == nil {
		utc := sentAt.UTC()
		remote.SentAt = &utc
	}

	return remote
}

func flagChange(message *gmailapi.Message, folders folderSet) mail.FlagChange {
	read := !slices.Contains(message.LabelIds, labelUnread)
	starred := slices.Contains(message.LabelIds, labelStarred)

	return mail.FlagChange{
		ExternalID: message.Id,
		IsRead:     &read,
		IsStarred:  &starred,
		Folders:    folders.memberships(message.LabelIds),
	}
}
