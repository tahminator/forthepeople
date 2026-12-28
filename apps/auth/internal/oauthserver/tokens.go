package oauthserver

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"uuid"

	"github.com/tahminator/forthepeople/internal/accesstoken"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/token"
)

type TokenRequest struct {
	GrantType    string
	Code         string
	RedirectURI  string
	CodeVerifier string
	RefreshToken string
	ClientID     string
	ClientSecret string
	Resource     string
	Scope        string
}

type IssuedTokens struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
	Scope        string
}

func (s *Service) Exchange(ctx context.Context, request TokenRequest) (IssuedTokens, error) {
	grantType := telemetry.OAuthGrantAuthorizationCode
	if request.GrantType == "refresh_token" {
		grantType = telemetry.OAuthGrantRefreshToken
	}

	response, err := s.exchange(ctx, request)

	switch {
	case err == nil:
		s.recorder.OAuthTokenRequested(grantType, telemetry.OAuthOutcomeSuccess)
	case errors.Is(err, errTokenReuse):
		s.recorder.OAuthTokenRequested(grantType, telemetry.OAuthOutcomeReuseDetected)
		err = oauth.NewError(oauth.ErrInvalidGrant, "this grant was already used; every token for it has been revoked")
	default:
		s.recorder.OAuthTokenRequested(grantType, oauthOutcomeOf(err))
	}

	s.deleteExpired(ctx)

	return response, err
}

var errTokenReuse = errors.New("oauth token reuse")

func (s *Service) exchange(ctx context.Context, request TokenRequest) (IssuedTokens, error) {
	client, err := s.authenticateClient(ctx, request.ClientID, request.ClientSecret)
	if err != nil {
		return IssuedTokens{}, err
	}

	switch request.GrantType {
	case "authorization_code":
		return s.exchangeCode(ctx, client, request)
	case "refresh_token":
		return s.exchangeRefresh(ctx, client, request)
	}

	return IssuedTokens{}, oauth.NewError(oauth.ErrUnsupportedGrantType, "grant_type must be authorization_code or refresh_token")
}

func (s *Service) exchangeCode(ctx context.Context, client Client, request TokenRequest) (IssuedTokens, error) {
	if request.Code == "" || request.CodeVerifier == "" {
		return IssuedTokens{}, oauth.NewError(oauth.ErrInvalidRequest, "code and code_verifier are required")
	}

	codeHash := token.Hash(request.Code)

	authorization, err := s.authorizations.ConsumeCode(ctx, codeHash)
	if errors.Is(err, errs.ErrNotFound) {
		return IssuedTokens{}, s.rejectReusedCode(ctx, codeHash)
	}

	if err != nil {
		return IssuedTokens{}, err
	}

	invalid := oauth.NewError(oauth.ErrInvalidGrant, "the authorization code is invalid for this request")

	switch {
	case authorization.ClientID != client.ID:
		return IssuedTokens{}, invalid
	case request.RedirectURI != "" && request.RedirectURI != authorization.RedirectURI:
		return IssuedTokens{}, invalid
	case request.Resource != "" && normalizeResource(request.Resource) != authorization.Resource:
		return IssuedTokens{}, oauth.NewError(oauth.ErrInvalidTarget, "resource must be "+authorization.Resource)
	case !oauth.VerifyS256(request.CodeVerifier, authorization.CodeChallenge):
		return IssuedTokens{}, oauth.NewError(oauth.ErrInvalidGrant, "code_verifier does not match the code_challenge")
	case authorization.UserID == nil || authorization.GrantID == nil:
		return IssuedTokens{}, invalid
	}

	return s.issueTokens(ctx, issue{
		ClientID: client.ID,
		GrantID:  *authorization.GrantID,
		UserID:   *authorization.UserID,
		Resource: authorization.Resource,
		Scope:    authorization.Scope,
	})
}

func (s *Service) rejectReusedCode(ctx context.Context, codeHash []byte) error {
	grantID, err := s.authorizations.FindConsumedGrantID(ctx, codeHash)
	if errors.Is(err, errs.ErrNotFound) {
		return oauth.NewError(oauth.ErrInvalidGrant, "the authorization code is invalid or expired")
	}

	if err != nil {
		return err
	}

	if err := s.grants.DeleteByID(ctx, grantID); err != nil {
		return err
	}

	return errTokenReuse
}

func (s *Service) exchangeRefresh(ctx context.Context, client Client, request TokenRequest) (IssuedTokens, error) {
	if request.RefreshToken == "" {
		return IssuedTokens{}, oauth.NewError(oauth.ErrInvalidRequest, "refresh_token is required")
	}

	tokenHash := token.Hash(request.RefreshToken)

	record, err := s.tokens.ConsumeRefresh(ctx, tokenHash)
	if errors.Is(err, errs.ErrNotFound) {
		return IssuedTokens{}, s.rejectReusedRefresh(ctx, tokenHash)
	}

	if err != nil {
		return IssuedTokens{}, err
	}

	if record.ClientID != client.ID {
		return IssuedTokens{}, oauth.NewError(oauth.ErrInvalidGrant, "the refresh token was issued to another client")
	}

	if request.Resource != "" && normalizeResource(request.Resource) != record.Resource {
		return IssuedTokens{}, oauth.NewError(oauth.ErrInvalidTarget, "resource must be "+record.Resource)
	}

	allowed := s.intersectScopes(record.TokenScope, record.GrantScope)

	scopes := allowed
	if request.Scope != "" {
		requested, err := s.cfg.Scopes.Parse(request.Scope)
		if err != nil || !oauth.Subset(requested, allowed) {
			return IssuedTokens{}, oauth.NewError(oauth.ErrInvalidScope, "a refresh may narrow the scope but never widen it")
		}

		scopes = requested
	}

	return s.issueTokens(ctx, issue{
		ClientID: client.ID,
		GrantID:  record.GrantID,
		UserID:   record.UserID,
		Resource: record.Resource,
		Scope:    s.cfg.Scopes.Format(scopes),
	})
}

