package gmail

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	stdmime "mime"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html/charset"
	gmailapi "google.golang.org/api/gmail/v1"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

const maxCalendarBytes = 512 * 1024

func (p *Provider) Body(ctx context.Context, account mail.Account, message mail.MessageRef) (mail.RemoteBody, error) {
	service, err := p.service(ctx, account)
	if err != nil {
		return mail.RemoteBody{}, err
	}

	full, err := service.Users.Messages.Get("me", message.ExternalID).Format("full").Context(ctx).Do()
	if err != nil {
		return mail.RemoteBody{}, classifyMessage(err)
	}

	var body mail.RemoteBody

	htmlPart, textPart, calPart := bodyParts(full.Payload)

	if htmlPart != nil {
		content, err := partText(ctx, service, full.Id, htmlPart)
		if err != nil {
			return mail.RemoteBody{}, err
		}

		body.HTML = &content
	}

	if textPart != nil {
		content, err := partText(ctx, service, full.Id, textPart)
		if err != nil {
			return mail.RemoteBody{}, err
		}

		body.Text = &content
	}

	if calPart != nil {
		content, err := partText(ctx, service, full.Id, calPart)
		if err != nil {
			return mail.RemoteBody{}, err
		}

		if len(content) <= maxCalendarBytes {
			body.CalendarICS = &content
		}
	}

	body.Attachments = attachments(full.Payload)
	body.Unsubscribe = mail.ParseListUnsubscribe(header(full.Payload, "List-Unsubscribe"), header(full.Payload, "List-Unsubscribe-Post"))

	return body, nil
}

func (p *Provider) Attachment(ctx context.Context, account mail.Account, message mail.MessageRef, attachmentExternalID string) ([]byte, error) {
	service, err := p.service(ctx, account)
	if err != nil {
		return nil, err
	}

	full, err := service.Users.Messages.Get("me", message.ExternalID).Format("full").Context(ctx).Do()
	if err != nil {
		return nil, classifyMessage(err)
	}

	part := findPart(full.Payload, attachmentExternalID)
	if part == nil || part.Body == nil {
		return nil, fmt.Errorf("%w: attachment %s", mail.ErrNotFound, attachmentExternalID)
	}

	if part.Body.Size > domain.MaxMessageSizeBytes {
		return nil, fmt.Errorf("attachment is %d bytes, over the %d byte limit", part.Body.Size, domain.MaxMessageSizeBytes)
	}

	return partData(ctx, service, full.Id, part)
}

func partData(ctx context.Context, service *gmailapi.Service, messageID string, part *gmailapi.MessagePart) ([]byte, error) {
	data := part.Body.Data

	if data == "" && part.Body.AttachmentId != "" {
		body, err := service.Users.Messages.Attachments.Get("me", messageID, part.Body.AttachmentId).Context(ctx).Do()
		if err != nil {
			return nil, classifyMessage(err)
		}

		data = body.Data
	}

	if len(data) > base64.URLEncoding.EncodedLen(domain.MaxMessageSizeBytes) {
		return nil, fmt.Errorf("part %s is over the %d byte limit", part.PartId, domain.MaxMessageSizeBytes)
	}

	return decodeBase64URL(data)
}

func decodeBase64URL(data string) ([]byte, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(data, "="))
	if err != nil {
		return nil, fmt.Errorf("decode gmail data: %w", err)
	}

	return decoded, nil
}

func partText(ctx context.Context, service *gmailapi.Service, messageID string, part *gmailapi.MessagePart) (string, error) {
	data, err := partData(ctx, service, messageID, part)
	if err != nil {
		return "", err
	}

	return decodeCharset(data, header(part, "Content-Type")), nil
}

func decodeCharset(data []byte, contentType string) string {
	if utf8.Valid(data) {
		return string(data)
	}

	_, params, err := stdmime.ParseMediaType(contentType)
	if err != nil || params["charset"] == "" {
		return strings.ToValidUTF8(string(data), "�")
	}

	reader, err := charset.NewReaderLabel(params["charset"], bytes.NewReader(data))
	if err != nil {
		return strings.ToValidUTF8(string(data), "�")
	}

	decoded, err := io.ReadAll(reader)
	if err != nil {
		return strings.ToValidUTF8(string(data), "�")
	}

	return string(decoded)
}

func disposition(part *gmailapi.MessagePart) string {
	value, _, err := stdmime.ParseMediaType(header(part, "Content-Disposition"))
	if err != nil {
		return ""
	}

	return value
}

func contentID(part *gmailapi.MessagePart) *string {
	value := strings.TrimSuffix(strings.TrimPrefix(header(part, "Content-ID"), "<"), ">")
	if value == "" {
		return nil
	}

	return &value
}

func isMultipart(part *gmailapi.MessagePart) bool {
	return strings.HasPrefix(strings.ToLower(part.MimeType), "multipart/")
}

func isAttachment(part *gmailapi.MessagePart) bool {
	if isMultipart(part) {
		return false
	}

	if part.Filename != "" || disposition(part) == "attachment" {
		return true
	}

	return contentID(part) != nil && !strings.HasPrefix(strings.ToLower(part.MimeType), "text/")
}

func isCalendarPart(part *gmailapi.MessagePart) bool {
	if isMultipart(part) || part.Body == nil || part.Body.Size > maxCalendarBytes {
		return false
	}

	mimeType := strings.ToLower(part.MimeType)
	if mimeType == "text/calendar" || mimeType == "application/ics" {
		return true
	}

	filename := strings.ToLower(decodeHeader(part.Filename))

	return strings.HasSuffix(filename, ".ics")
}

func bodyParts(part *gmailapi.MessagePart) (htmlPart, textPart, calPart *gmailapi.MessagePart) {
	walk(part, func(part *gmailapi.MessagePart) {
		if calPart == nil && isCalendarPart(part) {
			calPart = part
		}

		if isMultipart(part) || isAttachment(part) {
			return
		}

		switch strings.ToLower(part.MimeType) {
		case "text/html":
			if htmlPart == nil {
				htmlPart = part
			}
		case "text/plain":
			if textPart == nil {
				textPart = part
			}
		}
	})

	return htmlPart, textPart, calPart
}

func attachments(part *gmailapi.MessagePart) []mail.RemoteAttachment {
	var found []mail.RemoteAttachment

	walk(part, func(part *gmailapi.MessagePart) {
		if !isAttachment(part) {
			return
		}

		attachment := mail.RemoteAttachment{
			ExternalID: part.PartId,
			Filename:   decodeHeader(part.Filename),
			MIMEType:   strings.ToLower(part.MimeType),
			ContentID:  contentID(part),
		}

		if part.Body != nil {
			attachment.SizeBytes = part.Body.Size
		}

		switch disposition(part) {
		case "inline":
			attachment.IsInline = true
		case "":
			attachment.IsInline = attachment.ContentID != nil
		}

		found = append(found, attachment)
	})

	return found
}

func findPart(part *gmailapi.MessagePart, partID string) *gmailapi.MessagePart {
	var found *gmailapi.MessagePart

	walk(part, func(part *gmailapi.MessagePart) {
		if found == nil && part.PartId == partID && !isMultipart(part) {
			found = part
		}
	})

	return found
}

func walk(part *gmailapi.MessagePart, visit func(part *gmailapi.MessagePart)) {
	if part == nil {
		return
	}

	visit(part)

	for _, child := range part.Parts {
		walk(child, visit)
	}
}
