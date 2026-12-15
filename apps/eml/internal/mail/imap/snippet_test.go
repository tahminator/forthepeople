package imap

import (
	"testing"

	imapv2 "github.com/emersion/go-imap/v2"
)

func TestDecodeSnippetIgnoresHeadAndOfficePixelsPerInch(t *testing.T) {
	part := &imapv2.BodyStructureSinglePart{
		Type:    "text",
		Subtype: "html",
	}

	raw := `<!doctype html><html><head><style>body { color: #111; }</style><!--[if gte mso 9]><xml><o:OfficeDocumentSettings><o:AllowPNG/><o:PixelsPerInch>96</o:PixelsPerInch></o:OfficeDocumentSettings></xml><![endif]--></head><body><p>Hello&nbsp;world&#8204;</p></body></html>`
	got := decodeSnippet([]byte(raw), part)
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
	got := decodeSnippet([]byte(raw), part)

	if got != "" {
		t.Fatalf("decodeSnippet = %q, want empty", got)
	}
}
