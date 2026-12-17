package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
	"uuid"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/secret"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/token"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	columnRefreshToken = "refresh_token"
	columnPassword     = "password"
	maxPort            = 65535
)

var (
	mailboxTestLimit = ratelimit.Limit{Scope: domain.RateLimitScopeMailboxTest, Max: 5, Window: 10 * time.Minute}

	ErrGoogleScopes     = fmt.Errorf("%w: allow eml to read, send and draft mail to add this mailbox", errs.ErrNotAllowed)
	ErrGoogleUnverified = fmt.Errorf("%w: google has not verified this email address", errs.ErrNotAllowed)
	ErrAdminPolicy      = fmt.Errorf("%w: workspace admin blocks access", errs.ErrNotAllowed)
	ErrKindMismatch     = fmt.Errorf("%w: this address is already connected another way; remove it first", errs.ErrConflict)
)

type Sealer interface {
	EncryptBound(plaintext string, context string) string
	DecryptBound(encoded string, context string) (string, error)
}

type MailboxDiscoverer interface {
	Discover(ctx context.Context, email string) (domain.MailboxDiscovery, error)
}

type MailboxProviders struct {
	Google mail.Provider
	IMAP   mail.Provider
}

type GoogleMailboxStart struct {
	Pending session.PendingLogin
	URL     string
}

type GoogleMailboxCallback struct {
	Code    string
	State   string
	Pending session.PendingLogin
}

type MailboxPatch struct {
	DisplayName *string
	SenderName  *string
	Color       *domain.MailboxColor
	Position    *int
	Default     bool
}

type MailboxService struct {
	mailboxes  repository.MailboxRepository
	sealer     Sealer
	google     mail.GoogleAuthorizer
	providers  MailboxProviders
	discoverer MailboxDiscoverer
	limiter    *ratelimit.Limiter
	newID      func() uuid.UUID
}

func NewMailboxService(
	mailboxes repository.MailboxRepository,
	sealer Sealer,
	google mail.GoogleAuthorizer,
	providers MailboxProviders,
	discoverer MailboxDiscoverer,
	limiter *ratelimit.Limiter,
) *MailboxService {
	return &MailboxService{
		mailboxes:  mailboxes,
		sealer:     sealer,
		google:     google,
		providers:  providers,
		discoverer: discoverer,
		limiter:    limiter,
		newID:      uuid.NewV7,
	}
}

func (s *MailboxService) List(ctx context.Context, user users.User) ([]domain.Mailbox, error) {
	return s.mailboxes.List(ctx, user.ID)
}

func (s *MailboxService) Find(ctx context.Context, user users.User, id uuid.UUID) (domain.Mailbox, error) {
	return s.mailboxes.Find(ctx, user.ID, id)
}

func (s *MailboxService) Discover(ctx context.Context, email string) (domain.MailboxDiscovery, error) {
	result, err := s.discoverer.Discover(ctx, email)
	if errors.Is(err, domain.ErrInvalidEmail) {
		return domain.MailboxDiscovery{}, fmt.Errorf("%w: enter an email address like you@example.com", errs.ErrInvalid)
	}

	return result, err
}

func (s *MailboxService) StartGoogle(ctx context.Context, user users.User, reconnect *uuid.UUID, loginHint string) (GoogleMailboxStart, error) {
	if reconnect != nil {
		mailbox, err := s.mailboxes.Find(ctx, user.ID, *reconnect)
		if err != nil {
			return GoogleMailboxStart{}, err
		}

		loginHint = mailbox.Email
	} else {
		mailboxes, err := s.mailboxes.List(ctx, user.ID)
		if err != nil {
			return GoogleMailboxStart{}, err
		}

		if len(mailboxes) >= domain.MailboxLimit && !hasEmail(mailboxes, loginHint) {
			return GoogleMailboxStart{}, domain.ErrMailboxLimit
		}
	}

	pending := session.PendingLogin{State: token.Random(), Nonce: token.Random(), Verifier: oauth2.GenerateVerifier()}

	return GoogleMailboxStart{
		Pending: pending,
		URL:     s.google.AuthCodeURL(pending.State, pending.Nonce, pending.Verifier, strings.TrimSpace(loginHint)),
	}, nil
}

