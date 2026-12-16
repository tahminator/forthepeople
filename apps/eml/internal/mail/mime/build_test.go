package mime

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-message"
	gomail "github.com/emersion/go-message/mail"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

var sentAt = time.Date(2026, time.March, 14, 9, 30, 0, 0, time.UTC)

func outgoing() mail.Outgoing {
	return mail.Outgoing{
		From:    domain.Address{Name: "Ada Lovelace", Email: "ada@example.com"},
		To:      []domain.Address{{Name: "Bob", Email: "bob@example.com"}},
		Cc:      []domain.Address{{Email: "carol@example.com"}},
		Bcc:     []domain.Address{{Name: "Secret Sam", Email: "sam@hidden.example"}, {Email: "eve@hidden.example"}},
		Subject: "Hello",
		Text:    "Hi Bob",
		HTML:    "<p>Hi Bob</p>",
		Date:    sentAt,
	}
}

type part struct {
	mediaType string
	header    message.Header
	body      []byte
}

func walk(t *testing.T, raw []byte) (message.Header, []part) {
	t.Helper()

	entity, err := message.Read(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("read message: %v", err)
	}

	var parts []part

	err = entity.Walk(func(_ []int, entity *message.Entity, err error) error {
		if err != nil {
			return err
		}

		mediaType, _, _ := entity.Header.ContentType()

		var body []byte

		if !strings.HasPrefix(mediaType, "multipart/") {
			body, err = io.ReadAll(entity.Body)
			if err != nil {
				return err
			}
		}

		parts = append(parts, part{mediaType: mediaType, header: entity.Header, body: body})

		return nil
	})
	if err != nil {
		t.Fatalf("walk message: %v", err)
	}

	return entity.Header, parts
}

func mediaTypes(parts []part) []string {
	types := make([]string, len(parts))

	for i, p := range parts {
		types[i] = p.mediaType
	}

	return types
}

func TestBuildStructure(t *testing.T) {
	withAttachment := outgoing()
	withAttachment.Attachments = []mail.OutgoingAttachment{
		{Filename: "notes.txt", MIMEType: "text/plain", Content: []byte("hello")},
		{Filename: "image.png", Content: []byte("\x89PNG\r\n\x1a\n0000")},
	}

	tests := []struct {
		name    string
		message mail.Outgoing
		want    []string
	}{
		{
			name:    "text and html alternatives",
			message: outgoing(),
			want:    []string{"multipart/alternative", "text/plain", "text/html"},
		},
		{
			name:    "attachments wrap the alternatives in mixed",
			message: withAttachment,
			want:    []string{"multipart/mixed", "multipart/alternative", "text/plain", "text/html", "text/plain", "image/png"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := Build(tc.message, Options{})
			if err != nil {
				t.Fatalf("Build: %v", err)
			}

			header, parts := walk(t, raw)

			if got := strings.Join(mediaTypes(parts), ","); got != strings.Join(tc.want, ",") {
				t.Fatalf("parts = %s, want %s", got, strings.Join(tc.want, ","))
			}

			if header.Get("Mime-Version") != "1.0" {
				t.Errorf("MIME-Version = %q", header.Get("Mime-Version"))
			}

			for _, p := range parts {
				if strings.HasPrefix(p.mediaType, "text/") && p.header.Get("Content-Disposition") == "inline" {
					if p.header.Get("Content-Transfer-Encoding") != "quoted-printable" {
						t.Errorf("%s encoding = %q", p.mediaType, p.header.Get("Content-Transfer-Encoding"))
					}

					_, params, _ := p.header.ContentType()

					if params["charset"] != "utf-8" {
						t.Errorf("%s charset = %q", p.mediaType, params["charset"])
					}
				}
			}

			if parts[2].mediaType == "text/html" && string(parts[2].body) != "<p>Hi Bob</p>" {
				t.Errorf("html body = %q", parts[2].body)
			}
		})
	}
}

