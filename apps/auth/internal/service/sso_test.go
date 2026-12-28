package service

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/token"
)

const verifier = "verifier-verifier-verifier-verifier-verifier-1"

func proofFor(session string) string {
	sum := sha256.Sum256([]byte(session))

	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func challenge() string {
	sum := sha256.Sum256([]byte(verifier))

	return base64.RawURLEncoding.EncodeToString(sum[:])
}

type ssoFixture struct {
	person         domain.Member
	signIn         domain.SignIn
	members        *fakeMembers
	authorizations *fakeAuthorizations
	links          *fakeLinks
	sessions       *fakeSessions
	events         *fakePublisher
	service        *SSOService
}

func newSSOFixture() *ssoFixture {
	f := &ssoFixture{
		person:         member("ada@example.com", false, admin("cal"), allow("eml")),
		authorizations: newFakeAuthorizations(),
		links:          &fakeLinks{byHash: map[string]domain.Link{}},
		sessions:       &fakeSessions{byHash: map[string]session.Session{}},
		events:         &fakePublisher{},
	}
	f.signIn = domain.SignIn{UserID: f.person.ID, SessionID: uuid.New()}
	f.members = newFakeMembers(f.person)
	access := NewAccessService(f.members, f.events, &fakeGrants{}, testClients())
	f.service = NewSSOService(SSODeps{
		Clients:        testClients(),
		Issuer:         "https://auth.example.com",
		Members:        f.members,
		Authorizations: f.authorizations,
		Links:          f.links,
		Sessions:       f.sessions,
		Access:         access,
		Events:         f.events,
	})
	f.service.now = fixedClock

	return f
}

func validAuthorize(clientID string) AuthorizeRequest {
	return AuthorizeRequest{
		ClientID:            clientID,
		RedirectURI:         "https://" + clientID + ".example.com/auth/google/callback",
		State:               "state-1",
		Nonce:               "nonce-1",
		CodeChallenge:       challenge(),
		CodeChallengeMethod: "S256",
	}
}

func redirectQuery(t *testing.T, redirectTo, wantPrefix string) url.Values {
	t.Helper()

	if !strings.HasPrefix(redirectTo, wantPrefix+"?") {
		t.Fatalf("redirect = %q, want %s?…", redirectTo, wantPrefix)
	}

	parsed, err := url.Parse(redirectTo)
	if err != nil {
		t.Fatalf("parse redirect: %v", err)
	}

	return parsed.Query()
}

func TestAuthorizeRefusesUnregisteredClientsWithoutRedirecting(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(r *AuthorizeRequest)
		code   oauth.ErrorCode
	}{
		{name: "unknown client", mutate: func(r *AuthorizeRequest) { r.ClientID = "evil" }, code: oauth.ErrInvalidClient},
		{name: "another app's redirect", mutate: func(r *AuthorizeRequest) { r.RedirectURI = "https://fin.example.com/auth/google/callback" }, code: oauth.ErrInvalidRequest},
		{name: "a lookalike redirect", mutate: func(r *AuthorizeRequest) { r.RedirectURI = "https://cal.example.com/auth/google/callback/../../evil" }, code: oauth.ErrInvalidRequest},
		{name: "an outside redirect", mutate: func(r *AuthorizeRequest) { r.RedirectURI = "https://evil.example.net/auth/google/callback" }, code: oauth.ErrInvalidRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newSSOFixture()
			request := validAuthorize("cal")
			tt.mutate(&request)

			result, err := f.service.Authorize(t.Context(), request, &f.signIn)

			oauthErr, ok := oauth.AsError(err)
			if !ok || oauthErr.Code != tt.code {
				t.Fatalf("Authorize error = %v, want %s", err, tt.code)
			}

			if result != (AuthorizeResult{}) {
				t.Errorf("result = %+v, want no redirect", result)
			}
		})
	}
}

