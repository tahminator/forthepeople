package main

import (
	"go/token"
	"strings"
	"testing"
)

func TestCheckFile(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		source string
		want   []string
	}{
		{
			name: "provider sets a Bcc header",
			path: "internal/mail/imap/send.go",
			source: `package imap
func f(h Header, list string) { h.Set("Bcc", list) }`,
			want: []string{"only internal/mail/mime may name the Bcc header"},
		},
		{
			name: "textproto header adds a lowercase bcc",
			path: "internal/mail/gmail/send.go",
			source: `package gmail
func f(h textproto.Header, list string) { h.Add("bcc", list) }`,
			want: []string{"only internal/mail/mime may name the Bcc header"},
		},
		{
			name: "service sets a Bcc address list",
			path: "internal/service/draft.go",
			source: `package service
func f(h mail.Header, list []*mail.Address) { h.SetAddressList("BCC", list) }`,
			want: []string{"only internal/mail/mime may name the Bcc header"},
		},
		{
			name: "raw Bcc header line",
			path: "internal/mail/imap/send.go",
			source: `package imap
func f(w io.Writer, list string) { fmt.Fprintf(w, "Bcc: %s\r\n", list) }`,
			want: []string{"only internal/mail/mime may write a Bcc header line"},
		},
		{
			name: "mime builder writes Bcc",
			path: "internal/mail/mime/build.go",
			source: `package mime
func f(h mail.Header, list []*mail.Address) { h.SetAddressList("Bcc", list) }`,
		},
		{
			name: "field named Bcc",
			path: "internal/service/draft.go",
			source: `package service
func f(d Draft) []Address { return append(d.To, d.Bcc...) }`,
		},
		{
			name: "other headers",
			path: "internal/mail/imap/send.go",
			source: `package imap
func f(h Header, list string) { h.Set("Cc", list); h.Set("X-Bcc-Count", list) }`,
		},
		{
			name: "json tag",
			path: "internal/handler/draft_types.go",
			source: `package handler
type Draft struct { Bcc []Address ` + "`json:\"bcc\"`" + ` }`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			found, err := checkFile(token.NewFileSet(), test.path, []byte(test.source))
			if err != nil {
				t.Fatalf("checkFile: %v", err)
			}

			if len(found) != len(test.want) {
				t.Fatalf("found %v, want %d violation(s)", found, len(test.want))
			}

			for i, want := range test.want {
				if !strings.Contains(found[i], want) {
					t.Fatalf("violation %q does not mention %q", found[i], want)
				}
			}
		})
	}
}

func TestRepositoryIsClean(t *testing.T) {
	found, err := check("../../apps/eml")
	if err != nil {
		t.Fatalf("check: %v", err)
	}

	if len(found) > 0 {
		t.Fatalf("violations:\n%s", strings.Join(found, "\n"))
	}
}
