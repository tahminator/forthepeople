package oauthserver

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/accesstoken"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/token"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	testIssuer         = "https://app.example.test"
	testResource       = "https://app.example.test/mcp"
	testWidgetResource = "https://app.example.test/api/widgets"
	testRedirect       = "https://app.example.test/callback"
	testVerifier       = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"

	ScopeRead   oauth.Scope = "x:read"
	ScopeDraft  oauth.Scope = "x:draft"
	ScopeWrite  oauth.Scope = "x:write"
	ScopeWidget oauth.Scope = "x:widget"
)

var (
	testScopes    = oauth.Scopes{ScopeRead, ScopeDraft, ScopeWrite, ScopeWidget}
	mcpScopes     = []oauth.Scope{ScopeRead, ScopeDraft, ScopeWrite}
	testResources = []ProtectedResource{
		{URL: testResource, Scopes: mcpScopes, DefaultScopes: mcpScopes, RequiredScope: ScopeRead},
		{URL: testWidgetResource, Scopes: []oauth.Scope{ScopeWidget}, DefaultScopes: []oauth.Scope{ScopeWidget}, RequiredScope: ScopeWidget},
	}
)

type oauthFixture struct {
	store    *memoryOAuth
	recorder *oauthRecorder
	members  fakeMembers
	public   ed25519.PublicKey
	service  *Service
	user     users.User
	clientID string
}

func newOAuthFixture(t *testing.T) *oauthFixture {
	t.Helper()

	store := newMemoryOAuth()
	recorder := &oauthRecorder{}
	members := fakeMembers{m: store, removed: map[uuid.UUID]bool{}}

	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("key: %v", err)
	}

	svc := NewService(Config{
		App:             "app",
		Scopes:          testScopes,
		Issuer:          testIssuer,
		ConsentPath:     "/connect",
		Resources:       testResources,
		AccessTokenTTL:  10 * time.Minute,
		RefreshTokenTTL: 30 * 24 * time.Hour,
		GrantMaxAge:     90 * 24 * time.Hour,
	}, store.repos(), Dependencies{Fetcher: unusedFetcher{}, Signer: testSigner{key: private}, Members: members, Recorder: recorder})
	svc.now = fixedClock

	user := users.User{ID: uuid.New(), Email: "ada@example.com"}
	store.users[user.ID] = user

	registered, err := svc.Register(t.Context(), RegistrationRequest{ClientName: "Test app", RedirectURIs: []string{testRedirect}})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	return &oauthFixture{store: store, recorder: recorder, members: members, public: public, service: svc, user: user, clientID: registered.Client.ID}
}

func (f *oauthFixture) claims(t *testing.T, raw, resource string) accesstoken.Claims {
	t.Helper()

	keys := func(context.Context, string) (ed25519.PublicKey, error) { return f.public, nil }

	claims, err := accesstoken.Parse(t.Context(), raw, keys, accesstoken.Expected{Issuer: testIssuer, Audience: resource, Now: fixedClock()})
	if err != nil {
		t.Fatalf("Parse access token for %s: %v", resource, err)
	}

	return claims
}

func (f *oauthFixture) refresh(t *testing.T, refreshToken string) (IssuedTokens, error) {
	t.Helper()

	return f.service.Exchange(t.Context(), TokenRequest{GrantType: "refresh_token", RefreshToken: refreshToken, ClientID: f.clientID})
}