func TestAuthorizeSendsBadRequestsBackToTheApp(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(r *AuthorizeRequest)
	}{
		{name: "plain PKCE", mutate: func(r *AuthorizeRequest) { r.CodeChallengeMethod = "plain" }},
		{name: "malformed challenge", mutate: func(r *AuthorizeRequest) { r.CodeChallenge = "short" }},
		{name: "missing nonce", mutate: func(r *AuthorizeRequest) { r.Nonce = "" }},
		{name: "missing state", mutate: func(r *AuthorizeRequest) { r.State = "" }},
		{name: "huge state", mutate: func(r *AuthorizeRequest) { r.State = strings.Repeat("s", 513) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newSSOFixture()
			request := validAuthorize("cal")
			tt.mutate(&request)

			result, err := f.service.Authorize(t.Context(), request, &f.signIn)
			if err != nil {
				t.Fatalf("Authorize: %v", err)
			}

			query := redirectQuery(t, result.RedirectTo, "https://cal.example.com/auth/google/callback")
			if query.Get("error") != "invalid_request" || query.Get("iss") != "https://auth.example.com" {
				t.Errorf("query = %v, want invalid_request from the issuer", query)
			}

			if len(f.authorizations.created) != 0 {
				t.Errorf("created %d authorizations, want 0", len(f.authorizations.created))
			}
		})
	}
}

func TestAuthorizeSignedInIssuesACodeOnlyWithAccess(t *testing.T) {
	tests := []struct {
		app       string
		wantError string
	}{
		{app: "cal"},
		{app: "fin", wantError: "access_denied"},
	}

	for _, tt := range tests {
		t.Run(tt.app, func(t *testing.T) {
			f := newSSOFixture()

			result, err := f.service.Authorize(t.Context(), validAuthorize(tt.app), &f.signIn)
			if err != nil {
				t.Fatalf("Authorize: %v", err)
			}

			query := redirectQuery(t, result.RedirectTo, "https://"+tt.app+".example.com/auth/google/callback")
			if query.Get("state") != "state-1" {
				t.Errorf("state = %q, want state-1", query.Get("state"))
			}

			if query.Get("error") != tt.wantError {
				t.Fatalf("error = %q, want %q", query.Get("error"), tt.wantError)
			}

			if tt.wantError != "" {
				if query.Has("code") || len(f.authorizations.created) != 0 {
					t.Errorf("issued a code without access: %v", query)
				}

				return
			}

			stored, ok := f.authorizations.codes[string(token.Hash(query.Get("code")))]
			if !ok {
				t.Fatal("the code in the redirect is not stored by its hash")
			}

			if *stored.UserID != f.person.ID || *stored.SessionID != f.signIn.SessionID || stored.Nonce != "nonce-1" {
				t.Errorf("stored = %+v, want the person, session and nonce", stored)
			}

			if !stored.ExpiresAt.Equal(fixedNow.Add(codeTTL)) {
				t.Errorf("code expires at %v, want %v", stored.ExpiresAt, fixedNow.Add(codeTTL))
			}
		})
	}
}

func TestAuthorizeSignedOutStoresTheRequest(t *testing.T) {
	f := newSSOFixture()

	result, err := f.service.Authorize(t.Context(), validAuthorize("cal"), nil)
	if err != nil {
		t.Fatalf("Authorize: %v", err)
	}

	if result.RedirectTo != "" || len(result.RequestToken) != 43 {
		t.Fatalf("result = %+v, want only a request token", result)
	}

	client, expiresAt, err := f.service.Pending(t.Context(), result.RequestToken)
	if err != nil {
		t.Fatalf("Pending: %v", err)
	}

	if client.ID != "cal" || !expiresAt.Equal(fixedNow.Add(requestTTL)) {
		t.Errorf("pending = %s until %v", client.ID, expiresAt)
	}

	redirectTo, err := f.service.Continue(t.Context(), result.RequestToken, f.signIn)
	if err != nil {
		t.Fatalf("Continue: %v", err)
	}

	query := redirectQuery(t, redirectTo, "https://cal.example.com/auth/google/callback")
	if query.Get("state") != "state-1" || query.Get("code") == "" {
		t.Errorf("query = %v, want the code and the original state", query)
	}

	if _, err := f.service.Continue(t.Context(), result.RequestToken, f.signIn); !errors.Is(err, domain.ErrRequestExpired) {
		t.Errorf("second Continue error = %v, want %v", err, domain.ErrRequestExpired)
	}
}