func (s *MailboxService) FinishGoogle(ctx context.Context, user users.User, callback GoogleMailboxCallback) (domain.Mailbox, error) {
	if callback.Pending.State == "" || callback.State != callback.Pending.State {
		return domain.Mailbox{}, session.ErrInvalidState
	}

	grant, err := s.google.Exchange(ctx, callback.Code, callback.Pending.Verifier, callback.Pending.Nonce)
	if err != nil {
		return domain.Mailbox{}, err
	}

	if !grant.EmailVerified || grant.Email == "" {
		return domain.Mailbox{}, ErrGoogleUnverified
	}

	for _, scope := range s.google.RequiredScopes() {
		if !slices.Contains(grant.Scopes, scope) {
			return domain.Mailbox{}, ErrGoogleScopes
		}
	}

	if grant.RefreshToken.IsEmpty() {
		return domain.Mailbox{}, errors.New("google returned no refresh token")
	}

	if _, err := s.providers.Google.Verify(ctx, mail.Account{Email: grant.Email, RefreshToken: grant.RefreshToken}); err != nil {
		switch {
		case errors.Is(err, mail.ErrAdminPolicy):
			return domain.Mailbox{}, fmt.Errorf("%w: %w", ErrAdminPolicy, err)
		case errors.Is(err, mail.ErrUnavailable):
			return domain.Mailbox{}, fmt.Errorf("%w: %w", errs.ErrUnavailable, err)
		default:
			return domain.Mailbox{}, fmt.Errorf("verify gmail access: %w", err)
		}
	}

	credentials := func(id uuid.UUID) domain.MailboxCredentials {
		return domain.MailboxCredentials{
			GoogleSub:              &grant.Subject,
			GoogleHostedDomain:     grant.HostedDomain,
			RefreshTokenCiphertext: new(s.sealer.EncryptBound(grant.RefreshToken.Reveal(), secretContext(user.ID, id, columnRefreshToken))),
		}
	}

	mailbox, err := s.save(ctx, user, domain.MailboxKindGoogle, grant.Email, credentials)
	if err != nil {
		if revokeErr := s.google.Revoke(ctx, grant.RefreshToken); revokeErr != nil {
			slog.WarnContext(ctx, "revoke unsaved google grant", "err", revokeErr)
		}

		return domain.Mailbox{}, err
	}

	return mailbox, nil
}

func (s *MailboxService) AddIMAP(ctx context.Context, user users.User, settings domain.IMAPSettings) (domain.Mailbox, error) {
	settings, err := normalizeIMAP(settings)
	if err != nil {
		return domain.Mailbox{}, err
	}

	existing, err := s.mailboxes.FindByEmail(ctx, user.ID, settings.Email)
	if err != nil && !errors.Is(err, errs.ErrNotFound) {
		return domain.Mailbox{}, err
	}

	if err == nil && existing.Kind != domain.MailboxKindIMAP {
		return domain.Mailbox{}, ErrKindMismatch
	}

	if errors.Is(err, errs.ErrNotFound) {
		if err := s.checkLimit(ctx, user); err != nil {
			return domain.Mailbox{}, err
		}
	}

	if err := s.verifyIMAP(ctx, user, settings); err != nil {
		return domain.Mailbox{}, err
	}

	credentials := func(id uuid.UUID) domain.MailboxCredentials {
		return domain.MailboxCredentials{
			IMAPHost:           &settings.IMAP.Host,
			IMAPPort:           &settings.IMAP.Port,
			IMAPSecurity:       &settings.IMAP.Security,
			SMTPHost:           &settings.SMTP.Host,
			SMTPPort:           &settings.SMTP.Port,
			SMTPSecurity:       &settings.SMTP.Security,
			Username:           &settings.Username,
			PasswordCiphertext: new(s.sealer.EncryptBound(settings.Password.Reveal(), secretContext(user.ID, id, columnPassword))),
		}
	}

	return s.save(ctx, user, domain.MailboxKindIMAP, settings.Email, credentials)
}

func (s *MailboxService) UpdatePassword(ctx context.Context, user users.User, id uuid.UUID, password secret.String) (domain.Mailbox, error) {
	mailbox, err := s.mailboxes.Find(ctx, user.ID, id)
	if err != nil {
		return domain.Mailbox{}, err
	}

	if mailbox.Kind != domain.MailboxKindIMAP {
		return domain.Mailbox{}, fmt.Errorf("%w: reconnect google mailboxes with google", errs.ErrInvalid)
	}

	settings, err := normalizeIMAP(domain.IMAPSettings{
		Email:    mailbox.Email,
		Username: deref(mailbox.Username),
		Password: password,
		IMAP:     serverSettings(mailbox.IMAPHost, mailbox.IMAPPort, mailbox.IMAPSecurity),
		SMTP:     serverSettings(mailbox.SMTPHost, mailbox.SMTPPort, mailbox.SMTPSecurity),
	})
	if err != nil {
		return domain.Mailbox{}, err
	}

	if err := s.verifyIMAP(ctx, user, settings); err != nil {
		return domain.Mailbox{}, err
	}

	return s.mailboxes.Reconnect(ctx, user.ID, id, domain.MailboxCredentials{
		PasswordCiphertext: new(s.sealer.EncryptBound(settings.Password.Reveal(), secretContext(user.ID, id, columnPassword))),
	})
}

