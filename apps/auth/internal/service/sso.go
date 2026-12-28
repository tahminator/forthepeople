package service

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/url"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/apps/auth/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/token"
)

const (
	requestTTL     = 10 * time.Minute
	codeTTL        = 60 * time.Second
	maxParamLength = 512
	proofLength    = 43
)

type SessionStore interface {
	FindValidByTokenHash(ctx context.Context, tokenHash []byte) (session.Session, error)
	DeleteByID(ctx context.Context, id uuid.UUID) error
}

type SSOService struct {
	clients        domain.Clients
	issuer         string
	members        repository.MemberRepository
	authorizations repository.AuthorizationRepository
	links          repository.LinkRepository
	sessions       SessionStore
	access         *AccessService
	events         EventPublisher
	now            func() time.Time
}

type SSODeps struct {
	Clients        domain.Clients
	Issuer         string
	Members        repository.MemberRepository
	Authorizations repository.AuthorizationRepository
	Links          repository.LinkRepository
	Sessions       SessionStore
	Access         *AccessService
	Events         EventPublisher
}

func NewSSOService(deps SSODeps) *SSOService {
	return &SSOService{
		clients:        deps.Clients,
		issuer:         deps.Issuer,
		members:        deps.Members,
		authorizations: deps.Authorizations,
		links:          deps.Links,
		sessions:       deps.Sessions,
		access:         deps.Access,
		events:         deps.Events,
		now:            time.Now,
	}
}

type AuthorizeRequest struct {
	ClientID            string
	RedirectURI         string
	State               string
	Nonce               string
	CodeChallenge       string
	CodeChallengeMethod string
}

type AuthorizeResult struct {
	RedirectTo   string
	RequestToken string
}

func (s *SSOService) SignedIn(ctx context.Context, raw string) (domain.SignIn, bool) {
	if raw == "" {
		return domain.SignIn{}, false
	}

	found, err := s.sessions.FindValidByTokenHash(ctx, token.Hash(raw))
	if err != nil {
		if !errors.Is(err, errs.ErrNotFound) {
			slog.WarnContext(ctx, "resolve auth session", "err", err)
		}

		return domain.SignIn{}, false
	}

	return domain.SignIn{UserID: found.UserID, SessionID: found.ID}, true
}

func (s *SSOService) Authorize(ctx context.Context, request AuthorizeRequest, signIn *domain.SignIn) (AuthorizeResult, error) {
	client, ok := s.clients.Find(request.ClientID)
	if !ok {
		return AuthorizeResult{}, oauth.NewError(oauth.ErrInvalidClient, "this app is not registered with auth")
	}

	if request.RedirectURI != client.RedirectURI() {
		return AuthorizeResult{}, oauth.NewError(oauth.ErrInvalidRequest, "redirect_uri is not registered for this app")
	}

	if err := checkAuthorizeRequest(request); err != nil {
		return AuthorizeResult{RedirectTo: s.redirect(client, request.State, errorValues(err))}, nil
	}

	if signIn != nil {
		redirectTo, err := s.issue(ctx, client, *signIn, request.State, request.Nonce, request.CodeChallenge)

		return AuthorizeResult{RedirectTo: redirectTo}, err
	}

	requestToken := token.Random()

	err := s.authorizations.Create(ctx, domain.NewAuthorization{
		App:           client.ID,
		RequestHash:   token.Hash(requestToken),
		State:         request.State,
		Nonce:         request.Nonce,
		CodeChallenge: request.CodeChallenge,
		ExpiresAt:     s.now().Add(requestTTL),
	})
	if err != nil {
		return AuthorizeResult{}, err
	}

	return AuthorizeResult{RequestToken: requestToken}, nil
}

func checkAuthorizeRequest(request AuthorizeRequest) error {
	switch {
	case request.CodeChallengeMethod != "S256" || !oauth.ValidChallenge(request.CodeChallenge):
		return oauth.NewRedirectableError(oauth.ErrInvalidRequest, "a PKCE code_challenge with code_challenge_method S256 is required")
	case request.State == "" || len(request.State) > maxParamLength:
		return oauth.NewRedirectableError(oauth.ErrInvalidRequest, "state is required and at most 512 characters")
	case request.Nonce == "" || len(request.Nonce) > maxParamLength:
		return oauth.NewRedirectableError(oauth.ErrInvalidRequest, "nonce is required and at most 512 characters")
	}

	return nil
}

