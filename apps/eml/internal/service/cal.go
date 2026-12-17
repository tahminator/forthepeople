package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"
	"uuid"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/apps/eml/internal/cal"
	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/token"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	calRefreshWindow  = time.Minute
	columnAccessToken = "access_token"
)

var (
	ErrCalScopes       = fmt.Errorf("%w: allow eml to show cal events to connect", errs.ErrNotAllowed)
	ErrCalReconnect    = fmt.Errorf("%w: cal no longer accepts eml's connection; connect to cal again", errs.ErrConflict)
	ErrCalNotAvailable = fmt.Errorf("%w: cal is not set up on this server", errs.ErrNotFound)
	ErrCalNotConnected = fmt.Errorf("%w: eml is not connected to cal", errs.ErrNotFound)
)

type CalClient interface {
	Register(ctx context.Context, redirectURI string) (string, error)
	AuthorizeURL(clientID, redirectURI, state, verifier string) string
	Exchange(ctx context.Context, clientID, redirectURI, code, verifier string) (cal.Tokens, error)
	Refresh(ctx context.Context, clientID string, refreshToken secret.String) (cal.Tokens, error)
	Revoke(ctx context.Context, clientID string, refreshToken secret.String) error
	Mint(ctx context.Context, accessToken secret.String, request cal.EmbedRequest) (domain.CalEmbed, error)
}

type CalConfig struct {
	URL         string
	RedirectURL string
	Origin      string
}

type CalPending struct {
	State    string
	Verifier string
	ClientID string
}

type CalConnectStart struct {
	Pending CalPending
	URL     string
}

type CalConnectCallback struct {
	Code    string
	State   string
	Pending CalPending
}

type CalEmbedRequest struct {
	ICalUID   string
	Start     time.Time
	MailboxID uuid.UUID
}

type CalService struct {
	connections repository.CalConnectionRepository
	mailboxes   repository.MailboxRepository
	sealer      Sealer
	client      CalClient
	cfg         CalConfig
	now         func() time.Time
	mu          sync.Mutex
	refreshing  map[uuid.UUID]*sync.Mutex
}

func NewCalService(
	connections repository.CalConnectionRepository,
	mailboxes repository.MailboxRepository,
	sealer Sealer,
	client CalClient,
	cfg CalConfig,
	now func() time.Time,
) *CalService {
	return &CalService{
		connections: connections,
		mailboxes:   mailboxes,
		sealer:      sealer,
		client:      client,
		cfg:         cfg,
		now:         now,
		refreshing:  map[uuid.UUID]*sync.Mutex{},
	}
}

func (s *CalService) Available() bool {
	return s.client != nil && s.cfg.URL != ""
}

func (s *CalService) Status(ctx context.Context, user users.User) (domain.CalStatus, error) {
	if !s.Available() {
		return domain.CalStatus{}, nil
	}

	status := domain.CalStatus{Available: true, URL: s.cfg.URL}

	connection, err := s.connections.Find(ctx, user.ID)
	if errors.Is(err, errs.ErrNotFound) {
		return status, nil
	}

	if err != nil {
		return domain.CalStatus{}, err
	}

	status.ConnectedAt = &connection.CreatedAt

	return status, nil
}

func (s *CalService) StartConnect(ctx context.Context) (CalConnectStart, error) {
	if !s.Available() {
		return CalConnectStart{}, ErrCalNotAvailable
	}

	clientID, err := s.client.Register(ctx, s.cfg.RedirectURL)
	if err != nil {
		return CalConnectStart{}, calError(err)
	}

	pending := CalPending{State: token.Random(), Verifier: oauth2.GenerateVerifier(), ClientID: clientID}

	return CalConnectStart{
		Pending: pending,
		URL:     s.client.AuthorizeURL(clientID, s.cfg.RedirectURL, pending.State, pending.Verifier),
	}, nil
}