func testChallenge() string {
	sum := sha256.Sum256([]byte(testVerifier))

	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (f *oauthFixture) authorize(t *testing.T, scope string) string {
	t.Helper()

	result, err := f.service.Authorize(t.Context(), AuthorizeRequest{
		ResponseType:        "code",
		ClientID:            f.clientID,
		RedirectURI:         testRedirect,
		CodeChallenge:       testChallenge(),
		CodeChallengeMethod: "S256",
		State:               "xyz",
		Scope:               scope,
		Resource:            testResource,
	})
	if err != nil {
		t.Fatalf("Authorize: %v", err)
	}

	return result.RequestToken
}

func (f *oauthFixture) approve(t *testing.T, request string, scopes ...oauth.Scope) string {
	t.Helper()

	redirect, err := f.service.Approve(t.Context(), f.user.ID, request, scopes)
	if err != nil {
		t.Fatalf("Approve: %v", err)
	}

	parsed, err := url.Parse(redirect)
	if err != nil {
		t.Fatalf("parse redirect: %v", err)
	}

	return parsed.Query().Get("code")
}

func (f *oauthFixture) exchangeCode(t *testing.T, code string) IssuedTokens {
	t.Helper()

	response, err := f.service.Exchange(t.Context(), TokenRequest{
		GrantType:    "authorization_code",
		Code:         code,
		CodeVerifier: testVerifier,
		RedirectURI:  testRedirect,
		ClientID:     f.clientID,
	})
	if err != nil {
		t.Fatalf("Exchange: %v", err)
	}

	return response
}

func oauthCode(err error) oauth.ErrorCode {
	oauthErr, ok := oauth.AsError(err)
	if !ok {
		return ""
	}

	return oauthErr.Code
}

func TestAuthorizeRejectsBeforeRedirectingForUnknownClientOrRedirect(t *testing.T) {
	f := newOAuthFixture(t)

	tests := map[string]AuthorizeRequest{
		"unknown client":   {ClientID: "app_client_missing", RedirectURI: testRedirect},
		"unregistered uri": {ClientID: f.clientID, RedirectURI: "https://evil.example.test/cb"},
	}

	for name, request := range tests {
		result, err := f.service.Authorize(t.Context(), request)

		oauthErr, ok := oauth.AsError(err)
		if !ok || oauthErr.Redirect || result.RedirectURI != "" {
			t.Errorf("%s: err = %v, redirect %q; want a non-redirectable error", name, err, result.RedirectURI)
		}
	}
}

func TestAuthorizeRedirectableErrors(t *testing.T) {
	f := newOAuthFixture(t)
	valid := AuthorizeRequest{
		ResponseType:        "code",
		ClientID:            f.clientID,
		RedirectURI:         testRedirect,
		CodeChallenge:       testChallenge(),
		CodeChallengeMethod: "S256",
	}

	tests := []struct {
		name   string
		mutate func(r *AuthorizeRequest)
		code   oauth.ErrorCode
	}{
		{name: "token response type", mutate: func(r *AuthorizeRequest) { r.ResponseType = "token" }, code: oauth.ErrUnsupportedResponseType},
		{name: "plain pkce", mutate: func(r *AuthorizeRequest) { r.CodeChallengeMethod = "plain" }, code: oauth.ErrInvalidRequest},
		{name: "missing pkce", mutate: func(r *AuthorizeRequest) { r.CodeChallenge = "" }, code: oauth.ErrInvalidRequest},
		{name: "other resource", mutate: func(r *AuthorizeRequest) { r.Resource = "https://other.example.test/mcp" }, code: oauth.ErrInvalidTarget},
		{name: "unknown scope", mutate: func(r *AuthorizeRequest) { r.Scope = "admin" }, code: oauth.ErrInvalidScope},
	}

	for _, tt := range tests {
		request := valid
		tt.mutate(&request)

		result, err := f.service.Authorize(t.Context(), request)

		oauthErr, ok := oauth.AsError(err)
		if !ok || oauthErr.Code != tt.code || !oauthErr.Redirect || result.RedirectURI != testRedirect {
			t.Errorf("%s: err = %v, redirect %q", tt.name, err, result.RedirectURI)
		}
	}
}

func TestAuthorizeDefaultsToAllScopesAndOnlyStoresHashes(t *testing.T) {
	f := newOAuthFixture(t)
	request := f.authorize(t, "")

	pending, err := f.service.PendingRequest(t.Context(), request)
	if err != nil {
		t.Fatalf("PendingRequest: %v", err)
	}

	if !slices.Equal(pending.Scopes, mcpScopes) {
		t.Errorf("scopes = %v, want %v", pending.Scopes, mcpScopes)
	}

	if bytes.Equal(f.store.authorizations[0].requestHash, []byte(request)) || !bytes.Equal(f.store.authorizations[0].requestHash, token.Hash(request)) {
		t.Error("request token stored in plaintext")
	}
}

func TestApproveRedirectsWithCodeStateAndIssuer(t *testing.T) {
	f := newOAuthFixture(t)

	redirect, err := f.service.Approve(t.Context(), f.user.ID, f.authorize(t, ""), []oauth.Scope{ScopeRead})
	if err != nil {
		t.Fatalf("Approve: %v", err)
	}

	parsed, _ := url.Parse(redirect)
	query := parsed.Query()

	if !strings.HasPrefix(redirect, testRedirect+"?") || query.Get("code") == "" || query.Get("state") != "xyz" || query.Get("iss") != testIssuer {
		t.Errorf("redirect = %s", redirect)
	}

	if !slices.Equal(f.recorder.consents, []telemetry.ConsentDecision{telemetry.ConsentApproved}) {
		t.Errorf("consents = %v", f.recorder.consents)
	}
}

func TestApproveRequiresReadAndOnlyRequestedScopes(t *testing.T) {
	f := newOAuthFixture(t)

	for name, scopes := range map[string][]oauth.Scope{
		"without read":        {ScopeDraft},
		"write without read":  {ScopeWrite},
		"wider than request":  {ScopeRead, ScopeDraft},
		"wider write request": {ScopeRead, ScopeWrite},
	} {
		_, err := f.service.Approve(t.Context(), f.user.ID, f.authorize(t, "x:read"), scopes)
		if !errors.Is(err, errs.ErrConflict) {
			t.Errorf("%s: err = %v, want ErrConflict", name, err)
		}
	}
}

func TestApproveIndependentWriteScope(t *testing.T) {
	f := newOAuthFixture(t)
	tokens := f.exchangeCode(t, f.approve(t, f.authorize(t, "x:read x:draft x:write"), ScopeRead, ScopeWrite))

	if tokens.Scope != "x:read x:write" {
		t.Fatalf("scope = %q, want x:read x:write", tokens.Scope)
	}

	if claims := f.claims(t, tokens.AccessToken, testResource); claims.Scope != "x:read x:write" {
		t.Errorf("token scope = %q, want x:read x:write", claims.Scope)
	}
}

func TestDenyRedirectsWithAccessDenied(t *testing.T) {
	f := newOAuthFixture(t)
	request := f.authorize(t, "")

	redirect, err := f.service.Deny(t.Context(), request)
	if err != nil {
		t.Fatalf("Deny: %v", err)
	}

	parsed, _ := url.Parse(redirect)
	if parsed.Query().Get("error") != "access_denied" || parsed.Query().Get("state") != "xyz" {
		t.Errorf("redirect = %s", redirect)
	}

	if _, err := f.service.PendingRequest(t.Context(), request); !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("denied request still pending: %v", err)
	}
}

