package service

import "testing"

func TestSniffPreviewType(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{name: "png", data: []byte("\x89PNG\r\n\x1a\n"), want: "image/png"},
		{name: "pdf", data: []byte("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n"), want: "application/pdf"},
		{name: "pdf magic not at start", data: []byte("x%PDF-1.7"), want: PlainTextType},
		{name: "mp4", data: []byte("\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom"), want: "video/mp4"},
		{name: "webm", data: []byte("\x1a\x45\xdf\xa3\x01\x00\x00\x00"), want: "video/webm"},
		{name: "ogg", data: []byte("OggS\x00\x02\x00\x00"), want: "application/ogg"},
		{name: "mp3", data: []byte("ID3\x03\x00\x00\x00\x00\x00\x00"), want: "audio/mpeg"},
		{name: "wav", data: []byte("RIFF\x24\x00\x00\x00WAVEfmt "), want: "audio/wav"},
		{name: "plain text", data: []byte("hello, world\n"), want: PlainTextType},
		{name: "unicode text", data: []byte("résumé ✓\n"), want: PlainTextType},
		{name: "html", data: []byte("<!DOCTYPE html><html><script>alert(1)</script></html>"), want: PlainTextType},
		{name: "svg", data: []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`), want: PlainTextType},
		{name: "xml", data: []byte(`<?xml version="1.0"?><a/>`), want: PlainTextType},
		{name: "json", data: []byte(`{"a":1}`), want: PlainTextType},
		{name: "calendar", data: []byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n"), want: PlainTextType},
		{name: "nul byte", data: []byte("abc\x00def"), want: ""},
		{name: "invalid utf8", data: []byte("abc\xff\xfedef"), want: ""},
		{name: "zip", data: []byte("PK\x03\x04\x14\x00\x00\x00"), want: ""},
		{name: "empty", data: nil, want: PlainTextType},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SniffPreviewType(tt.data); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