func TestBuildAttachments(t *testing.T) {
	message := outgoing()
	message.Attachments = []mail.OutgoingAttachment{
		{Filename: "Résumé 2026.pdf", MIMEType: "application/pdf", Content: []byte("%PDF-1.7")},
	}

	raw, err := Build(message, Options{})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if !strings.Contains(string(raw), "filename*=utf-8''R%C3%A9sum%C3%A9") {
		t.Errorf("filename is not RFC 2231 encoded:\n%s", raw)
	}

	_, parts := walk(t, raw)
	attachment := parts[len(parts)-1]
	header := gomail.AttachmentHeader{Header: attachment.header}

	filename, err := header.Filename()
	if err != nil || filename != "Résumé 2026.pdf" {
		t.Errorf("filename = %q, %v", filename, err)
	}

	if attachment.mediaType != "application/pdf" {
		t.Errorf("content type = %q", attachment.mediaType)
	}

	if attachment.header.Get("Content-Transfer-Encoding") != "base64" {
		t.Errorf("encoding = %q", attachment.header.Get("Content-Transfer-Encoding"))
	}

	if string(attachment.body) != "%PDF-1.7" {
		t.Errorf("content = %q", attachment.body)
	}
}

func TestBuildEncodesHeaders(t *testing.T) {
	message := outgoing()
	message.From.Name = "Zoë Ångström"
	message.Subject = "Café ☕ tomorrow"

	raw, err := Build(message, Options{})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	headerEnd := bytes.Index(raw, []byte("\r\n\r\n"))

	for _, b := range raw[:headerEnd] {
		if b >= 0x80 {
			t.Fatalf("raw header holds non-ASCII bytes:\n%s", raw[:headerEnd])
		}
	}

	if !strings.Contains(string(raw[:headerEnd]), "=?utf-8?q?") {
		t.Errorf("headers are not Q-encoded:\n%s", raw[:headerEnd])
	}

	header, _ := walk(t, raw)
	parsed := gomail.Header{Header: header}

	subject, err := parsed.Subject()
	if err != nil || subject != message.Subject {
		t.Errorf("subject = %q, %v", subject, err)
	}

	from, err := parsed.AddressList("From")
	if err != nil || len(from) != 1 || from[0].Name != "Zoë Ångström" || from[0].Address != "ada@example.com" {
		t.Errorf("from = %v, %v", from, err)
	}
}

func TestBuildThreadingHeaders(t *testing.T) {
	message := outgoing()
	inReplyTo := "<original@example.com>"
	message.InReplyTo = &inReplyTo
	message.References = []string{"<root@example.com>", "original@example.com"}

	raw, err := Build(message, Options{MessageID: "new.1@eml.example"})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	header, _ := walk(t, raw)
	parsed := gomail.Header{Header: header}

	if header.Get("Message-Id") != "<new.1@eml.example>" {
		t.Errorf("Message-ID = %q", header.Get("Message-Id"))
	}

	if header.Get("In-Reply-To") != "<original@example.com>" {
		t.Errorf("In-Reply-To = %q", header.Get("In-Reply-To"))
	}

	references, err := parsed.MsgIDList("References")
	if err != nil || strings.Join(references, " ") != "root@example.com original@example.com" {
		t.Errorf("References = %v, %v", references, err)
	}

	date, err := parsed.Date()
	if err != nil || !date.Equal(sentAt) {
		t.Errorf("Date = %v, %v", date, err)
	}
}

func TestBuildWithoutMessageID(t *testing.T) {
	raw, err := Build(outgoing(), Options{})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	header, _ := walk(t, raw)

	if header.Has("Message-Id") || header.Has("In-Reply-To") || header.Has("References") {
		t.Errorf("unexpected identifiers in %v", header)
	}
}

func headerMentions(header message.Header, needles []string) []string {
	var found []string

	fields := header.Fields()

	for fields.Next() {
		if strings.EqualFold(fields.Key(), "Bcc") {
			found = append(found, fields.Key())

			continue
		}

		value := strings.ToLower(fields.Value())

		for _, needle := range needles {
			if strings.Contains(value, strings.ToLower(needle)) {
				found = append(found, fields.Key())
			}
		}
	}

	return found
}