func TestCodeExchangeIssuesASignedAccessTokenAndAHashedRefreshToken(t *testing.T) {
	f := newOAuthFixture(t)
	tokens := f.exchangeCode(t, f.approve(t, f.authorize(t, ""), ScopeRead))

	if !strings.HasPrefix(tokens.RefreshToken, "app_rt_") {
		t.Errorf("refresh token = %q", tokens.RefreshToken)
	}

	if tokens.Scope != "x:read" || tokens.ExpiresIn != 600 {
		t.Errorf("scope %q expires_in %d", tokens.Scope, tokens.ExpiresIn)
	}

	if len(f.store.tokens) != 1 || f.store.tokens[0].Kind != TokenKindRefresh || bytes.Contains(f.store.tokens[0].TokenHash, []byte("app_")) {
		t.Errorf("stored %+v, want only the refresh token's hash", f.store.tokens)
	}

	claims := f.claims(t, tokens.AccessToken, testResource)
	if claims.Subject != f.user.ID || claims.Email != f.user.Email || claims.Scope != "x:read" || claims.ClientID != f.clientID {
		t.Errorf("claims = %+v", claims)
	}

	if claims.Expiry().Sub(fixedClock()) != 10*time.Minute {
		t.Errorf("expires %s after issue, want 10m", claims.Expiry().Sub(fixedClock()))
	}
}

