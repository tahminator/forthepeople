package handler_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/tahminator/eml/internal/domain"
	"github.com/tahminator/eml/internal/handler"
	"github.com/tahminator/eml/internal/mail"
	"github.com/tahminator/eml/internal/metrics"
	"github.com/tahminator/eml/internal/repository"
	"github.com/tahminator/eml/internal/service"
)

type rawMessages struct {
	repository.MessageRepository
	message    domain.MessageWithLocations
	attachment domain.Attachment
}

func (r *rawMessages) Find(_ context.Context, _, id uuid.UUID) (domain.MessageWithLocations, error) {
	if id != r.message.ID {
		return domain.MessageWithLocations{}, domain.ErrNotFound
	}

	return r.message, nil
}

func (r *rawMessages) FindAttachment(_ context.Context, _, _, id uuid.UUID) (domain.Attachment, error) {
	if id != r.attachment.ID {
		return domain.Attachment{}, domain.ErrNotFound
	}

	return r.attachment, nil
}

type rawMailboxes struct {
	repository.MailboxRepository
}

func (rawMailboxes) SetSyncResult(context.Context, uuid.UUID, uuid.UUID, domain.SyncResult) error {
	return nil
}

type rawProvider struct {
	mail.MailProvider
	data []byte
	err  error
}

func (p *rawProvider) Attachment(context.Context, mail.Account, mail.MessageRef, string) ([]byte, error) {
	return p.data, p.err
}

type rawOpener struct {
	provider mail.MailProvider
}

func (o rawOpener) Open(context.Context, domain.User, uuid.UUID) (service.OpenMailbox, error) {
	return service.OpenMailbox{Provider: o.provider, Mailbox: domain.Mailbox{Kind: domain.MailboxKindIMAP}}, nil
}

func (o rawOpener) For(domain.Mailbox) (service.OpenMailbox, error) {
	return service.OpenMailbox{Provider: o.provider}, nil
}

func newRawAPI(t *testing.T, filename string, data []byte, providerErr error) (humatest.TestAPI, uuid.UUID, uuid.UUID) {
	t.Helper()

	messageID, attachmentID := uuid.New(), uuid.New()

	messages := &rawMessages{
		message:    domain.MessageWithLocations{Message: domain.Message{ID: messageID}},
		attachment: domain.Attachment{ID: attachmentID, MessageID: messageID, ExternalID: "1", Filename: filename},
	}

	messageService := service.NewMessageService(
		rawMailboxes{}, nil, nil, messages, nil,
		rawOpener{provider: &rawProvider{data: data, err: providerErr}},
		service.NewImageProxy(mail.PublicAddressesOnly, time.Second),
		metrics.Noop{},
	)

	return newAPI(t, newUser(), handler.NewThreadHandler(messageService, nil)), messageID, attachmentID
}

var pngBytes = append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 32)...)

func TestAttachmentHeaders(t *testing.T) {
	tests := []struct {
		name            string
		filename        string
		data            []byte
		query           string
		wantType        string
		wantDisposition string
	}{
		{name: "download", filename: "report.pdf", data: []byte("%PDF-1.7"), wantType: "application/octet-stream", wantDisposition: `attachment; filename=report.pdf`},
		{name: "image without inline downloads", filename: "a.png", data: pngBytes, wantType: "application/octet-stream", wantDisposition: `attachment; filename=a.png`},
		{name: "image inline", filename: "a.png", data: pngBytes, query: "?inline=1", wantType: "image/png", wantDisposition: `inline; filename=a.png`},
		{name: "html never inline", filename: "x.html", data: []byte("<script>alert(1)</script>"), query: "?inline=1", wantType: "application/octet-stream", wantDisposition: `attachment; filename=x.html`},
		{name: "svg never inline", filename: "x.svg", data: []byte(`<svg onload="alert(1)"/>`), query: "?inline=1", wantType: "application/octet-stream", wantDisposition: `attachment; filename=x.svg`},
		{name: "hostile filename", filename: "../a\"b\r\nSet-Cookie: x=1.txt", data: []byte("x"), wantType: "application/octet-stream", wantDisposition: `attachment; filename="_a_bSet-Cookie_ x=1.txt"`},
		{name: "unicode filename", filename: "résumé.pdf", data: []byte("x"), wantType: "application/octet-stream", wantDisposition: "attachment; filename*=utf-8''r%C3%A9sum%C3%A9.pdf"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api, messageID, attachmentID := newRawAPI(t, tt.filename, tt.data, nil)

			rec := api.Get("/api/messages/" + messageID.String() + "/attachments/" + attachmentID.String() + tt.query)
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}

			header := rec.Header()

			if got := header.Get("Content-Type"); got != tt.wantType {
				t.Errorf("content type: got %q, want %q", got, tt.wantType)
			}

			if got := header.Get("Content-Disposition"); got != tt.wantDisposition {
				t.Errorf("disposition: got %q, want %q", got, tt.wantDisposition)
			}

			if got := header.Get("X-Content-Type-Options"); got != "nosniff" {
				t.Errorf("nosniff: got %q", got)
			}

			if got := header.Get("Cache-Control"); !strings.Contains(got, "private") {
				t.Errorf("cache control: got %q", got)
			}

			if got := header.Get("Content-Security-Policy"); !strings.Contains(got, "sandbox") {
				t.Errorf("csp: got %q", got)
			}

			if rec.Body.Len() != len(tt.data) {
				t.Errorf("body length: got %d, want %d", rec.Body.Len(), len(tt.data))
			}
		})
	}
}