func TestContinueWithoutAccessSendsAccessDenied(t *testing.T) {
	f := newSSOFixture()

	result, err := f.service.Authorize(t.Context(), validAuthorize("fin"), nil)
	if err != nil {
		t.Fatalf("Authorize: %v", err)
	}

	redirectTo, err := f.service.Continue(t.Context(), result.RequestToken, f.signIn)
	if err != nil {
		t.Fatalf("Continue: %v", err)
	}

	query := redirectQuery(t, redirectTo, "https://fin.example.com/auth/google/callback")
	if query.Get("error") != "access_denied" || query.Has("code") {
		t.Errorf("query = %v, want access_denied", query)
	}
}

func issueCode(t *testing.T, f *ssoFixture) string {
	t.Helper()

	result, err := f.service.Authorize(t.Context(), validAuthorize("cal"), &f.signIn)
	if err != nil {
		t.Fatalf("Authorize: %v", err)
	}

	parsed, err := url.Parse(result.RedirectTo)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	return parsed.Query().Get("code")
}

func validExchange(code string) TokenRequest {
	return TokenRequest{
		ClientID:     "cal",
		GrantType:    "authorization_code",
		Code:         code,
		RedirectURI:  "https://cal.example.com/auth/google/callback",
		CodeVerifier: verifier,
		SessionProof: proofFor("cal-session"),
	}
}

func TestExchangeReturnsTheClaims(t *testing.T) {
	f := newSSOFixture()

	claims, err := f.service.Exchange(t.Context(), validExchange(issueCode(t, f)))
	if err != nil {
		t.Fatalf("Exchange: %v", err)
	}

	want := domain.Claims{
		UserID:    f.person.ID,
		GoogleSub: *f.person.GoogleSub,
		Email:     "ada@example.com",
		IsAdmin:   true,
		SessionID: f.signIn.SessionID,
		Nonce:     "nonce-1",
	}
	if claims != want {
		t.Errorf("claims = %+v, want %+v", claims, want)
	}
}

func TestExchangeRejections(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(f *ssoFixture, r *TokenRequest)
		code   oauth.ErrorCode
	}{
		{name: "unknown app", mutate: func(_ *ssoFixture, r *TokenRequest) { r.ClientID = "evil" }, code: oauth.ErrInvalidClient},
		{name: "another app's code", mutate: func(_ *ssoFixture, r *TokenRequest) {
			r.ClientID, r.RedirectURI = "fin", "https://fin.example.com/auth/google/callback"
		}, code: oauth.ErrInvalidGrant},
		{name: "no PKCE verifier", mutate: func(_ *ssoFixture, r *TokenRequest) { r.CodeVerifier = "" }, code: oauth.ErrInvalidGrant},
		{name: "no session proof", mutate: func(_ *ssoFixture, r *TokenRequest) { r.SessionProof = "" }, code: oauth.ErrInvalidRequest},
		{name: "a malformed session proof", mutate: func(_ *ssoFixture, r *TokenRequest) { r.SessionProof = strings.Repeat("!", 43) }, code: oauth.ErrInvalidRequest},
		{name: "wrong redirect", mutate: func(_ *ssoFixture, r *TokenRequest) { r.RedirectURI = "https://cal.example.com/other" }, code: oauth.ErrInvalidGrant},
		{name: "no redirect", mutate: func(_ *ssoFixture, r *TokenRequest) { r.RedirectURI = "" }, code: oauth.ErrInvalidGrant},
		{name: "wrong verifier", mutate: func(_ *ssoFixture, r *TokenRequest) { r.CodeVerifier = strings.Repeat("v", 43) }, code: oauth.ErrInvalidGrant},
		{name: "unknown code", mutate: func(_ *ssoFixture, r *TokenRequest) { r.Code = "nope" }, code: oauth.ErrInvalidGrant},
		{name: "wrong grant type", mutate: func(_ *ssoFixture, r *TokenRequest) { r.GrantType = "refresh_token" }, code: oauth.ErrUnsupportedGrantType},
		{name: "access removed after the code", mutate: func(f *ssoFixture, _ *TokenRequest) {
			m := f.members.byID[f.person.ID]
			m.Access = nil
			f.members.byID[f.person.ID] = m
		}, code: oauth.ErrInvalidGrant},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newSSOFixture()
			request := validExchange(issueCode(t, f))
			tt.mutate(f, &request)

			_, err := f.service.Exchange(t.Context(), request)

			oauthErr, ok := oauth.AsError(err)
			if !ok || oauthErr.Code != tt.code {
				t.Fatalf("Exchange error = %v, want %s", err, tt.code)
			}

			if len(f.links.byHash) != 0 {
				t.Errorf("links = %v, want none after a refused exchange", f.links.byHash)
			}
		})
	}
}