func TestCodeExchangeRejections(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(r *TokenRequest)
		code   oauth.ErrorCode
	}{
		{name: "wrong verifier", mutate: func(r *TokenRequest) { r.CodeVerifier = strings.Repeat("a", 43) }, code: oauth.ErrInvalidGrant},
		{name: "wrong redirect", mutate: func(r *TokenRequest) { r.RedirectURI = "https://app.example.test/other" }, code: oauth.ErrInvalidGrant},
		{name: "wrong resource", mutate: func(r *TokenRequest) { r.Resource = "https://other.example.test/mcp" }, code: oauth.ErrInvalidTarget},
		{name: "unknown client", mutate: func(r *TokenRequest) { r.ClientID = "app_client_other" }, code: oauth.ErrInvalidClient},
		{name: "unknown grant type", mutate: func(r *TokenRequest) { r.GrantType = "password" }, code: oauth.ErrUnsupportedGrantType},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOAuthFixture(t)
			request := TokenRequest{
				GrantType:    "authorization_code",
				Code:         f.approve(t, f.authorize(t, ""), ScopeRead),
				CodeVerifier: testVerifier,
				RedirectURI:  testRedirect,
				ClientID:     f.clientID,
			}
			tt.mutate(&request)

			if _, err := f.service.Exchange(t.Context(), request); oauthCode(err) != tt.code {
				t.Errorf("err = %v, want %s", err, tt.code)
			}
		})
	}
}

func TestCodeReuseRevokesTheGrant(t *testing.T) {
	f := newOAuthFixture(t)
	code := f.approve(t, f.authorize(t, ""), ScopeRead)
	tokens := f.exchangeCode(t, code)

	_, err := f.service.Exchange(t.Context(), TokenRequest{GrantType: "authorization_code", Code: code, CodeVerifier: testVerifier, ClientID: f.clientID})
	if oauthCode(err) != oauth.ErrInvalidGrant {
		t.Fatalf("reuse err = %v, want invalid_grant", err)
	}

	if _, err := f.refresh(t, tokens.RefreshToken); oauthCode(err) != oauth.ErrInvalidGrant {
		t.Errorf("refresh still works after code reuse: %v", err)
	}

	if !slices.Contains(f.recorder.tokens, telemetry.OAuthOutcomeReuseDetected) {
		t.Errorf("token outcomes = %v, want reuse_detected", f.recorder.tokens)
	}
}

func TestRefreshRotatesAndReplayRevokesTheGrant(t *testing.T) {
	f := newOAuthFixture(t)
	first := f.exchangeCode(t, f.approve(t, f.authorize(t, ""), ScopeRead, ScopeDraft))
	refresh := TokenRequest{GrantType: "refresh_token", RefreshToken: first.RefreshToken, ClientID: f.clientID}

	second, err := f.service.Exchange(t.Context(), refresh)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}

	if second.RefreshToken == first.RefreshToken || f.claims(t, second.AccessToken, testResource).ID == f.claims(t, first.AccessToken, testResource).ID {
		t.Fatal("refresh did not rotate the tokens")
	}

	narrowed, err := f.service.Exchange(t.Context(), TokenRequest{GrantType: "refresh_token", RefreshToken: second.RefreshToken, ClientID: f.clientID, Scope: "x:read"})
	if err != nil || narrowed.Scope != "x:read" {
		t.Fatalf("narrowing refresh = %+v, %v", narrowed, err)
	}

	if _, err := f.service.Exchange(t.Context(), refresh); oauthCode(err) != oauth.ErrInvalidGrant {
		t.Fatalf("replay err = %v, want invalid_grant", err)
	}

	if _, err := f.refresh(t, narrowed.RefreshToken); oauthCode(err) != oauth.ErrInvalidGrant {
		t.Errorf("the grant survived a refresh replay: %v", err)
	}
}

func TestRefreshCannotWidenScope(t *testing.T) {
	f := newOAuthFixture(t)
	tokens := f.exchangeCode(t, f.approve(t, f.authorize(t, ""), ScopeRead))

	_, err := f.service.Exchange(t.Context(), TokenRequest{GrantType: "refresh_token", RefreshToken: tokens.RefreshToken, ClientID: f.clientID, Scope: "x:read x:draft"})
	if oauthCode(err) != oauth.ErrInvalidScope {
		t.Errorf("err = %v, want invalid_scope", err)
	}
}

func TestReapprovalWithFewerScopesNarrowsTheNextRefresh(t *testing.T) {
	f := newOAuthFixture(t)
	tokens := f.exchangeCode(t, f.approve(t, f.authorize(t, ""), ScopeRead, ScopeDraft))

	f.approve(t, f.authorize(t, ""), ScopeRead)

	refreshed, err := f.refresh(t, tokens.RefreshToken)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}

	if claims := f.claims(t, refreshed.AccessToken, testResource); claims.Scope != "x:read" {
		t.Errorf("refreshed scope = %q, want x:read after the user removed x:draft", claims.Scope)
	}
}