func TestAttachmentErrors(t *testing.T) {
	t.Run("unknown attachment", func(t *testing.T) {
		api, messageID, _ := newRawAPI(t, "a.txt", []byte("x"), nil)

		if rec := api.Get("/api/messages/" + messageID.String() + "/attachments/" + uuid.New().String()); rec.Code != http.StatusNotFound {
			t.Fatalf("status %d", rec.Code)
		}
	})

	t.Run("unknown message", func(t *testing.T) {
		api, _, attachmentID := newRawAPI(t, "a.txt", []byte("x"), nil)

		if rec := api.Get("/api/messages/" + uuid.New().String() + "/attachments/" + attachmentID.String()); rec.Code != http.StatusNotFound {
			t.Fatalf("status %d", rec.Code)
		}
	})

	t.Run("gone from the server", func(t *testing.T) {
		api, messageID, attachmentID := newRawAPI(t, "a.txt", nil, mail.ErrNotFound)

		if rec := api.Get("/api/messages/" + messageID.String() + "/attachments/" + attachmentID.String()); rec.Code != http.StatusNotFound {
			t.Fatalf("status %d", rec.Code)
		}
	})

	t.Run("reauth", func(t *testing.T) {
		api, messageID, attachmentID := newRawAPI(t, "a.txt", nil, mail.ErrReauthRequired)

		if rec := api.Get("/api/messages/" + messageID.String() + "/attachments/" + attachmentID.String()); rec.Code != http.StatusConflict {
			t.Fatalf("status %d", rec.Code)
		}
	})
}

func TestImageProxyRejectsBadRequests(t *testing.T) {
	api, messageID, _ := newRawAPI(t, "a.txt", nil, nil)

	tests := []struct {
		name  string
		query string
		want  int
	}{
		{name: "not owned", query: "?url=https%3A%2F%2Fexample.com%2Fa.png&message=" + uuid.New().String(), want: http.StatusNotFound},
		{name: "ftp", query: "?url=ftp%3A%2F%2Fexample.com%2Fa.png&message=" + messageID.String(), want: http.StatusUnprocessableEntity},
		{name: "javascript", query: "?url=javascript%3Aalert(1)&message=" + messageID.String(), want: http.StatusUnprocessableEntity},
		{name: "loopback", query: "?url=http%3A%2F%2F127.0.0.1%3A9%2Fa.png&message=" + messageID.String(), want: http.StatusServiceUnavailable},
		{name: "metadata address", query: "?url=http%3A%2F%2F169.254.169.254%2Flatest&message=" + messageID.String(), want: http.StatusServiceUnavailable},
		{name: "missing url", query: "?message=" + messageID.String(), want: http.StatusUnprocessableEntity},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if rec := api.Get("/api/image-proxy" + tt.query); rec.Code != tt.want {
				t.Fatalf("status %d, want %d: %s", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

func TestSafeFilename(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "plain", in: "report.pdf", want: "report.pdf"},
		{name: "path traversal", in: "../../etc/passwd", want: "_.._etc_passwd"},
		{name: "windows path", in: `C:\temp\x.exe`, want: "C__temp_x.exe"},
		{name: "quotes and semicolons", in: `a"b;c.txt`, want: "a_b_c.txt"},
		{name: "control characters", in: "a\r\nb\x00c.txt", want: "abc.txt"},
		{name: "bidi override", in: "invoice\u202Efdp.exe", want: "invoicefdp.exe"},
		{name: "empty", in: "", want: "attachment"},
		{name: "only dots", in: "...", want: "attachment"},
		{name: "unicode kept", in: "résumé.pdf", want: "résumé.pdf"},
		{name: "invalid utf8", in: "a\xffb.txt", want: "a_b.txt"},
		{name: "long", in: strings.Repeat("a", 400), want: strings.Repeat("a", 150)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := handler.SafeFilename(tt.in); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
