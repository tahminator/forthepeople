package imap

import (
	"context"
	"strings"
	"testing"

	imapv2 "github.com/emersion/go-imap/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/snippet"
)

func TestDecodeSnippetIgnoresHeadAndOfficePixelsPerInch(t *testing.T) {
	part := &imapv2.BodyStructureSinglePart{
		Type:    "text",
		Subtype: "html",
	}

	raw := `<!doctype html><html><head><style>body { color: #111; }</style><!--[if gte mso 9]><xml><o:OfficeDocumentSettings><o:AllowPNG/><o:PixelsPerInch>96</o:PixelsPerInch></o:OfficeDocumentSettings></xml><![endif]--></head><body><p>Hello&nbsp;world&#8204;</p></body></html>`
	got, _ := snippet.Clean(decodeSnippet([]byte(raw), part))
	want := "Hello world"

	if got != want {
		t.Fatalf("decodeSnippet = %q, want %q", got, want)
	}
}

func TestDecodeSnippetDropsBareOffice96(t *testing.T) {
	part := &imapv2.BodyStructureSinglePart{
		Type:    "text",
		Subtype: "html",
	}

	raw := `<xml><o:OfficeDocumentSettings><o:PixelsPerInch>96</o:PixelsPerInch></o:OfficeDocumentSettings></xml><p>&#8204;&nbsp;</p>`
	got, _ := snippet.Clean(decodeSnippet([]byte(raw), part))

	if got != "" {
		t.Fatalf("decodeSnippet = %q, want empty", got)
	}
}

func alternativeMessage(id, plain, html string) string {
	return "Message-ID: <" + id + ">\r\n" +
		"From: Shop <news@shop.example.com>\r\n" +
		"Subject: News\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: multipart/alternative; boundary=alt\r\n\r\n" +
		"--alt\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n\r\n" +
		plain + "\r\n" +
		"--alt\r\n" +
		"Content-Type: text/html; charset=utf-8\r\n\r\n" +
		html + "\r\n" +
		"--alt--\r\n"
}

func TestSyncSnippetFallsBackToHTML(t *testing.T) {
	h := newHarness(t)

	bigHead := "<html><head><style>" + strings.Repeat(".a{color:red}", 2000) + "</style></head><body><p>Your ride receipt</p></body></html>"

	h.add(t, "INBOX", alternativeMessage("empty@example.org", "", "<p>Order shipped</p>"), base)
	h.add(t, "INBOX", alternativeMessage("links@example.org", "https://shop.example.com/track?id=1", "<p>Track your package</p>"), base)
	h.add(t, "INBOX", alternativeMessage("plain@example.org", "Plain wins (https://shop.example.com)", "<p>HTML loses</p>"), base)
	h.add(t, "INBOX", "Message-ID: <head@example.org>\r\nFrom: Lyft <no-reply@lyftmail.com>\r\nSubject: Receipt\r\nContent-Type: text/html; charset=utf-8\r\n\r\n"+bigHead+"\r\n", base)
	h.add(t, "INBOX", "Message-ID: <link@example.org>\r\nFrom: Bob <bob@example.org>\r\nSubject: Look\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nhttps://youtu.be/abc\r\n", base)

	sink := &recordingSink{}

	if _, err := h.provider.Sync(context.Background(), h.account, mail.SyncRequest{Since: base.AddDate(0, 0, -1), Max: 10}, sink); err != nil {
		t.Fatal(err)
	}

	got := map[string]string{}

	for _, message := range sink.messages {
		got[message.ExternalID] = message.Snippet
	}

	want := map[string]string{
		"empty@example.org": "Order shipped",
		"links@example.org": "Track your package",
		"plain@example.org": "Plain wins",
		"head@example.org":  "Your ride receipt",
		"link@example.org":  "https://youtu.be/abc",
	}

	for id, preview := range want {
		if got[id] != preview {
			t.Errorf("%s snippet = %q, want %q", id, got[id], preview)
		}
	}
}