func TestBuildBcc(t *testing.T) {
	message := outgoing()
	message.Attachments = []mail.OutgoingAttachment{{Filename: "a.txt", MIMEType: "text/plain", Content: []byte("a")}}
	needles := []string{"sam@hidden.example", "eve@hidden.example", "Secret Sam"}

	t.Run("absent from every header without BccHeader", func(t *testing.T) {
		raw, err := Build(message, Options{})
		if err != nil {
			t.Fatalf("Build: %v", err)
		}

		header, parts := walk(t, raw)

		if found := headerMentions(header, needles); len(found) > 0 {
			t.Errorf("top-level header leaks Bcc in %v", found)
		}

		for _, p := range parts {
			if found := headerMentions(p.header, needles); len(found) > 0 {
				t.Errorf("%s part header leaks Bcc in %v", p.mediaType, found)
			}
		}

		for _, needle := range needles {
			if bytes.Contains(bytes.ToLower(raw), bytes.ToLower([]byte(needle))) {
				t.Errorf("raw message contains %q", needle)
			}
		}
	})

	t.Run("present with BccHeader", func(t *testing.T) {
		raw, err := Build(message, Options{BccHeader: true})
		if err != nil {
			t.Fatalf("Build: %v", err)
		}

		header, _ := walk(t, raw)
		parsed := gomail.Header{Header: header}

		bcc, err := parsed.AddressList("Bcc")
		if err != nil || len(bcc) != 2 || bcc[0].Address != "sam@hidden.example" || bcc[1].Address != "eve@hidden.example" {
			t.Errorf("Bcc = %v, %v", bcc, err)
		}
	})
}

func TestBuildRejectsInjection(t *testing.T) {
	reference := "<a@example.com>\r\nBcc: x@evil.example"

	tests := []struct {
		name   string
		mutate func(*mail.Outgoing)
	}{
		{name: "subject", mutate: func(m *mail.Outgoing) { m.Subject = "Hi\r\nBcc: x@evil.example" }},
		{name: "subject lf", mutate: func(m *mail.Outgoing) { m.Subject = "Hi\nX-Evil: 1" }},
		{name: "from name", mutate: func(m *mail.Outgoing) { m.From.Name = "Ada\r\nBcc: x@evil.example" }},
		{name: "to email", mutate: func(m *mail.Outgoing) { m.To[0].Email = "bob@example.com\r\nBcc: x@evil.example" }},
		{name: "cc name", mutate: func(m *mail.Outgoing) { m.Cc[0].Name = "Carol\n" }},
		{name: "bcc email", mutate: func(m *mail.Outgoing) { m.Bcc[0].Email = "sam@hidden.example\r\n" }},
		{name: "in reply to", mutate: func(m *mail.Outgoing) { m.InReplyTo = &reference }},
		{name: "references", mutate: func(m *mail.Outgoing) { m.References = []string{reference} }},
		{name: "invalid address", mutate: func(m *mail.Outgoing) { m.To[0].Email = "not an address" }},
		{name: "address with a display name", mutate: func(m *mail.Outgoing) { m.To[0].Email = "Eve <eve@evil.example>" }},
		{name: "attachment name", mutate: func(m *mail.Outgoing) {
			m.Attachments = []mail.OutgoingAttachment{{Filename: "a\r\n.txt", Content: []byte("a")}}
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			message := outgoing()
			tc.mutate(&message)

			if _, err := Build(message, Options{}); !errors.Is(err, ErrInvalidMessage) {
				t.Errorf("Build error = %v, want ErrInvalidMessage", err)
			}
		})
	}

	t.Run("message id", func(t *testing.T) {
		if _, err := Build(outgoing(), Options{MessageID: "a@b\r\nBcc: x@evil.example"}); !errors.Is(err, ErrInvalidMessage) {
			t.Errorf("Build error = %v, want ErrInvalidMessage", err)
		}
	})
}
