package mime

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	stdmime "mime"
	"net/http"
	netmail "net/mail"
	"strings"
	"time"

	gomail "github.com/emersion/go-message/mail"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

var ErrInvalidMessage = errors.New("invalid outgoing message")

type Options struct {
	BccHeader bool
	MessageID string
}

func Build(message mail.Outgoing, options Options) ([]byte, error) {
	header, err := buildHeader(message, options)
	if err != nil {
		return nil, err
	}

	var buffer bytes.Buffer

	if len(message.Attachments) == 0 {
		inline, err := gomail.CreateInlineWriter(&buffer, header)
		if err != nil {
			return nil, fmt.Errorf("create message: %w", err)
		}

		if err := writeAlternatives(inline, message); err != nil {
			return nil, err
		}

		return buffer.Bytes(), nil
	}

	writer, err := gomail.CreateWriter(&buffer, header)
	if err != nil {
		return nil, fmt.Errorf("create message: %w", err)
	}

	inline, err := writer.CreateInline()
	if err != nil {
		return nil, fmt.Errorf("create body: %w", err)
	}

	if err := writeAlternatives(inline, message); err != nil {
		return nil, err
	}

	for _, attachment := range message.Attachments {
		if err := writeAttachment(writer, attachment); err != nil {
			return nil, err
		}
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("close message: %w", err)
	}

	return buffer.Bytes(), nil
}

func buildHeader(message mail.Outgoing, options Options) (gomail.Header, error) {
	var header gomail.Header

	from, err := addresses("From", []domain.Address{message.From})
	if err != nil {
		return header, err
	}

	to, err := addresses("To", message.To)
	if err != nil {
		return header, err
	}

	cc, err := addresses("Cc", message.Cc)
	if err != nil {
		return header, err
	}

	bcc, err := addresses("Bcc", message.Bcc)
	if err != nil {
		return header, err
	}

	if err := singleLine("subject", message.Subject); err != nil {
		return header, err
	}

	messageID, err := messageIDs("Message-ID", []string{options.MessageID})
	if err != nil {
		return header, err
	}

	var inReplyTo []string

	if message.InReplyTo != nil {
		inReplyTo, err = messageIDs("In-Reply-To", []string{*message.InReplyTo})
		if err != nil {
			return header, err
		}
	}

	references, err := messageIDs("References", message.References)
	if err != nil {
		return header, err
	}

	date := message.Date

	if date.IsZero() {
		date = time.Now()
	}

	header.SetDate(date)
	header.SetAddressList("From", from)
	header.SetAddressList("To", to)
	header.SetAddressList("Cc", cc)

	if options.BccHeader {
		header.SetAddressList("Bcc", bcc)
	}

	header.SetSubject(message.Subject)

	if len(messageID) > 0 {
		header.SetMessageID(messageID[0])
	}

	header.SetMsgIDList("In-Reply-To", inReplyTo)
	header.SetMsgIDList("References", references)

	return header, nil
}

func addresses(field string, list []domain.Address) ([]*gomail.Address, error) {
	result := make([]*gomail.Address, 0, len(list))

	for _, address := range list {
		if err := singleLine(field+" name", address.Name); err != nil {
			return nil, err
		}

		if err := singleLine(field+" address", address.Email); err != nil {
			return nil, err
		}

		email := strings.TrimSpace(address.Email)

		parsed, err := netmail.ParseAddress(email)
		if err != nil || !strings.EqualFold(parsed.Address, email) {
			return nil, fmt.Errorf("%w: %s holds an address that is not valid", ErrInvalidMessage, field)
		}

		result = append(result, &gomail.Address{Name: strings.TrimSpace(address.Name), Address: email})
	}

	return result, nil
}

func messageIDs(field string, values []string) ([]string, error) {
	result := make([]string, 0, len(values))

	for _, value := range values {
		if err := singleLine(field, value); err != nil {
			return nil, err
		}

		id := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(value), "<"), ">")

		if id == "" {
			continue
		}

		if strings.ContainsAny(id, "<> \t") {
			return nil, fmt.Errorf("%w: %s is not a message identifier", ErrInvalidMessage, field)
		}

		result = append(result, id)
	}

	return result, nil
}

func singleLine(field, value string) error {
	if strings.ContainsAny(value, "\r\n") {
		return fmt.Errorf("%w: %s must be a single line", ErrInvalidMessage, field)
	}

	return nil
}

func writeAlternatives(inline *gomail.InlineWriter, message mail.Outgoing) error {
	if err := writeInlinePart(inline, "text/plain", message.Text); err != nil {
		return err
	}

	if err := writeInlinePart(inline, "text/html", message.HTML); err != nil {
		return err
	}

	if err := inline.Close(); err != nil {
		return fmt.Errorf("close body: %w", err)
	}

	return nil
}

func writeInlinePart(inline *gomail.InlineWriter, mediaType, content string) error {
	var header gomail.InlineHeader

	header.SetContentType(mediaType, map[string]string{"charset": "utf-8"})
	header.Set("Content-Transfer-Encoding", "quoted-printable")

	part, err := inline.CreatePart(header)
	if err != nil {
		return fmt.Errorf("create %s part: %w", mediaType, err)
	}

	if _, err := io.WriteString(part, content); err != nil {
		return fmt.Errorf("write %s part: %w", mediaType, err)
	}

	if err := part.Close(); err != nil {
		return fmt.Errorf("close %s part: %w", mediaType, err)
	}

	return nil
}

func writeAttachment(writer *gomail.Writer, attachment mail.OutgoingAttachment) error {
	if err := singleLine("attachment name", attachment.Filename); err != nil {
		return err
	}

	var header gomail.AttachmentHeader

	header.Set("Content-Type", contentType(attachment))
	header.Set("Content-Disposition", disposition(attachment.Filename))
	header.Set("Content-Transfer-Encoding", "base64")

	part, err := writer.CreateAttachment(header)
	if err != nil {
		return fmt.Errorf("create attachment: %w", err)
	}

	if _, err := part.Write(attachment.Content); err != nil {
		return fmt.Errorf("write attachment: %w", err)
	}

	if err := part.Close(); err != nil {
		return fmt.Errorf("close attachment: %w", err)
	}

	return nil
}

func contentType(attachment mail.OutgoingAttachment) string {
	mediaType, params, err := stdmime.ParseMediaType(attachment.MIMEType)
	if err != nil || !strings.Contains(mediaType, "/") {
		mediaType, params, _ = stdmime.ParseMediaType(http.DetectContentType(attachment.Content))
	}

	formatted := stdmime.FormatMediaType(mediaType, params)

	if formatted == "" {
		return "application/octet-stream"
	}

	return formatted
}

func disposition(filename string) string {
	formatted := stdmime.FormatMediaType("attachment", map[string]string{"filename": filename})

	if formatted == "" {
		return "attachment"
	}

	return formatted
}
