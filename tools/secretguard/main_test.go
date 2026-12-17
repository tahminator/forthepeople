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
			name: "handler reveals a secret",
			path: "apps/eml/internal/handler/mailbox.go",
			source: `package handler
func f(input Input) { use(input.Body.Password.Reveal()) }`,
			want: []string{"only internal/service, internal/secret and provider packages may call Reveal"},
		},
		{
			name: "cal client reveals a token",
			path: "apps/eml/internal/cal/client.go",
			source: `package cal
func f(t Token) { use(t.Reveal()) }`,
		},
		{
			name: "calendar provider reveals a token",
			path: "apps/cal/internal/calendar/google/oauth.go",
			source: `package google
func f(t Token) { use(t.Reveal()) }`,
		},
		{
			name: "handler forwards a secret",
			path: "apps/eml/internal/handler/mailbox.go",
			source: `package handler
func f(input Input) { use(input.Body.Password) }`,
		},
		{
			name: "service reveals a secret",
			path: "apps/eml/internal/service/mailbox.go",
			source: `package service
func f(settings Settings) { use(settings.Password.Reveal()) }`,
		},
		{
			name: "handler maps a ciphertext",
			path: "apps/eml/internal/handler/mailbox_types.go",
			source: `package handler
func f(m Mailbox) Out { return Out{Token: m.RefreshTokenCiphertext} }`,
			want: []string{"RefreshTokenCiphertext is only for the service and repository layers"},
		},
		{
			name: "repository stores a ciphertext",
			path: "apps/eml/internal/repository/postgres/mailbox.go",
			source: `package postgres
func f(c Credentials) { use(c.PasswordCiphertext) }`,
		},
		{
			name: "service logs a password",
			path: "apps/eml/internal/service/mailbox.go",
			source: `package service
func f(ctx Context, s Settings) { slog.WarnContext(ctx, "verify", "password", s.Password) }`,
			want: []string{"never log Password"},
		},
		{
			name: "logger logs a revealed token",
			path: "apps/eml/internal/mail/gmail/oauth.go",
			source: `package gmail
func f(logger *slog.Logger, t Token) { logger.Info("token", "value", t.Reveal()) }`,
			want: []string{"never log a revealed secret"},
		},
		{
			name: "log a local token variable",
			path: "apps/eml/internal/service/mailbox.go",
			source: `package service
func f(token string) { slog.Info("revoke", "token", token) }`,
			want: []string{"never log token"},
		},
		{
			name: "log a mailbox id",
			path: "apps/eml/internal/service/mailbox.go",
			source: `package service
func f(ctx Context, m Mailbox, err error) { slog.WarnContext(ctx, "revoke", "mailbox", m.ID, "err", err) }`,
		},
		{
			name: "fmt errors are not logs",
			path: "apps/eml/internal/service/mailbox.go",
			source: `package service
func f(s Settings) error { return fmt.Errorf("bad %s", s.Username) }`,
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
	found, err := check("../..")
	if err != nil {
		t.Fatalf("check: %v", err)
	}

	if len(found) > 0 {
		t.Fatalf("violations:\n%s", strings.Join(found, "\n"))
	}
}