func (s *SSOService) Pending(ctx context.Context, requestToken string) (domain.Client, time.Time, error) {
	authorization, err := s.authorizations.FindPending(ctx, token.Hash(requestToken))
	if errors.Is(err, errs.ErrNotFound) {
		return domain.Client{}, time.Time{}, domain.ErrRequestExpired
	}

	if err != nil {
		return domain.Client{}, time.Time{}, err
	}

	client, ok := s.clients.Find(authorization.App)
	if !ok {
		return domain.Client{}, time.Time{}, domain.ErrRequestExpired
	}

	return client, authorization.ExpiresAt, nil
}

func (s *SSOService) Continue(ctx context.Context, requestToken string, signIn domain.SignIn) (string, error) {
	authorization, err := s.authorizations.FindPending(ctx, token.Hash(requestToken))
	if errors.Is(err, errs.ErrNotFound) {
		return "", domain.ErrRequestExpired
	}

	if err != nil {
		return "", err
	}

	client, ok := s.clients.Find(authorization.App)
	if !ok {
		return "", domain.ErrRequestExpired
	}

	member, err := s.members.Find(ctx, signIn.UserID)
	if err != nil {
		return "", err
	}

	if _, ok := member.AccessTo(client.ID); !ok {
		return s.redirect(client, authorization.State, deniedValues()), nil
	}

	code := token.Random()
	if err := s.authorizations.Approve(ctx, authorization.ID, signIn, token.Hash(code), s.now().Add(codeTTL)); err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return "", domain.ErrRequestExpired
		}

		return "", err
	}

	return s.redirect(client, authorization.State, url.Values{"code": {code}}), nil
}

func (s *SSOService) issue(ctx context.Context, client domain.Client, signIn domain.SignIn, state, nonce, challenge string) (string, error) {
	member, err := s.members.Find(ctx, signIn.UserID)
	if err != nil {
		return "", err
	}

	if _, ok := member.AccessTo(client.ID); !ok {
		return s.redirect(client, state, deniedValues()), nil
	}

	code := token.Random()

	err = s.authorizations.Create(ctx, domain.NewAuthorization{
		App:           client.ID,
		CodeHash:      token.Hash(code),
		UserID:        &signIn.UserID,
		SessionID:     &signIn.SessionID,
		State:         state,
		Nonce:         nonce,
		CodeChallenge: challenge,
		ExpiresAt:     s.now().Add(codeTTL),
	})
	if err != nil {
		return "", err
	}

	return s.redirect(client, state, url.Values{"code": {code}}), nil
}

type TokenRequest struct {
	ClientID     string
	GrantType    string
	Code         string
	RedirectURI  string
	CodeVerifier string
	SessionProof string
}

