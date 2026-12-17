package service

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/secret"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	gmailModify  = "https://www.googleapis.com/auth/gmail.modify"
	gmailSend    = "https://www.googleapis.com/auth/gmail.send"
	gmailCompose = "https://www.googleapis.com/auth/gmail.compose"
)

type memoryMailboxes struct {
	repository.MailboxRepository
	rows      []domain.Mailbox
	defaultID *uuid.UUID
}

func (m *memoryMailboxes) withDefault(mailbox domain.Mailbox) domain.Mailbox {
	mailbox.IsDefault = m.defaultID != nil && *m.defaultID == mailbox.ID

	return mailbox
}

func (m *memoryMailboxes) List(_ context.Context, userID uuid.UUID) ([]domain.Mailbox, error) {
	var mailboxes []domain.Mailbox

	for _, row := range m.rows {
		if row.UserID == userID {
			mailboxes = append(mailboxes, m.withDefault(row))
		}
	}

	slices.SortStableFunc(mailboxes, func(a, b domain.Mailbox) int {
		return cmp.Compare(a.Position, b.Position)
	})

	return mailboxes, nil
}

func (m *memoryMailboxes) Find(_ context.Context, userID, id uuid.UUID) (domain.Mailbox, error) {
	for _, row := range m.rows {
		if row.UserID == userID && row.ID == id {
			return m.withDefault(row), nil
		}
	}

	return domain.Mailbox{}, errs.ErrNotFound
}

func (m *memoryMailboxes) FindByEmail(_ context.Context, userID uuid.UUID, email string) (domain.Mailbox, error) {
	for _, row := range m.rows {
		if row.UserID == userID && strings.EqualFold(row.Email, email) {
			return m.withDefault(row), nil
		}
	}

	return domain.Mailbox{}, errs.ErrNotFound
}

func (m *memoryMailboxes) Create(ctx context.Context, userID uuid.UUID, mailbox domain.NewMailbox, limit int) (domain.Mailbox, error) {
	existing, _ := m.List(ctx, userID)
	if len(existing) >= limit {
		return domain.Mailbox{}, domain.ErrMailboxLimit
	}

	m.rows = append(m.rows, domain.Mailbox{
		ID:                     mailbox.ID,
		UserID:                 userID,
		Kind:                   mailbox.Kind,
		Email:                  mailbox.Email,
		Color:                  mailbox.Color,
		Status:                 domain.MailboxStatusActive,
		GoogleSub:              mailbox.Credentials.GoogleSub,
		RefreshTokenCiphertext: mailbox.Credentials.RefreshTokenCiphertext,
		IMAPHost:               mailbox.Credentials.IMAPHost,
		IMAPPort:               mailbox.Credentials.IMAPPort,
		IMAPSecurity:           mailbox.Credentials.IMAPSecurity,
		SMTPHost:               mailbox.Credentials.SMTPHost,
		SMTPPort:               mailbox.Credentials.SMTPPort,
		SMTPSecurity:           mailbox.Credentials.SMTPSecurity,
		Username:               mailbox.Credentials.Username,
		PasswordCiphertext:     mailbox.Credentials.PasswordCiphertext,
	})

	if m.defaultID == nil {
		m.defaultID = &mailbox.ID
	}

	return m.Find(ctx, userID, mailbox.ID)
}

func (m *memoryMailboxes) Reconnect(ctx context.Context, userID, id uuid.UUID, credentials domain.MailboxCredentials) (domain.Mailbox, error) {
	for i, row := range m.rows {
		if row.UserID != userID || row.ID != id {
			continue
		}

		row.Status = domain.MailboxStatusActive

		if credentials.RefreshTokenCiphertext != nil {
			row.RefreshTokenCiphertext = credentials.RefreshTokenCiphertext
		}

		if credentials.PasswordCiphertext != nil {
			row.PasswordCiphertext = credentials.PasswordCiphertext
		}

		if credentials.IMAPHost != nil {
			row.IMAPHost = credentials.IMAPHost
		}

		m.rows[i] = row

		return m.Find(ctx, userID, id)
	}

	return domain.Mailbox{}, errs.ErrNotFound
}

