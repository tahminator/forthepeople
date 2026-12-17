package gmail

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"testing"

	gmailapi "google.golang.org/api/gmail/v1"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

func encoded(value string) string {
	return base64.URLEncoding.EncodeToString([]byte(value))
}

func headers(pairs ...string) []*gmailapi.MessagePartHeader {
	var list []*gmailapi.MessagePartHeader

	for i := 0; i+1 < len(pairs); i += 2 {
		list = append(list, &gmailapi.MessagePartHeader{Name: pairs[i], Value: pairs[i+1]})
	}

	return list
}

func nestedMessage() *gmailapi.Message {
	return &gmailapi.Message{
		Id: "m1",
		Payload: &gmailapi.MessagePart{
			MimeType: "multipart/mixed",
			Headers:  headers("List-Unsubscribe", "<https://list.example.com/u>", "List-Unsubscribe-Post", "List-Unsubscribe=One-Click"),
			Parts: []*gmailapi.MessagePart{
				{
					PartId:   "0",
					MimeType: "multipart/related",
					Parts: []*gmailapi.MessagePart{
						{
							PartId:   "0.0",
							MimeType: "multipart/alternative",
							Parts: []*gmailapi.MessagePart{
								{
									PartId:   "0.0.0",
									MimeType: "text/plain",
									Headers:  headers("Content-Type", "text/plain; charset=iso-8859-1"),
									Body:     &gmailapi.MessagePartBody{Data: base64.URLEncoding.EncodeToString([]byte("caf\xe9"))},
								},
								{
									PartId:   "0.0.1",
									MimeType: "text/html",
									Headers:  headers("Content-Type", "text/html; charset=utf-8"),
									Body:     &gmailapi.MessagePartBody{AttachmentId: "big-html", Size: 30},
								},
							},
						},
						{
							PartId:   "0.1",
							MimeType: "image/png",
							Headers:  headers("Content-ID", "<logo@example.com>"),
							Body:     &gmailapi.MessagePartBody{AttachmentId: "logo", Size: 3},
						},
					},
				},
				{
					PartId:   "1",
					MimeType: "application/pdf",
					Filename: "report.pdf",
					Headers:  headers("Content-Disposition", `attachment; filename="report.pdf"`),
					Body:     &gmailapi.MessagePartBody{AttachmentId: "pdf", Size: 5},
				},
			},
		},
	}
}

func serveNested(fake *fakeGmail) {
	serveMessages(fake, map[string]*gmailapi.Message{"m1": nestedMessage()})

	fake.handle("GET /gmail/v1/users/me/messages/m1/attachments/{id}", func(w http.ResponseWriter, r *http.Request) {
		data := map[string]string{"big-html": `<p><img src="cid:logo@example.com"></p>`, "logo": "png", "pdf": "%PDF-"}[r.PathValue("id")]
		writeJSON(w, gmailapi.MessagePartBody{Data: encoded(data)})
	})
}

func TestBody(t *testing.T) {
	fake := newFakeGmail()
	serveNested(fake)

	body, err := fake.provider(t).Body(context.Background(), mail.Account{}, mail.MessageRef{ExternalID: "m1"})
	if err != nil {
		t.Fatalf("Body: %v", err)
	}

	if body.Text == nil || *body.Text != "café" {
		t.Fatalf("text = %v", body.Text)
	}

	if body.HTML == nil || *body.HTML != `<p><img src="cid:logo@example.com"></p>` {
		t.Fatalf("html = %v", body.HTML)
	}

	if len(body.Attachments) != 2 {
		t.Fatalf("attachments = %+v", body.Attachments)
	}

	logo, pdf := body.Attachments[0], body.Attachments[1]

	if body.Unsubscribe == nil || body.Unsubscribe.OneClickURL == nil || *body.Unsubscribe.OneClickURL != "https://list.example.com/u" {
		t.Fatalf("unsubscribe = %+v", body.Unsubscribe)
	}

	if logo.ExternalID != "0.1" || !logo.IsInline || logo.ContentID == nil || *logo.ContentID != "logo@example.com" || logo.SizeBytes != 3 {
		t.Fatalf("inline attachment = %+v", logo)
	}

	if pdf.ExternalID != "1" || pdf.IsInline || pdf.Filename != "report.pdf" || pdf.MIMEType != "application/pdf" {
		t.Fatalf("attachment = %+v", pdf)
	}
}

func TestAttachment(t *testing.T) {
	fake := newFakeGmail()
	serveNested(fake)

	tests := []struct {
		name string
		id   string
		want string
		err  error
	}{
		{name: "file", id: "1", want: "%PDF-"},
		{name: "inline image", id: "0.1", want: "png"},
		{name: "missing part", id: "9", err: mail.ErrNotFound},
		{name: "multipart part", id: "0", err: mail.ErrNotFound},
	}

	provider := fake.provider(t)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data, err := provider.Attachment(context.Background(), mail.Account{}, mail.MessageRef{ExternalID: "m1"}, test.id)
			if !errors.Is(err, test.err) {
				t.Fatalf("err = %v, want %v", err, test.err)
			}

			if string(data) != test.want {
				t.Fatalf("data = %q, want %q", data, test.want)
			}
		})
	}
}

func TestBodyNotFound(t *testing.T) {
	fake := newFakeGmail()
	serveMessages(fake, nil)

	_, err := fake.provider(t).Body(context.Background(), mail.Account{}, mail.MessageRef{ExternalID: "missing"})
	if !errors.Is(err, mail.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestBodyCalendarICS(t *testing.T) {
	const ics = "BEGIN:VCALENDAR\r\nMETHOD:REQUEST\r\nBEGIN:VEVENT\r\nSUMMARY:Design Review\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"

	fake := newFakeGmail()
	serveMessages(fake, map[string]*gmailapi.Message{
		"cal1": {
			Id: "cal1",
			Payload: &gmailapi.MessagePart{
				MimeType: "multipart/mixed",
				Parts: []*gmailapi.MessagePart{
					{
						PartId:   "0",
						MimeType: "text/plain",
						Body:     &gmailapi.MessagePartBody{Data: encoded("See invite")},
					},
					{
						PartId:   "1",
						MimeType: "application/ics",
						Filename: "invite.ics",
						Headers:  headers("Content-Disposition", `attachment; filename="invite.ics"`),
						Body:     &gmailapi.MessagePartBody{AttachmentId: "ics-att", Size: int64(len(ics))},
					},
				},
			},
		},
	})

	fake.handle("GET /gmail/v1/users/me/messages/cal1/attachments/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") != "ics-att" {
			http.NotFound(w, r)
			return
		}

		writeJSON(w, gmailapi.MessagePartBody{Data: encoded(ics)})
	})

	body, err := fake.provider(t).Body(context.Background(), mail.Account{}, mail.MessageRef{ExternalID: "cal1"})
	if err != nil {
		t.Fatalf("Body: %v", err)
	}

	if body.CalendarICS == nil || *body.CalendarICS != ics {
		t.Fatalf("calendarICS = %v, want %q", body.CalendarICS, ics)
	}

	if len(body.Attachments) != 1 || body.Attachments[0].Filename != "invite.ics" {
		t.Fatalf("attachments = %+v", body.Attachments)
	}
}