func (s *Service) rejectReusedRefresh(ctx context.Context, tokenHash []byte) error {
	owner, err := s.tokens.FindOwner(ctx, tokenHash)
	if errors.Is(err, errs.ErrNotFound) {
		return oauth.NewError(oauth.ErrInvalidGrant, "the refresh token is invalid or expired")
	}

	if err != nil {
		return err
	}

	if owner.Kind != TokenKindRefresh || !owner.Used {
		return oauth.NewError(oauth.ErrInvalidGrant, "the refresh token is invalid or expired")
	}

	if err := s.grants.DeleteByID(ctx, owner.GrantID); err != nil {
		return err
	}

	return errTokenReuse
}

type issue struct {
	ClientID string
	GrantID  uuid.UUID
	UserID   uuid.UUID
	Resource string
	Scope    string
}

func (s *Service) issueTokens(ctx context.Context, grant issue) (IssuedTokens, error) {
	member, err := s.members.Member(ctx, grant.UserID, grant.Resource)
	if errors.Is(err, errs.ErrNotAllowed) {
		if err := s.grants.DeleteByID(ctx, grant.GrantID); err != nil {
			return IssuedTokens{}, err
		}

		return IssuedTokens{}, oauth.NewError(oauth.ErrInvalidGrant, "this person no longer has access to "+grant.Resource)
	}

	if err != nil {
		return IssuedTokens{}, err
	}

	now := s.now()

	accessToken, err := s.signer.Sign(accesstoken.Claims{
		Issuer:    s.cfg.Issuer,
		Subject:   grant.UserID,
		Audience:  grant.Resource,
		Email:     member.Email,
		Name:      member.Name,
		ClientID:  grant.ClientID,
		GrantID:   grant.GrantID,
		Scope:     grant.Scope,
		ID:        token.Random(),
		IssuedAt:  now.Unix(),
		ExpiresAt: now.Add(s.cfg.AccessTokenTTL).Unix(),
	})
	if err != nil {
		return IssuedTokens{}, fmt.Errorf("sign access token: %w", err)
	}

	refreshToken := s.cfg.App + "_rt_" + token.Random()

	err = s.tokens.Create(ctx, NewToken{
		GrantID:   grant.GrantID,
		UserID:    grant.UserID,
		Kind:      TokenKindRefresh,
		TokenHash: token.Hash(refreshToken),
		Scope:     grant.Scope,
		ExpiresAt: now.Add(s.cfg.RefreshTokenTTL),
	})
	if err != nil {
		return IssuedTokens{}, err
	}

	if err := s.grants.TouchLastUsed(ctx, grant.GrantID); err != nil {
		slog.WarnContext(ctx, "touch oauth grant", "grant_id", grant.GrantID, "err", err)
	}

	return IssuedTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int(s.cfg.AccessTokenTTL.Seconds()),
		Scope:        grant.Scope,
	}, nil
}

func (s *Service) authenticateClient(ctx context.Context, clientID, clientSecret string) (Client, error) {
	client, err := s.ResolveClient(ctx, clientID)
	if err != nil {
		return Client{}, err
	}

	if client.TokenEndpointAuthMethod == TokenAuthNone {
		return client, nil
	}

	if clientSecret == "" || subtle.ConstantTimeCompare(token.Hash(clientSecret), client.ClientSecretHash) != 1 {
		return Client{}, oauth.NewError(oauth.ErrInvalidClient, "client authentication failed")
	}

	return client, nil
}

func (s *Service) Revoke(ctx context.Context, raw, clientID, clientSecret string) error {
	client, err := s.authenticateClient(ctx, clientID, clientSecret)
	if err != nil {
		return err
	}

	tokenHash := token.Hash(raw)

	owner, err := s.tokens.FindOwner(ctx, tokenHash)
	if errors.Is(err, errs.ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	if owner.ClientID != client.ID {
		return nil
	}

	if owner.Kind == TokenKindRefresh {
		return s.grants.DeleteByID(ctx, owner.GrantID)
	}

	return s.tokens.DeleteByHash(ctx, tokenHash)
}

func (s *Service) deleteExpired(ctx context.Context) {
	if err := s.tokens.DeleteExpired(ctx); err != nil {
		slog.WarnContext(ctx, "delete expired oauth tokens", "err", err)
	}

	if err := s.authorizations.DeleteExpired(ctx); err != nil {
		slog.WarnContext(ctx, "delete expired oauth authorizations", "err", err)
	}
}

func (s *Service) intersectScopes(a, b string) []oauth.Scope {
	left, _ := s.cfg.Scopes.Parse(a)
	right, _ := s.cfg.Scopes.Parse(b)

	return slices.DeleteFunc(left, func(scope oauth.Scope) bool {
		return !slices.Contains(right, scope)
	})
}