func (m *memoryMailboxes) Update(ctx context.Context, userID, id uuid.UUID, update domain.MailboxUpdate) (domain.Mailbox, error) {
	for i, row := range m.rows {
		if row.UserID != userID || row.ID != id {
			continue
		}

		if update.DisplayName != nil {
			row.DisplayName = update.DisplayName
		}

		if update.Color != nil {
			row.Color = *update.Color
		}

		if update.Position != nil {
			row.Position = *update.Position
		}

		m.rows[i] = row

		return m.Find(ctx, userID, id)
	}

	return domain.Mailbox{}, errs.ErrNotFound
}

func (m *memoryMailboxes) Reorder(_ context.Context, userID uuid.UUID, ids []uuid.UUID) error {
	positions := make(map[uuid.UUID]int, len(ids))

	for index, id := range ids {
		positions[id] = index
	}

	for index, row := range m.rows {
		if row.UserID != userID {
			continue
		}

		if pos, ok := positions[row.ID]; ok {
			row.Position = pos
			m.rows[index] = row
		}
	}

	return nil
}

func (m *memoryMailboxes) SetDefault(ctx context.Context, userID uuid.UUID, id *uuid.UUID) error {
	if id != nil {
		if _, err := m.Find(ctx, userID, *id); err != nil {
			return err
		}
	}

	m.defaultID = id

	return nil
}

func (m *memoryMailboxes) Delete(_ context.Context, userID, id uuid.UUID) error {
	before := len(m.rows)

	m.rows = slices.DeleteFunc(m.rows, func(row domain.Mailbox) bool {
		return row.UserID == userID && row.ID == id
	})

	if len(m.rows) == before {
		return errs.ErrNotFound
	}

	if m.defaultID != nil && *m.defaultID == id {
		m.defaultID = nil
	}

	return nil
}

type fakeGoogle struct {
	grant   mail.GoogleGrant
	err     error
	hints   []string
	revoked []string
}

func (f *fakeGoogle) AuthCodeURL(state, _, _, loginHint string) string {
	f.hints = append(f.hints, loginHint)

	return "https://accounts.google.com/o/oauth2/auth?state=" + state
}

func (f *fakeGoogle) Exchange(context.Context, string, string, string) (mail.GoogleGrant, error) {
	return f.grant, f.err
}

func (f *fakeGoogle) Revoke(_ context.Context, refreshToken secret.String) error {
	f.revoked = append(f.revoked, refreshToken.Reveal())

	return nil
}

func (f *fakeGoogle) RequiredScopes() []string {
	return []string{gmailModify, gmailSend, gmailCompose}
}

type fakeProvider struct {
	err      error
	accounts []mail.Account
}

func (f *fakeProvider) Verify(_ context.Context, account mail.Account) (mail.Identity, error) {
	f.accounts = append(f.accounts, account)

	return mail.Identity{Email: account.Email}, f.err
}

type mailboxFixture struct {
	service *MailboxService
	repo    *memoryMailboxes
	google  *fakeGoogle
	gmail   *fakeProvider
	imap    *fakeProvider
	limits  *fakeRateLimits
	sealer  *encryption.Cipher
	user    users.User
}

