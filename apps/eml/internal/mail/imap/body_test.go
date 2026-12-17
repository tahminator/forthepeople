package imap

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

const multipartMessage = "Message-ID: <mp@example.org>\r\n" +
	"From: Alice <alice@example.org>\r\n" +
	"Subject: Files\r\n" +
	"MIME-Version: 1.0\r\n" +
	"Content-Type: multipart/mixed; boundary=outer\r\n\r\n" +
	"--outer\r\n" +
	"Content-Type: multipart/alternative; boundary=inner\r\n\r\n" +
	"--inner\r\n" +
	"Content-Type: text/plain; charset=iso-8859-1\r\n" +
	"Content-Transfer-Encoding: quoted-printable\r\n\r\n" +
	"Caf=E9 plain\r\n" +
	"--inner\r\n" +
	"Content-Type: text/html; charset=utf-8\r\n\r\n" +
	"<p>Caf\xc3\xa9 html</p>\r\n" +
	"--inner--\r\n" +
	"--outer\r\n" +
	"Content-Type: image/png; name=logo.png\r\n" +
	"Content-Disposition: inline; filename=logo.png\r\n" +
	"Content-ID: <logo@example.org>\r\n" +
	"Content-Transfer-Encoding: base64\r\n\r\n" +
	"aGVsbG8=\r\n" +
	"--outer\r\n" +
	"Content-Type: application/pdf\r\n" +
	"Content-Disposition: attachment; filename=\"report.pdf\"\r\n" +
	"Content-Transfer-Encoding: base64\r\n\r\n" +
	"UERGIGJ5dGVz\r\n" +
	"--outer--\r\n"

func multipartRef() mail.MessageRef {
	return mail.MessageRef{ExternalID: "mp@example.org", Folders: []mail.FolderMembership{membership("INBOX", 1)}}
}

func TestBodyAndAttachments(t *testing.T) {
	h := newHarness(t)

	h.add(t, "INBOX", multipartMessage, base)

	body, err := h.provider.Body(context.Background(), h.account, multipartRef())
	if err != nil {
		t.Fatal(err)
	}

	if body.Text == nil || strings.TrimSpace(*body.Text) != "Café plain" {
		t.Fatalf("text %v", body.Text)
	}

	if body.HTML == nil || strings.TrimSpace(*body.HTML) != "<p>Café html</p>" {
		t.Fatalf("html %v", body.HTML)
	}

	if len(body.Attachments) != 2 {
		t.Fatalf("attachments %+v", body.Attachments)
	}

	logo, report := body.Attachments[0], body.Attachments[1]

	if logo.ExternalID != "2" || logo.Filename != "logo.png" || logo.MIMEType != "image/png" || !logo.IsInline ||
		logo.ContentID == nil || *logo.ContentID != "logo@example.org" || logo.SizeBytes != 5 {
		t.Fatalf("logo %+v", logo)
	}

	if report.ExternalID != "3" || report.Filename != "report.pdf" || report.IsInline || report.ContentID != nil {
		t.Fatalf("report %+v", report)
	}

	content, err := h.provider.Attachment(context.Background(), h.account, multipartRef(), "3")
	if err != nil {
		t.Fatal(err)
	}

	if string(content) != "PDF bytes" {
		t.Fatalf("content %q", content)
	}

	if _, err := h.provider.Attachment(context.Background(), h.account, multipartRef(), "9"); !errors.Is(err, mail.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestBodySinglePart(t *testing.T) {
	h := newHarness(t)

	h.add(t, "INBOX", plainMessage("one@example.org", "One", "just text"), base)

	ref := mail.MessageRef{Folders: []mail.FolderMembership{membership("INBOX", 1)}}

	body, err := h.provider.Body(context.Background(), h.account, ref)
	if err != nil {
		t.Fatal(err)
	}

	if body.Text == nil || body.HTML != nil || len(body.Attachments) != 0 {
		t.Fatalf("body %+v", body)
	}
}

func TestBodyMissingMessage(t *testing.T) {
	h := newHarness(t)

	ref := mail.MessageRef{Folders: []mail.FolderMembership{membership("INBOX", 42)}}

	if _, err := h.provider.Body(context.Background(), h.account, ref); !errors.Is(err, mail.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestSyncListsAttachments(t *testing.T) {
	h := newHarness(t)

	h.add(t, "INBOX", multipartMessage, base)

	sink := &recordingSink{}

	if _, err := h.provider.Sync(context.Background(), h.account, mail.SyncRequest{Since: base.AddDate(0, 0, -1), Max: 10}, sink); err != nil {
		t.Fatal(err)
	}

	if len(sink.messages) != 1 || len(sink.messages[0].Attachments) != 2 || sink.messages[0].Attachments[1].ExternalID != "3" {
		t.Fatalf("got %+v", sink.messages)
	}

	if sink.messages[0].Snippet != "Café plain" {
		t.Fatalf("snippet %q", sink.messages[0].Snippet)
	}
}

func TestBodyCalendarICS(t *testing.T) {
	const ics = "BEGIN:VCALENDAR\r\nMETHOD:REQUEST\r\nBEGIN:VEVENT\r\nSUMMARY:Weekly Sync\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"

	raw := "Message-ID: <cal@example.org>\r\n" +
		"From: Alice <alice@example.org>\r\n" +
		"Subject: Invitation: Weekly Sync\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=calmix\r\n\r\n" +
		"--calmix\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n\r\n" +
		"You are invited.\r\n" +
		"--calmix\r\n" +
		"Content-Type: text/calendar; charset=utf-8; method=REQUEST\r\n" +
		"Content-Disposition: attachment; filename=\"invite.ics\"\r\n\r\n" +
		ics +
		"--calmix--\r\n"

	h := newHarness(t)
	h.add(t, "INBOX", raw, base)

	ref := mail.MessageRef{ExternalID: "cal@example.org", Folders: []mail.FolderMembership{membership("INBOX", 1)}}

	body, err := h.provider.Body(context.Background(), h.account, ref)
	if err != nil {
		t.Fatal(err)
	}

	if body.CalendarICS == nil || strings.TrimSpace(*body.CalendarICS) != strings.TrimSpace(ics) {
		t.Fatalf("calendarICS = %v", body.CalendarICS)
	}

	if len(body.Attachments) != 1 || body.Attachments[0].Filename != "invite.ics" || body.Attachments[0].SizeBytes != int64(len(ics)-2) {
		t.Fatalf("attachments = %+v", body.Attachments)
	}
}

func TestParseBodyListUnsubscribe(t *testing.T) {
	raw := "From: news@example.org\r\nList-Unsubscribe: <mailto:leave@example.org?subject=stop>,\r\n <https://example.org/u>\r\nContent-Type: text/plain\r\n\r\nhello\r\n"

	body, err := parseBody([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}

	list := body.Unsubscribe
	if list == nil || list.OneClickURL != nil || list.Mail == nil || list.Mail.Address != "leave@example.org" || list.Mail.Subject != "stop" || list.URL == nil || *list.URL != "https://example.org/u" {
		t.Fatalf("unsubscribe = %+v", list)
	}

	plain, err := parseBody([]byte("Content-Type: text/plain\r\n\r\nhello\r\n"))
	if err != nil || plain.Unsubscribe != nil {
		t.Fatalf("plain unsubscribe = %+v err = %v", plain.Unsubscribe, err)
	}
}