func TestRevokeGrantEndsRefreshAndIsTenantScoped(t *testing.T) {
	f := newOAuthFixture(t)
	tokens := f.exchangeCode(t, f.approve(t, f.authorize(t, ""), ScopeRead))
	grantID := f.claims(t, tokens.AccessToken, testResource).GrantID

	if err := f.service.RevokeGrant(t.Context(), uuid.New(), grantID); !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("another user revoked the grant: %v", err)
	}

	if err := f.service.RevokeGrant(t.Context(), f.user.ID, grantID); err != nil {
		t.Fatalf("RevokeGrant: %v", err)
	}

	if _, err := f.refresh(t, tokens.RefreshToken); oauthCode(err) != oauth.ErrInvalidGrant {
		t.Errorf("refresh works after revocation: %v", err)
	}
}

func TestLosingAccessToTheAppEndsTheGrant(t *testing.T) {
	f := newOAuthFixture(t)
	tokens := f.exchangeCode(t, f.approve(t, f.authorize(t, ""), ScopeRead))
	f.members.removed[f.user.ID] = true

	if _, err := f.refresh(t, tokens.RefreshToken); oauthCode(err) != oauth.ErrInvalidGrant {
		t.Fatalf("refresh after losing access = %v, want invalid_grant", err)
	}

	if len(f.store.grants) != 0 {
		t.Errorf("grants = %v, want the grant deleted", f.store.grants)
	}

	if _, err := f.service.Approve(t.Context(), f.user.ID, f.authorize(t, ""), []oauth.Scope{ScopeRead}); !errors.Is(err, errs.ErrNotAllowed) {
		t.Errorf("Approve without access = %v, want %v", err, errs.ErrNotAllowed)
	}
}

func TestRevokeResourcesOnlyEndsThatAppsGrants(t *testing.T) {
	f := newOAuthFixture(t)
	mcp := f.exchangeCode(t, f.approve(t, f.authorize(t, ""), ScopeRead))

	widget, err := f.service.Authorize(t.Context(), AuthorizeRequest{ResponseType: "code", ClientID: f.clientID, RedirectURI: testRedirect, CodeChallenge: testChallenge(), CodeChallengeMethod: "S256", Scope: "x:widget"})
	if err != nil {
		t.Fatalf("Authorize widget: %v", err)
	}

	widgetTokens := f.exchangeCode(t, f.approve(t, widget.RequestToken, ScopeWidget))

	if err := f.service.RevokeResources(t.Context(), f.user.ID, []string{testWidgetResource}); err != nil {
		t.Fatalf("RevokeResources: %v", err)
	}

	if _, err := f.refresh(t, widgetTokens.RefreshToken); oauthCode(err) != oauth.ErrInvalidGrant {
		t.Errorf("widget refresh = %v, want invalid_grant", err)
	}

	if _, err := f.refresh(t, mcp.RefreshToken); err != nil {
		t.Errorf("mcp refresh = %v, want it kept", err)
	}
}

func TestRevokeEndpointWithRefreshTokenDisconnectsTheApp(t *testing.T) {
	f := newOAuthFixture(t)
	tokens := f.exchangeCode(t, f.approve(t, f.authorize(t, ""), ScopeRead))

	if err := f.service.Revoke(t.Context(), tokens.RefreshToken, f.clientID, ""); err != nil {
		t.Fatalf("Revoke: %v", err)
	}

	if _, err := f.refresh(t, tokens.RefreshToken); oauthCode(err) != oauth.ErrInvalidGrant {
		t.Errorf("refresh works after revocation: %v", err)
	}

	if err := f.service.Revoke(t.Context(), "app_rt_unknown", f.clientID, ""); err != nil {
		t.Errorf("unknown token revocation should succeed: %v", err)
	}
}