func newMailboxFixture(t *testing.T) *mailboxFixture {
	t.Helper()

	sealer, err := encryption.New([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}

	f := &mailboxFixture{
		repo:   &memoryMailboxes{},
		google: &fakeGoogle{},
		gmail:  &fakeProvider{},
		imap:   &fakeProvider{},
		limits: &fakeRateLimits{hit: ratelimit.Hit{Hits: 1}},
		sealer: sealer,
		user:   users.User{ID: uuid.New(), Email: "me@example.com"},
	}

	limiter := ratelimit.NewLimiter(f.limits)

	f.service = NewMailboxService(f.repo, sealer, f.google, MailboxProviders{Google: f.gmail, IMAP: f.imap}, nil, limiter)

	return f
}

func (f *mailboxFixture) fill(t *testing.T, count int) {
	t.Helper()

	for i := range count {
		_, err := f.repo.Create(t.Context(), f.user.ID, domain.NewMailbox{
			ID:    uuid.New(),
			Kind:  domain.MailboxKindIMAP,
			Email: "box" + string(rune('a'+i)) + "@example.com",
			Color: domain.MailboxColorBlue,
		}, domain.MailboxLimit)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func googleCallback() GoogleMailboxCallback {
	pending := session.PendingLogin{State: "state", Nonce: "nonce", Verifier: "verifier"}

	return GoogleMailboxCallback{Code: "code", State: "state", Pending: pending}
}

func validGrant(email string) mail.GoogleGrant {
	return mail.GoogleGrant{
		Subject:       "sub-" + email,
		Email:         email,
		EmailVerified: true,
		RefreshToken:  secret.New("refresh-" + email),
		Scopes:        []string{"openid", "email", gmailModify, gmailSend, gmailCompose},
	}
}

func imapSettings(email string) domain.IMAPSettings {
	return domain.IMAPSettings{
		Email:    email,
		Password: secret.New("app-password"),
		IMAP:     domain.ServerSettings{Host: "IMAP.Example.com ", Port: 993, Security: domain.ConnectionSecurityTLS},
		SMTP:     domain.ServerSettings{Host: "smtp.example.com", Port: 587, Security: domain.ConnectionSecurityStartTLS},
	}
}

func TestFinishGoogleAddsEncryptedMailbox(t *testing.T) {
	f := newMailboxFixture(t)
	f.google.grant = validGrant("Ada@gmail.com")

	mailbox, err := f.service.FinishGoogle(t.Context(), f.user, googleCallback())
	if err != nil {
		t.Fatalf("FinishGoogle: %v", err)
	}

	if mailbox.Kind != domain.MailboxKindGoogle || mailbox.Email != "Ada@gmail.com" || !mailbox.IsDefault || mailbox.Color != domain.MailboxColorBlue {
		t.Fatalf("mailbox = %+v", mailbox)
	}

	ciphertext := *mailbox.RefreshTokenCiphertext

	if strings.Contains(ciphertext, "refresh-") {
		t.Fatal("refresh token stored in plain text")
	}

	plain, err := f.sealer.DecryptBound(ciphertext, secretContext(f.user.ID, mailbox.ID, columnRefreshToken))
	if err != nil || plain != "refresh-Ada@gmail.com" {
		t.Fatalf("decrypt = %q, %v", plain, err)
	}

	if _, err := f.sealer.DecryptBound(ciphertext, secretContext(uuid.New(), mailbox.ID, columnRefreshToken)); err == nil {
		t.Fatal("ciphertext opened for another user")
	}

	if len(f.gmail.accounts) != 1 || f.gmail.accounts[0].RefreshToken.Reveal() != "refresh-Ada@gmail.com" {
		t.Fatalf("verified %v", f.gmail.accounts)
	}
}

func TestFinishGoogleMapsVerifyErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want error
	}{
		{name: "admin policy", err: mail.ErrAdminPolicy, want: ErrAdminPolicy},
		{name: "unavailable", err: mail.ErrUnavailable, want: errs.ErrUnavailable},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			f := newMailboxFixture(t)
			f.google.grant = validGrant("ada@company.com")
			f.gmail.err = test.err

			if _, err := f.service.FinishGoogle(t.Context(), f.user, googleCallback()); !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}
		})
	}
}

func TestFinishGoogleRefusals(t *testing.T) {
	tests := []struct {
		name    string
		grant   func(mail.GoogleGrant) mail.GoogleGrant
		pending func(GoogleMailboxCallback) GoogleMailboxCallback
		full    bool
		want    error
		revoked bool
	}{
		{
			name: "state mismatch",
			pending: func(c GoogleMailboxCallback) GoogleMailboxCallback {
				c.State = "other"

				return c
			},
			want: session.ErrInvalidState,
		},
		{
			name: "unticked gmail scope",
			grant: func(g mail.GoogleGrant) mail.GoogleGrant {
				g.Scopes = []string{"openid", gmailModify, gmailSend}

				return g
			},
			want: ErrGoogleScopes,
		},
		{
			name: "unverified email",
			grant: func(g mail.GoogleGrant) mail.GoogleGrant {
				g.EmailVerified = false

				return g
			},
			want: ErrGoogleUnverified,
		},
		{name: "limit reached", full: true, want: domain.ErrMailboxLimit, revoked: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			f := newMailboxFixture(t)
			f.google.grant = validGrant("ada@gmail.com")

			if test.grant != nil {
				f.google.grant = test.grant(f.google.grant)
			}

			if test.full {
				f.fill(t, domain.MailboxLimit)
			}

			callback := googleCallback()

			if test.pending != nil {
				callback = test.pending(callback)
			}

			_, err := f.service.FinishGoogle(t.Context(), f.user, callback)
			if !errors.Is(err, test.want) {
				t.Fatalf("err = %v, want %v", err, test.want)
			}

			if test.revoked != (len(f.google.revoked) == 1) {
				t.Fatalf("revoked %v, want revoked %v", f.google.revoked, test.revoked)
			}
		})
	}
}