func (s *SSOService) Exchange(ctx context.Context, request TokenRequest) (domain.Claims, error) {
	client, ok := s.clients.Find(request.ClientID)
	if !ok {
		return domain.Claims{}, oauth.NewError(oauth.ErrInvalidClient, "this app is not registered with auth")
	}

	if request.GrantType != "authorization_code" {
		return domain.Claims{}, oauth.NewError(oauth.ErrUnsupportedGrantType, "grant_type must be authorization_code")
	}

	if !validProof(request.SessionProof) {
		return domain.Claims{}, oauth.NewError(oauth.ErrInvalidRequest, "session_proof must be 43 base64url characters")
	}

	if err := s.authorizations.DeleteExpired(ctx); err != nil {
		slog.WarnContext(ctx, "delete expired sso authorizations", "err", err)
	}

	authorization, err := s.authorizations.ConsumeCode(ctx, token.Hash(request.Code))
	if errors.Is(err, errs.ErrNotFound) {
		return domain.Claims{}, oauth.NewError(oauth.ErrInvalidGrant, "the code is invalid or expired")
	}

	if err != nil {
		return domain.Claims{}, err
	}

	invalid := oauth.NewError(oauth.ErrInvalidGrant, "the code is invalid for this request")

	switch {
	case authorization.App != client.ID, request.RedirectURI != client.RedirectURI():
		return domain.Claims{}, invalid
	case !oauth.VerifyS256(request.CodeVerifier, authorization.CodeChallenge):
		return domain.Claims{}, oauth.NewError(oauth.ErrInvalidGrant, "code_verifier does not match the code_challenge")
	case authorization.UserID == nil || authorization.SessionID == nil:
		return domain.Claims{}, invalid
	}

	member, err := s.members.Find(ctx, *authorization.UserID)
	if errors.Is(err, errs.ErrNotFound) {
		return domain.Claims{}, invalid
	}

	if err != nil {
		return domain.Claims{}, err
	}

	if _, ok := member.AccessTo(client.ID); !ok || member.GoogleSub == nil {
		return domain.Claims{}, oauth.NewError(oauth.ErrInvalidGrant, "this person no longer has access")
	}

	err = s.links.Create(ctx, domain.NewLink{
		Link:      domain.Link{App: client.ID, SessionID: *authorization.SessionID, UserID: member.ID},
		ProofHash: token.Hash(request.SessionProof),
	})
	if err != nil {
		return domain.Claims{}, err
	}

	return domain.Claims{
		UserID:    member.ID,
		GoogleSub: *member.GoogleSub,
		Email:     member.Email,
		Name:      member.Name,
		IsAdmin:   member.AdminOf(client.ID),
		SessionID: *authorization.SessionID,
		Nonce:     authorization.Nonce,
	}, nil
}

func (s *SSOService) Client(id string) (domain.Client, bool) {
	return s.clients.Find(id)
}

func (s *SSOService) EndSession(ctx context.Context, clientID, proof string) error {
	link, err := s.link(ctx, clientID, proof)
	if err != nil {
		return err
	}

	return s.signOut(ctx, link.SessionID, link.App)
}

func (s *SSOService) SignOut(ctx context.Context, sessionID uuid.UUID) error {
	return s.signOut(ctx, sessionID, "")
}

func (s *SSOService) signOut(ctx context.Context, sessionID uuid.UUID, from string) error {
	var events []domain.Event
	for _, client := range s.clients {
		if client.ID != from {
			events = append(events, domain.LogoutEvent(client.ID, sessionID))
		}
	}

	if err := s.events.Publish(ctx, events...); err != nil {
		return err
	}

	return s.sessions.DeleteByID(ctx, sessionID)
}

func (s *SSOService) Leave(ctx context.Context, clientID, proof string) error {
	link, err := s.link(ctx, clientID, proof)
	if err != nil {
		return err
	}

	return s.access.Leave(ctx, link.App, link.UserID)
}

func (s *SSOService) link(ctx context.Context, clientID, proof string) (domain.Link, error) {
	if _, ok := s.clients.Find(clientID); !ok {
		return domain.Link{}, oauth.NewError(oauth.ErrInvalidClient, "this app is not registered with auth")
	}

	if !validProof(proof) {
		return domain.Link{}, oauth.NewError(oauth.ErrInvalidRequest, "session_proof must be 43 base64url characters")
	}

	link, err := s.links.FindByProof(ctx, token.Hash(proof))
	if errors.Is(err, errs.ErrNotFound) || (err == nil && link.App != clientID) {
		return domain.Link{}, oauth.NewError(oauth.ErrInvalidGrant, "this session is not signed in through auth")
	}

	return link, err
}

func validProof(proof string) bool {
	decoded, err := base64.RawURLEncoding.DecodeString(proof)

	return err == nil && len(proof) == proofLength && len(decoded) == sha256.Size
}

func (s *SSOService) redirect(client domain.Client, state string, values url.Values) string {
	values.Set("state", state)
	values.Set("iss", s.issuer)

	return client.RedirectURI() + "?" + values.Encode()
}

func deniedValues() url.Values {
	return url.Values{
		"error":             {string(oauth.ErrAccessDenied)},
		"error_description": {"this account does not have access to the app"},
	}
}

func errorValues(err error) url.Values {
	oauthErr, _ := oauth.AsError(err)

	return url.Values{
		"error":             {string(oauthErr.Code)},
		"error_description": {oauthErr.Description},
	}
}