func TestExchangeCodeWorksOnce(t *testing.T) {
	f := newSSOFixture()
	request := validExchange(issueCode(t, f))

	if _, err := f.service.Exchange(t.Context(), request); err != nil {
		t.Fatalf("first Exchange: %v", err)
	}

	if _, err := f.service.Exchange(t.Context(), request); err == nil {
		t.Fatal("second Exchange succeeded, want invalid_grant")
	}
}

func TestExchangeRefusesAnExpiredCode(t *testing.T) {
	f := newSSOFixture()
	request := validExchange(issueCode(t, f))
	f.authorizations.now = func() time.Time { return fixedNow.Add(codeTTL) }

	_, err := f.service.Exchange(t.Context(), request)

	if oauthErr, ok := oauth.AsError(err); !ok || oauthErr.Code != oauth.ErrInvalidGrant {
		t.Fatalf("Exchange error = %v, want %s for a code past its 60 seconds", err, oauth.ErrInvalidGrant)
	}
}

func TestExchangeWithAWrongVerifierBurnsTheCode(t *testing.T) {
	f := newSSOFixture()
	request := validExchange(issueCode(t, f))

	wrong := request
	wrong.CodeVerifier = strings.Repeat("v", 43)

	if _, err := f.service.Exchange(t.Context(), wrong); err == nil {
		t.Fatal("Exchange with a wrong verifier succeeded")
	}

	_, err := f.service.Exchange(t.Context(), request)

	if oauthErr, ok := oauth.AsError(err); !ok || oauthErr.Code != oauth.ErrInvalidGrant {
		t.Fatalf("Exchange with the right verifier after a wrong one = %v, want %s", err, oauth.ErrInvalidGrant)
	}

	if len(f.links.byHash) != 0 {
		t.Errorf("links = %v, want none", f.links.byHash)
	}
}

func signedInThrough(t *testing.T, f *ssoFixture, session string) {
	t.Helper()

	request := validExchange(issueCode(t, f))
	request.SessionProof = proofFor(session)

	if _, err := f.service.Exchange(t.Context(), request); err != nil {
		t.Fatalf("Exchange: %v", err)
	}
}

func TestEndSessionSignsTheOtherAppsOut(t *testing.T) {
	f := newSSOFixture()
	signedInThrough(t, f, "cal-session")

	if err := f.service.EndSession(t.Context(), "cal", proofFor("cal-session")); err != nil {
		t.Fatalf("EndSession: %v", err)
	}

	sessionID := f.signIn.SessionID.String()
	want := []string{"eml logout " + sessionID, "fin logout " + sessionID}
	if got := f.events.described(); !slices.Equal(got, want) {
		t.Errorf("events = %v, want %v", got, want)
	}

	if !slices.Equal(f.sessions.deleted, []uuid.UUID{f.signIn.SessionID}) {
		t.Errorf("deleted sessions = %v, want %v", f.sessions.deleted, f.signIn.SessionID)
	}
}