func TestFinishGoogleReconnectsExistingAddress(t *testing.T) {
	f := newMailboxFixture(t)
	f.google.grant = validGrant("ada@gmail.com")

	first, err := f.service.FinishGoogle(t.Context(), f.user, googleCallback())
	if err != nil {
		t.Fatal(err)
	}

	f.fill(t, domain.MailboxLimit-1)
	f.google.grant = validGrant("ADA@gmail.com")
	f.google.grant.RefreshToken = secret.New("second-token")

	second, err := f.service.FinishGoogle(t.Context(), f.user, googleCallback())
	if err != nil {
		t.Fatalf("reconnect at the limit: %v", err)
	}

	if second.ID != first.ID || len(f.repo.rows) != domain.MailboxLimit {
		t.Fatalf("reconnect created a new mailbox: %v rows", len(f.repo.rows))
	}

	plain, _ := f.sealer.DecryptBound(*second.RefreshTokenCiphertext, secretContext(f.user.ID, first.ID, columnRefreshToken))
	if plain != "second-token" {
		t.Fatalf("token = %q, want the new one", plain)
	}
}

func TestStartGoogleChecksLimit(t *testing.T) {
	f := newMailboxFixture(t)
	f.fill(t, domain.MailboxLimit)

	if _, err := f.service.StartGoogle(t.Context(), f.user, nil, "new@gmail.com"); !errors.Is(err, domain.ErrMailboxLimit) {
		t.Fatalf("new address at limit: err = %v", err)
	}

	if _, err := f.service.StartGoogle(t.Context(), f.user, nil, "boxa@example.com"); err != nil {
		t.Fatalf("existing address at limit: %v", err)
	}

	id := f.repo.rows[2].ID

	start, err := f.service.StartGoogle(t.Context(), f.user, &id, "ignored@example.com")
	if err != nil {
		t.Fatal(err)
	}

	if start.Pending.State == "" || f.google.hints[len(f.google.hints)-1] != "boxc@example.com" {
		t.Fatalf("reconnect hint = %v", f.google.hints)
	}

	other := uuid.New()

	if _, err := f.service.StartGoogle(t.Context(), users.User{ID: uuid.New()}, &id, ""); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("another user's mailbox: err = %v", err)
	}

	if _, err := f.service.StartGoogle(t.Context(), f.user, &other, ""); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("unknown mailbox: err = %v", err)
	}
}

func TestAddIMAP(t *testing.T) {
	f := newMailboxFixture(t)

	mailbox, err := f.service.AddIMAP(t.Context(), f.user, imapSettings("me@custom.example"))
	if err != nil {
		t.Fatalf("AddIMAP: %v", err)
	}

	if *mailbox.IMAPHost != "imap.example.com" || *mailbox.Username != "me@custom.example" {
		t.Fatalf("mailbox = %+v", mailbox)
	}

	plain, err := f.sealer.DecryptBound(*mailbox.PasswordCiphertext, secretContext(f.user.ID, mailbox.ID, columnPassword))
	if err != nil || plain != "app-password" {
		t.Fatalf("password = %q, %v", plain, err)
	}

	if len(f.imap.accounts) != 1 || f.imap.accounts[0].Password.Reveal() != "app-password" {
		t.Fatalf("verified %v", f.imap.accounts)
	}

	if len(f.limits.hits) != 1 || f.limits.hits[0] != "mailbox_test:"+f.user.ID.String() {
		t.Fatalf("rate limit hits = %v", f.limits.hits)
	}
}