func TestConfidentialClientNeedsItsSecret(t *testing.T) {
	f := newOAuthFixture(t)

	registered, err := f.service.Register(t.Context(), RegistrationRequest{RedirectURIs: []string{testRedirect}, TokenEndpointAuthMethod: "client_secret_post"})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	if registered.ClientSecret == "" || bytes.Equal(registered.Client.ClientSecretHash, []byte(registered.ClientSecret)) {
		t.Fatal("secret missing or stored in plaintext")
	}

	if _, err := f.service.Exchange(t.Context(), TokenRequest{GrantType: "refresh_token", RefreshToken: "x", ClientID: registered.Client.ID, ClientSecret: "wrong"}); oauthCode(err) != oauth.ErrInvalidClient {
		t.Errorf("wrong secret err = %v, want invalid_client", err)
	}
}

func TestRegisterValidatesMetadata(t *testing.T) {
	f := newOAuthFixture(t)

	tests := map[string]RegistrationRequest{
		"no redirect":     {},
		"http redirect":   {RedirectURIs: []string{"http://example.test/cb"}},
		"implicit grant":  {RedirectURIs: []string{testRedirect}, GrantTypes: []string{"implicit"}},
		"token response":  {RedirectURIs: []string{testRedirect}, ResponseTypes: []string{"token"}},
		"jwt auth method": {RedirectURIs: []string{testRedirect}, TokenEndpointAuthMethod: "private_key_jwt"},
	}

	for name, request := range tests {
		if _, err := f.service.Register(t.Context(), request); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestSecondResourceScopeSeparation(t *testing.T) {
	f := newOAuthFixture(t)

	if _, err := f.service.Authorize(t.Context(), AuthorizeRequest{
		ResponseType:        "code",
		ClientID:            f.clientID,
		RedirectURI:         testRedirect,
		CodeChallenge:       testChallenge(),
		CodeChallengeMethod: "S256",
		Scope:               "x:widget",
		Resource:            testResource,
	}); oauthCode(err) != oauth.ErrInvalidScope {
		t.Errorf("x:widget on mcp resource = %v, want invalid_scope", err)
	}

	res, err := f.service.Authorize(t.Context(), AuthorizeRequest{
		ResponseType:        "code",
		ClientID:            f.clientID,
		RedirectURI:         testRedirect,
		CodeChallenge:       testChallenge(),
		CodeChallengeMethod: "S256",
		Scope:               "x:widget",
		Resource:            testWidgetResource,
	})
	if err != nil {
		t.Fatalf("Authorize widget: %v", err)
	}

	code := f.approve(t, res.RequestToken, ScopeWidget)
	tokens := f.exchangeCode(t, code)

	keys := func(context.Context, string) (ed25519.PublicKey, error) { return f.public, nil }
	if _, err := accesstoken.Parse(t.Context(), tokens.AccessToken, keys, accesstoken.Expected{Issuer: testIssuer, Audience: testResource, Now: fixedClock()}); !errors.Is(err, accesstoken.ErrInvalid) {
		t.Errorf("widget token accepted for mcp resource: %v", err)
	}

	if claims := f.claims(t, tokens.AccessToken, testWidgetResource); claims.Scope != "x:widget" {
		t.Errorf("widget claims = %+v", claims)
	}
}

func TestAuthorizePicksTheResourceFromTheScopes(t *testing.T) {
	f := newOAuthFixture(t)
	request := AuthorizeRequest{ResponseType: "code", ClientID: f.clientID, RedirectURI: testRedirect, CodeChallenge: testChallenge(), CodeChallengeMethod: "S256"}

	tests := []struct {
		name     string
		scope    string
		resource string
		code     oauth.ErrorCode
	}{
		{name: "widget scope", scope: "x:widget", resource: testWidgetResource},
		{name: "mcp scopes", scope: "x:read x:draft", resource: testResource},
		{name: "no scope and no resource", code: oauth.ErrInvalidTarget},
		{name: "scopes of two resources", scope: "x:read x:widget", code: oauth.ErrInvalidTarget},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request.Scope = tt.scope

			result, err := f.service.Authorize(t.Context(), request)
			if oauthCode(err) != tt.code {
				t.Fatalf("err = %v, want %q", err, tt.code)
			}

			if tt.code != "" {
				return
			}

			pending, err := f.service.PendingRequest(t.Context(), result.RequestToken)
			if err != nil || pending.Resource != tt.resource {
				t.Errorf("resource = %q (%v), want %q", pending.Resource, err, tt.resource)
			}
		})
	}
}