func TestBackChannelOnlyActsOnTheCallersOwnSession(t *testing.T) {
	f := newSSOFixture()
	other := member("grace@example.com", false, allow("cal"))
	f.members.byID[other.ID] = other
	signedInThrough(t, f, "ada-session")

	f.signIn = domain.SignIn{UserID: other.ID, SessionID: uuid.New()}
	signedInThrough(t, f, "grace-session")

	tests := []struct {
		name   string
		client string
		proof  string
	}{
		{name: "a forged proof", client: "cal", proof: proofFor("guessed-session")},
		{name: "a proof of nothing", client: "cal", proof: ""},
		{name: "the session ID instead of a proof", client: "cal", proof: f.signIn.SessionID.String()},
		{name: "another app sending cal's proof", client: "eml", proof: proofFor("ada-session")},
		{name: "an unknown app", client: "evil", proof: proofFor("ada-session")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := f.service.EndSession(t.Context(), tt.client, tt.proof); err == nil {
				t.Fatal("EndSession succeeded, want it refused")
			}

			if err := f.service.Leave(t.Context(), tt.client, tt.proof); err == nil {
				t.Fatal("Leave succeeded, want it refused")
			}

			if len(f.sessions.deleted) != 0 || len(f.events.events) != 0 {
				t.Errorf("deleted %v and published %v, want nothing", f.sessions.deleted, f.events.described())
			}
		})
	}

	t.Run("ada's proof only reaches ada", func(t *testing.T) {
		if err := f.service.Leave(t.Context(), "cal", proofFor("ada-session")); err != nil {
			t.Fatalf("Leave: %v", err)
		}

		if got := f.members.byID[other.ID].Access; !slices.Equal(got, []domain.Access{allow("cal")}) {
			t.Errorf("grace's access = %v, want it untouched", got)
		}

		if got := f.members.byID[f.person.ID].Access; !slices.Equal(got, []domain.Access{allow("eml")}) {
			t.Errorf("ada's access = %v, want only eml left", got)
		}
	})
}

func TestSignOutSignsEveryAppOut(t *testing.T) {
	f := newSSOFixture()

	if err := f.service.SignOut(t.Context(), f.signIn.SessionID); err != nil {
		t.Fatalf("SignOut: %v", err)
	}

	if len(f.events.events) != 3 {
		t.Errorf("events = %v, want one per app", f.events.described())
	}
}

func TestLeaveRemovesTheCallingAppOnly(t *testing.T) {
	f := newSSOFixture()
	signedInThrough(t, f, "cal-session")

	if err := f.service.Leave(t.Context(), "cal", proofFor("cal-session")); err != nil {
		t.Fatalf("Leave: %v", err)
	}

	if got := f.members.byID[f.person.ID].Access; !slices.Equal(got, []domain.Access{allow("eml")}) {
		t.Errorf("access = %v, want only eml", got)
	}

	if len(f.events.events) != 0 {
		t.Errorf("events = %v, want none: cal deletes its own data after leaving", f.events.described())
	}
}

func TestSignedIn(t *testing.T) {
	f := newSSOFixture()
	f.sessions.byHash[string(token.Hash("raw"))] = session.Session{ID: f.signIn.SessionID, UserID: f.person.ID}

	if got, ok := f.service.SignedIn(t.Context(), "raw"); !ok || got != f.signIn {
		t.Errorf("SignedIn = %+v %t, want %+v", got, ok, f.signIn)
	}

	for _, raw := range []string{"", "other"} {
		if _, ok := f.service.SignedIn(t.Context(), raw); ok {
			t.Errorf("SignedIn(%q) = true, want false", raw)
		}
	}
}