func (s *CalService) FinishConnect(ctx context.Context, user users.User, callback CalConnectCallback) error {
	if !s.Available() {
		return ErrCalNotAvailable
	}

	pending := callback.Pending

	if pending.State == "" || pending.ClientID == "" || callback.State != pending.State {
		return session.ErrInvalidState
	}

	tokens, err := s.client.Exchange(ctx, pending.ClientID, s.cfg.RedirectURL, callback.Code, pending.Verifier)
	if err != nil {
		return calError(err)
	}

	if tokens.Scope != "" && !slices.Contains(strings.Fields(tokens.Scope), cal.Scope) {
		s.revokeGrant(ctx, pending.ClientID, tokens.RefreshToken)

		return ErrCalScopes
	}

	if tokens.RefreshToken.IsEmpty() {
		return errors.New("cal returned no refresh token")
	}

	previous, err := s.connections.Find(ctx, user.ID)
	if err != nil && !errors.Is(err, errs.ErrNotFound) {
		return err
	}

	replaced := err == nil

	if _, err := s.connections.Save(ctx, user.ID, domain.NewCalConnection{
		ClientID: pending.ClientID,
		Tokens:   s.seal(user.ID, tokens, tokens.RefreshToken),
	}); err != nil {
		s.revokeGrant(ctx, pending.ClientID, tokens.RefreshToken)

		return err
	}

	if replaced {
		s.revoke(ctx, previous)
	}

	return nil
}

