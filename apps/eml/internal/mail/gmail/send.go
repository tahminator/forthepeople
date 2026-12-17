package gmail

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"

	gmailapi "google.golang.org/api/gmail/v1"
	"google.golang.org/api/googleapi"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail/mime"
)

const rawUploadLimit = 4 << 20

func (p *Provider) outgoing(message mail.Outgoing) ([]byte, *gmailapi.Message, error) {
	raw, err := p.build(message, mime.Options{BccHeader: true})
	if err != nil {
		return nil, nil, fmt.Errorf("build message: %w", err)
	}

	metadata := &gmailapi.Message{}

	if message.ThreadKey != nil {
		metadata.ThreadId = *message.ThreadKey
	}

	if len(raw) <= rawUploadLimit {
		metadata.Raw = base64.URLEncoding.EncodeToString(raw)

		return nil, metadata, nil
	}

	return raw, metadata, nil
}

func (p *Provider) Send(ctx context.Context, account mail.Account, message mail.Outgoing) (mail.SentMessage, error) {
	upload, metadata, err := p.outgoing(message)
	if err != nil {
		return mail.SentMessage{}, err
	}

	service, err := p.service(ctx, account)
	if err != nil {
		return mail.SentMessage{}, err
	}

	call := service.Users.Messages.Send("me", metadata).Context(ctx)

	if upload != nil {
		call = call.Media(bytes.NewReader(upload), googleapi.ContentType("message/rfc822"))
	}

	sent, err := call.Do()
	if err != nil {
		return mail.SentMessage{}, classify(err)
	}

	result := mail.SentMessage{}

	if sent.Id != "" {
		result.ExternalID = &sent.Id
	}

	if sent.ThreadId != "" {
		result.ThreadKey = &sent.ThreadId
	}

	return result, nil
}