func TestAddIMAPRefusals(t *testing.T) {
	tests := []struct {
		name     string
		settings func(domain.IMAPSettings) domain.IMAPSettings
		verify   error
		hits     int
		full     bool
		want     error
		message  string
	}{
		{
			name: "plain text security",
			settings: func(s domain.IMAPSettings) domain.IMAPSettings {
				s.SMTP.Security = "none"

				return s
			},
			want:    errs.ErrInvalid,
			message: "TLS or STARTTLS",
		},
		{
			name: "missing password",
			settings: func(s domain.IMAPSettings) domain.IMAPSettings {
				s.Password = secret.New("")

				return s
			},
			want:    errs.ErrInvalid,
			message: "password",
		},
		{
			name: "host with a port",
			settings: func(s domain.IMAPSettings) domain.IMAPSettings {
				s.IMAP.Host = "imap.example.com:993"

				return s
			},
			want: errs.ErrInvalid,
		},
		{
			name:    "wrong password",
			verify:  mail.ErrReauthRequired,
			want:    errs.ErrInvalid,
			message: "rejected",
		},
		{
			name:    "server unreachable",
			verify:  mail.ErrUnavailable,
			want:    errs.ErrInvalid,
			message: "could not connect",
		},
		{name: "throttled", hits: 6, want: errs.ErrThrottled},
		{name: "limit reached", full: true, want: domain.ErrMailboxLimit},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			f := newMailboxFixture(t)
			if test.verify != nil {
				f.imap.err = verifyErr(test.verify)
			}

			if test.hits > 0 {
				f.limits.hit = ratelimit.Hit{Hits: test.hits, RetryAfter: time.Minute}
			}

			if test.full {
				f.fill(t, domain.MailboxLimit)
			}

			settings := imapSettings("me@custom.example")

			if test.settings != nil {
				settings = test.settings(settings)
			}

			_, err := f.service.AddIMAP(t.Context(), f.user, settings)
			if !errors.Is(err, test.want) {
				t.Fatalf("err = %v, want %v", err, test.want)
			}

			if test.message != "" && !strings.Contains(err.Error(), test.message) {
				t.Fatalf("err = %v, want it to mention %q", err, test.message)
			}

			if strings.Contains(err.Error(), "app-password") {
				t.Fatal("error leaked the password")
			}

			if len(f.repo.rows) != map[bool]int{true: domain.MailboxLimit, false: 0}[test.full] {
				t.Fatalf("saved %d mailboxes after a refusal", len(f.repo.rows))
			}
		})
	}
}

func verifyErr(sentinel error) error {
	if errors.Is(sentinel, mail.ErrReauthRequired) {
		return fmt.Errorf("%w: the IMAP server rejected the username or password", mail.ErrReauthRequired)
	}

	return fmt.Errorf("%w: IMAP server imap.example.com:993: could not connect", mail.ErrUnavailable)
}

func TestAddIMAPKindMismatch(t *testing.T) {
	f := newMailboxFixture(t)
	f.google.grant = validGrant("me@company.example")

	if _, err := f.service.FinishGoogle(t.Context(), f.user, googleCallback()); err != nil {
		t.Fatal(err)
	}

	if _, err := f.service.AddIMAP(t.Context(), f.user, imapSettings("Me@company.example")); !errors.Is(err, ErrKindMismatch) {
		t.Fatalf("err = %v, want ErrKindMismatch", err)
	}
}

func TestUpdatePasswordReencrypts(t *testing.T) {
	f := newMailboxFixture(t)

	mailbox, err := f.service.AddIMAP(t.Context(), f.user, imapSettings("me@custom.example"))
	if err != nil {
		t.Fatal(err)
	}

	updated, err := f.service.UpdatePassword(t.Context(), f.user, mailbox.ID, secret.New("new-password"))
	if err != nil {
		t.Fatalf("UpdatePassword: %v", err)
	}

	plain, _ := f.sealer.DecryptBound(*updated.PasswordCiphertext, secretContext(f.user.ID, mailbox.ID, columnPassword))
	if plain != "new-password" {
		t.Fatalf("password = %q", plain)
	}

	last := f.imap.accounts[len(f.imap.accounts)-1]
	if last.IMAP.Host != "imap.example.com" || last.SMTP.Port != 587 {
		t.Fatalf("verified with %+v", last)
	}
}