func (s *MailboxService) Update(ctx context.Context, user users.User, id uuid.UUID, patch MailboxPatch) (domain.Mailbox, error) {
	if patch.Color != nil && !patch.Color.Valid() {
		return domain.Mailbox{}, fmt.Errorf("%w: unknown color %q", errs.ErrInvalid, *patch.Color)
	}

	update := domain.MailboxUpdate{
		DisplayName: trimmed(patch.DisplayName),
		SenderName:  trimmed(patch.SenderName),
		Color:       patch.Color,
		Position:    patch.Position,
	}

	if _, err := s.mailboxes.Update(ctx, user.ID, id, update); err != nil {
		return domain.Mailbox{}, err
	}

	if patch.Default {
		if err := s.mailboxes.SetDefault(ctx, user.ID, &id); err != nil {
			return domain.Mailbox{}, err
		}
	}

	return s.mailboxes.Find(ctx, user.ID, id)
}

func (s *MailboxService) Reorder(ctx context.Context, user users.User, ids []uuid.UUID) ([]domain.Mailbox, error) {
	if len(ids) == 0 {
		return nil, fmt.Errorf("%w: provide at least one mailbox", errs.ErrInvalid)
	}

	seen := make(map[uuid.UUID]struct{}, len(ids))

	for _, id := range ids {
		if _, ok := seen[id]; ok {
			return nil, fmt.Errorf("%w: duplicate mailbox id", errs.ErrInvalid)
		}

		seen[id] = struct{}{}
	}

	existing, err := s.mailboxes.List(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	if len(ids) != len(existing) {
		return nil, fmt.Errorf("%w: mailbox list must include every mailbox", errs.ErrInvalid)
	}

	owned := make(map[uuid.UUID]struct{}, len(existing))

	for _, mailbox := range existing {
		owned[mailbox.ID] = struct{}{}
	}

	for _, id := range ids {
		if _, ok := owned[id]; !ok {
			return nil, fmt.Errorf("%w: unknown mailbox id", errs.ErrInvalid)
		}
	}

	if err := s.mailboxes.Reorder(ctx, user.ID, ids); err != nil {
		return nil, err
	}

	return s.mailboxes.List(ctx, user.ID)
}

func (s *MailboxService) Remove(ctx context.Context, user users.User, id uuid.UUID) error {
	mailbox, err := s.mailboxes.Find(ctx, user.ID, id)
	if err != nil {
		return err
	}

	s.revoke(ctx, mailbox)

	if err := s.mailboxes.Delete(ctx, user.ID, id); err != nil {
		return err
	}

	if !mailbox.IsDefault {
		return nil
	}

	remaining, err := s.mailboxes.List(ctx, user.ID)
	if err != nil {
		return err
	}

	if len(remaining) == 0 {
		return nil
	}

	return s.mailboxes.SetDefault(ctx, user.ID, &remaining[0].ID)
}

func (s *MailboxService) RevokeAll(ctx context.Context, userID uuid.UUID) error {
	mailboxes, err := s.mailboxes.List(ctx, userID)
	if err != nil {
		return err
	}

	for _, mailbox := range mailboxes {
		s.revoke(ctx, mailbox)
	}

	return nil
}

func (s *MailboxService) revoke(ctx context.Context, mailbox domain.Mailbox) {
	if mailbox.Kind != domain.MailboxKindGoogle || mailbox.RefreshTokenCiphertext == nil {
		return
	}

	token, err := s.sealer.DecryptBound(*mailbox.RefreshTokenCiphertext, secretContext(mailbox.UserID, mailbox.ID, columnRefreshToken))
	if err != nil {
		slog.WarnContext(ctx, "decrypt mailbox token for revoke", "mailbox", mailbox.ID, "err", err)

		return
	}

	if err := s.google.Revoke(ctx, secret.New(token)); err != nil {
		slog.WarnContext(ctx, "revoke google mailbox", "mailbox", mailbox.ID, "err", err)
	}
}

func (s *MailboxService) save(
	ctx context.Context,
	user users.User,
	kind domain.MailboxKind,
	email string,
	credentials func(id uuid.UUID) domain.MailboxCredentials,
) (domain.Mailbox, error) {
	mailboxes, err := s.mailboxes.List(ctx, user.ID)
	if err != nil {
		return domain.Mailbox{}, err
	}

	for _, existing := range mailboxes {
		if !strings.EqualFold(existing.Email, email) {
			continue
		}

		if existing.Kind != kind {
			return domain.Mailbox{}, ErrKindMismatch
		}

		return s.mailboxes.Reconnect(ctx, user.ID, existing.ID, credentials(existing.ID))
	}

	id := s.newID()

	return s.mailboxes.Create(ctx, user.ID, domain.NewMailbox{
		ID:          id,
		Kind:        kind,
		Email:       email,
		Color:       nextColor(mailboxes),
		Credentials: credentials(id),
	}, domain.MailboxLimit)
}

func (s *MailboxService) checkLimit(ctx context.Context, user users.User) error {
	mailboxes, err := s.mailboxes.List(ctx, user.ID)
	if err != nil {
		return err
	}

	if len(mailboxes) >= domain.MailboxLimit {
		return domain.ErrMailboxLimit
	}

	return nil
}

func (s *MailboxService) verifyIMAP(ctx context.Context, user users.User, settings domain.IMAPSettings) error {
	decision, err := s.limiter.Allow(ctx, mailboxTestLimit, user.ID.String())
	if err != nil {
		return err
	}

	if !decision.Allowed {
		return &errs.ThrottledError{RetryAfter: decision.RetryAfter}
	}

	_, err = s.providers.IMAP.Verify(ctx, mail.Account{
		Email:    settings.Email,
		Username: settings.Username,
		Password: settings.Password,
		IMAP:     settings.IMAP,
		SMTP:     settings.SMTP,
	})

	switch {
	case err == nil:
		return nil
	case errors.Is(err, mail.ErrReauthRequired):
		return fmt.Errorf("%w: %s", errs.ErrInvalid, strings.TrimPrefix(err.Error(), mail.ErrReauthRequired.Error()+": "))
	case errors.Is(err, mail.ErrUnavailable):
		return fmt.Errorf("%w: %s", errs.ErrInvalid, strings.TrimPrefix(err.Error(), mail.ErrUnavailable.Error()+": "))
	}

	return err
}

func normalizeIMAP(settings domain.IMAPSettings) (domain.IMAPSettings, error) {
	settings.Email = strings.TrimSpace(settings.Email)
	settings.Username = strings.TrimSpace(settings.Username)
	settings.IMAP.Host = strings.ToLower(strings.TrimSpace(settings.IMAP.Host))
	settings.SMTP.Host = strings.ToLower(strings.TrimSpace(settings.SMTP.Host))

	if settings.Username == "" {
		settings.Username = settings.Email
	}

	local, domainName, ok := strings.Cut(settings.Email, "@")

	switch {
	case !ok || local == "" || !strings.Contains(domainName, "."):
		return domain.IMAPSettings{}, fmt.Errorf("%w: enter an email address like you@example.com", errs.ErrInvalid)
	case settings.Password.IsEmpty():
		return domain.IMAPSettings{}, fmt.Errorf("%w: enter the password or app password", errs.ErrInvalid)
	}

	for _, server := range []struct {
		name     string
		settings domain.ServerSettings
	}{{"IMAP", settings.IMAP}, {"SMTP", settings.SMTP}} {
		if server.settings.Host == "" || strings.ContainsAny(server.settings.Host, "/:@ ") {
			return domain.IMAPSettings{}, fmt.Errorf("%w: enter the %s server's host name", errs.ErrInvalid, server.name)
		}

		if server.settings.Port < 1 || server.settings.Port > maxPort {
			return domain.IMAPSettings{}, fmt.Errorf("%w: the %s port must be between 1 and %d", errs.ErrInvalid, server.name, maxPort)
		}

		if !server.settings.Security.Valid() {
			return domain.IMAPSettings{}, fmt.Errorf("%w: the %s server must use TLS or STARTTLS", errs.ErrInvalid, server.name)
		}
	}

	return settings, nil
}

func nextColor(mailboxes []domain.Mailbox) domain.MailboxColor {
	colors := domain.MailboxColors()

	for _, color := range colors {
		used := slices.ContainsFunc(mailboxes, func(mailbox domain.Mailbox) bool {
			return mailbox.Color == color
		})

		if !used {
			return color
		}
	}

	return colors[len(mailboxes)%len(colors)]
}

func hasEmail(mailboxes []domain.Mailbox, email string) bool {
	email = strings.TrimSpace(email)

	return email != "" && slices.ContainsFunc(mailboxes, func(mailbox domain.Mailbox) bool {
		return strings.EqualFold(mailbox.Email, email)
	})
}

func secretContext(userID, mailboxID uuid.UUID, column string) string {
	return "mailboxes/" + userID.String() + "/" + mailboxID.String() + "/" + column
}

func serverSettings(host *string, port *int, security *domain.ConnectionSecurity) domain.ServerSettings {
	return domain.ServerSettings{Host: deref(host), Port: deref(port), Security: deref(security)}
}

func deref[T any](value *T) T {
	if value == nil {
		var zero T

		return zero
	}

	return *value
}

func trimmed(value *string) *string {
	if value == nil {
		return nil
	}

	return new(strings.TrimSpace(*value))
}