func (s *CalService) Disconnect(ctx context.Context, user users.User) error {
	connection, err := s.connections.Find(ctx, user.ID)
	if errors.Is(err, errs.ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	s.revoke(ctx, connection)

	if err := s.connections.Delete(ctx, user.ID); err != nil && !errors.Is(err, errs.ErrNotFound) {
		return err
	}

	return nil
}

func (s *CalService) RevokeAll(ctx context.Context, userID uuid.UUID) error {
	if !s.Available() {
		return nil
	}

	connection, err := s.connections.Find(ctx, userID)
	if errors.Is(err, errs.ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	refresh, err := s.open(connection.UserID, connection.RefreshTokenCiphertext, columnRefreshToken)
	if err != nil {
		return err
	}

	return s.client.Revoke(ctx, connection.ClientID, refresh)
}

func (s *CalService) Embed(ctx context.Context, user users.User, request CalEmbedRequest) (domain.CalEmbed, error) {
	if !s.Available() {
		return domain.CalEmbed{}, ErrCalNotAvailable
	}

	mailbox, err := s.mailboxes.Find(ctx, user.ID, request.MailboxID)
	if err != nil {
		return domain.CalEmbed{}, err
	}

	mint := cal.EmbedRequest{
		ICalUID:      request.ICalUID,
		AccountEmail: mailbox.Email,
		Start:        request.Start,
		Origin:       s.cfg.Origin,
	}

	accessToken, err := s.accessToken(ctx, user.ID, false)
	if err != nil {
		return domain.CalEmbed{}, err
	}

	embed, err := s.client.Mint(ctx, accessToken, mint)
	if !errors.Is(err, cal.ErrUnauthorized) {
		return embed, calError(err)
	}

	accessToken, err = s.accessToken(ctx, user.ID, true)
	if err != nil {
		return domain.CalEmbed{}, err
	}

	embed, err = s.client.Mint(ctx, accessToken, mint)
	if errors.Is(err, cal.ErrUnauthorized) {
		s.drop(ctx, user.ID)

		return domain.CalEmbed{}, ErrCalReconnect
	}

	return embed, calError(err)
}

func (s *CalService) accessToken(ctx context.Context, userID uuid.UUID, force bool) (secret.String, error) {
	lock := s.refreshLock(userID)

	lock.Lock()
	defer lock.Unlock()

	connection, err := s.connections.Find(ctx, userID)
	if errors.Is(err, errs.ErrNotFound) {
		return secret.String{}, ErrCalNotConnected
	}

	if err != nil {
		return secret.String{}, err
	}

	fresh := connection.AccessTokenExpiresAt != nil && connection.AccessTokenExpiresAt.After(s.now().Add(calRefreshWindow))

	if !force && fresh && connection.AccessTokenCiphertext != nil {
		return s.open(userID, *connection.AccessTokenCiphertext, columnAccessToken)
	}

	refresh, err := s.open(userID, connection.RefreshTokenCiphertext, columnRefreshToken)
	if err != nil {
		return secret.String{}, err
	}

	tokens, err := s.client.Refresh(ctx, connection.ClientID, refresh)
	if errors.Is(err, cal.ErrInvalidGrant) {
		s.drop(ctx, userID)

		return secret.String{}, ErrCalReconnect
	}

	if err != nil {
		return secret.String{}, calError(err)
	}

	next := tokens.RefreshToken
	if next.IsEmpty() {
		next = refresh
	}

	if err := s.connections.UpdateTokens(ctx, userID, s.seal(userID, tokens, next)); err != nil {
		return secret.String{}, err
	}

	return tokens.AccessToken, nil
}

func (s *CalService) refreshLock(userID uuid.UUID) *sync.Mutex {
	s.mu.Lock()
	defer s.mu.Unlock()

	lock, ok := s.refreshing[userID]
	if !ok {
		lock = &sync.Mutex{}
		s.refreshing[userID] = lock
	}

	return lock
}

func (s *CalService) seal(userID uuid.UUID, tokens cal.Tokens, refresh secret.String) domain.CalTokens {
	expiresAt := s.now().Add(tokens.ExpiresIn)

	return domain.CalTokens{
		RefreshTokenCiphertext: s.sealer.EncryptBound(refresh.Reveal(), calSecretContext(userID, columnRefreshToken)),
		AccessTokenCiphertext:  new(s.sealer.EncryptBound(tokens.AccessToken.Reveal(), calSecretContext(userID, columnAccessToken))),
		AccessTokenExpiresAt:   &expiresAt,
		Scope:                  grantedScope(tokens.Scope),
	}
}

func (s *CalService) open(userID uuid.UUID, ciphertext, column string) (secret.String, error) {
	plaintext, err := s.sealer.DecryptBound(ciphertext, calSecretContext(userID, column))
	if err != nil {
		return secret.String{}, fmt.Errorf("open cal %s: %w", column, err)
	}

	return secret.New(plaintext), nil
}

func (s *CalService) revoke(ctx context.Context, connection domain.CalConnection) {
	if !s.Available() {
		return
	}

	refresh, err := s.open(connection.UserID, connection.RefreshTokenCiphertext, columnRefreshToken)
	if err != nil {
		slog.WarnContext(ctx, "open cal grant to revoke", "err", err)

		return
	}

	s.revokeGrant(ctx, connection.ClientID, refresh)
}

func (s *CalService) revokeGrant(ctx context.Context, clientID string, refresh secret.String) {
	if refresh.IsEmpty() {
		return
	}

	if err := s.client.Revoke(ctx, clientID, refresh); err != nil {
		slog.WarnContext(ctx, "revoke cal grant", "err", err)
	}
}

func (s *CalService) drop(ctx context.Context, userID uuid.UUID) {
	if err := s.connections.Delete(ctx, userID); err != nil && !errors.Is(err, errs.ErrNotFound) {
		slog.WarnContext(ctx, "delete rejected cal connection", "err", err)
	}
}

func calError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, cal.ErrNotFound):
		return fmt.Errorf("%w: %w", errs.ErrNotFound, err)
	case errors.Is(err, cal.ErrUnavailable):
		return fmt.Errorf("%w: %w", errs.ErrUnavailable, err)
	}

	return err
}

func grantedScope(scope string) string {
	if scope == "" {
		return cal.Scope
	}

	return scope
}

func calSecretContext(userID uuid.UUID, column string) string {
	return "cal_connections/" + userID.String() + "/" + column
}