func TestRemoveRevokesAndMovesDefault(t *testing.T) {
	f := newMailboxFixture(t)
	f.google.grant = validGrant("ada@gmail.com")

	google, err := f.service.FinishGoogle(t.Context(), f.user, googleCallback())
	if err != nil {
		t.Fatal(err)
	}

	custom, err := f.service.AddIMAP(t.Context(), f.user, imapSettings("me@custom.example"))
	if err != nil {
		t.Fatal(err)
	}

	if custom.Color != domain.MailboxColorGray {
		t.Fatalf("second color = %s, want the first unused", custom.Color)
	}

	if err := f.service.Remove(t.Context(), f.user, google.ID); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	if len(f.google.revoked) != 1 || f.google.revoked[0] != "refresh-ada@gmail.com" {
		t.Fatalf("revoked %v", f.google.revoked)
	}

	remaining, _ := f.service.List(t.Context(), f.user)
	if len(remaining) != 1 || !remaining[0].IsDefault {
		t.Fatalf("remaining = %+v, want the custom mailbox as default", remaining)
	}

	if err := f.service.Remove(t.Context(), users.User{ID: uuid.New()}, custom.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("removing another user's mailbox: err = %v", err)
	}
}

func TestRemoveFreesASlot(t *testing.T) {
	f := newMailboxFixture(t)
	f.fill(t, domain.MailboxLimit)

	if err := f.service.Remove(t.Context(), f.user, f.repo.rows[0].ID); err != nil {
		t.Fatal(err)
	}

	if _, err := f.service.AddIMAP(t.Context(), f.user, imapSettings("me@custom.example")); err != nil {
		t.Fatalf("add after remove: %v", err)
	}
}

func TestUpdateSetsDefaultAndValidatesColor(t *testing.T) {
	f := newMailboxFixture(t)
	f.fill(t, 2)

	second := f.repo.rows[1].ID

	updated, err := f.service.Update(t.Context(), f.user, second, MailboxPatch{DisplayName: new("  Work  "), Default: true})
	if err != nil {
		t.Fatal(err)
	}

	if !updated.IsDefault || *updated.DisplayName != "Work" {
		t.Fatalf("updated = %+v", updated)
	}

	if _, err := f.service.Update(t.Context(), f.user, second, MailboxPatch{Color: new(domain.MailboxColor("red"))}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("bad color: err = %v", err)
	}
}

func TestReorderMailboxes(t *testing.T) {
	f := newMailboxFixture(t)
	f.fill(t, 3)

	first, second, third := f.repo.rows[0].ID, f.repo.rows[1].ID, f.repo.rows[2].ID
	wantOrder := []uuid.UUID{third, first, second}

	reordered, err := f.service.Reorder(t.Context(), f.user, wantOrder)
	if err != nil {
		t.Fatalf("Reorder: %v", err)
	}

	if len(reordered) != 3 {
		t.Fatalf("got %d mailboxes, want 3", len(reordered))
	}

	for index, wantID := range wantOrder {
		if reordered[index].ID != wantID || reordered[index].Position != index {
			t.Fatalf("index %d: got id=%s pos=%d, want id=%s pos=%d", index, reordered[index].ID, reordered[index].Position, wantID, index)
		}
	}
}

func TestReorderMailboxesRefusals(t *testing.T) {
	f := newMailboxFixture(t)
	f.fill(t, 2)

	first, second := f.repo.rows[0].ID, f.repo.rows[1].ID
	foreign := uuid.New()

	f.repo.rows = append(f.repo.rows, domain.Mailbox{ID: foreign, UserID: uuid.New(), Kind: domain.MailboxKindIMAP, Email: "other@example.com"})

	tests := []struct {
		name string
		ids  []uuid.UUID
	}{
		{name: "empty", ids: nil},
		{name: "duplicate", ids: []uuid.UUID{first, first}},
		{name: "missing", ids: []uuid.UUID{first}},
		{name: "foreign", ids: []uuid.UUID{first, foreign}},
		{name: "extra", ids: []uuid.UUID{first, second, uuid.New()}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := f.service.Reorder(t.Context(), f.user, test.ids); !errors.Is(err, errs.ErrInvalid) {
				t.Fatalf("err = %v, want ErrInvalid", err)
			}
		})
	}
}
