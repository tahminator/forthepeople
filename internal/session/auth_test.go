package session

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/identity"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/users"
)

const sessionTTL = 12 * time.Hour

var errExchangeFailed = errors.New("exchange failed")

type authFixture struct {
	user     users.User
	claims   identity.Claims
	users    *fakeUsers
	sessions *fakeSessions
	identity *fakeIdentity
	recorder *loginRecorder
	service  *AuthService

	setGoogleSubCalls int
	createdUserID     uuid.UUID
	createdHash       []byte
	createdExpiresAt  time.Time
	createdAuthID     *uuid.UUID
	sessionsCreated   int
	upserted          []string
	adminSetTo        []bool
}

func newAuthFixture(t *testing.T) *authFixture {
	t.Helper()

	f := &authFixture{
		user: users.User{
			ID:    uuid.New(),
			Email: "alice@example.com",
		},
		claims: identity.Claims{
			Subject:       "google-subject-1",
			Email:         "alice@example.com",
			EmailVerified: true,
			Name:          new("Alice"),
		},
		recorder: &loginRecorder{},
	}

	f.users = &fakeUsers{
		findByEmail: func(_ context.Context, email string) (users.User, error) {
			if !strings.EqualFold(email, f.user.Email) {
				return users.User{}, errs.ErrNotFound
			}

			return f.user, nil
		},
		findByID: func(_ context.Context, id uuid.UUID) (users.User, error) {
			if id != f.user.ID {
				return users.User{}, errs.ErrNotFound
			}

			return f.user, nil
		},
		setGoogleSub: func(_ context.Context, id uuid.UUID, googleSub string, name *string) error {
			f.setGoogleSubCalls++

			if id != f.user.ID {
				t.Errorf("SetGoogleSub id = %v, want %v", id, f.user.ID)
			}

			if googleSub != f.claims.Subject {
				t.Errorf("SetGoogleSub googleSub = %q, want %q", googleSub, f.claims.Subject)
			}

			if name != f.claims.Name {
				t.Errorf("SetGoogleSub name = %v, want %v", name, f.claims.Name)
			}

			return nil
		},
		upsert: func(_ context.Context, email string) (users.User, error) {
			f.upserted = append(f.upserted, email)
			if strings.EqualFold(email, f.user.Email) {
				return f.user, nil
			}

			return users.User{ID: uuid.New(), Email: email}, nil
		},
		setAdmin: func(_ context.Context, _ uuid.UUID, isAdmin bool) error {
			f.adminSetTo = append(f.adminSetTo, isAdmin)

			return nil
		},
	}

	f.sessions = &fakeSessions{
		create: func(_ context.Context, session NewSession) error {
			f.sessionsCreated++
			f.createdUserID = session.UserID
			f.createdHash = session.TokenHash
			f.createdExpiresAt = session.ExpiresAt
			f.createdAuthID = session.AuthSessionID

			return nil
		},
		deleteExpired: func(context.Context) error {
			return nil
		},
	}

	f.identity = &fakeIdentity{
		exchange: func(context.Context, string, string, string) (identity.Claims, error) {
			return f.claims, nil
		},
	}

	f.service = NewAuthService(f.users, f.sessions, f.identity, f.recorder, sessionTTL)
	f.service.now = fixedClock

	return f
}

func validCallback() LoginCallback {
	return LoginCallback{
		Code:  "auth-code",
		State: "state-1",
		Pending: PendingLogin{
			State:    "state-1",
			Nonce:    "nonce-1",
			Verifier: "verifier-1",
		},
	}
}

func assertLoginOutcomes(t *testing.T, recorder *loginRecorder, want telemetry.LoginOutcome) {
	t.Helper()

	if !slices.Equal(recorder.outcomes, []telemetry.LoginOutcome{want}) {
		t.Errorf("LoginAttempted outcomes = %v, want [%v]", recorder.outcomes, want)
	}
}

func TestBeginLoginPassesPendingValuesToIdentityProvider(t *testing.T) {
	f := newAuthFixture(t)

	var gotState, gotNonce, gotVerifier string

	f.identity.authCodeURL = func(state, nonce, verifier string) string {
		gotState, gotNonce, gotVerifier = state, nonce, verifier

		return "https://accounts.example.test/auth"
	}

	start := f.service.BeginLogin()

	if start.URL != "https://accounts.example.test/auth" {
		t.Errorf("URL = %q, want identity provider URL", start.URL)
	}

	if start.Pending.State == "" || start.Pending.Nonce == "" || start.Pending.Verifier == "" {
		t.Fatalf("pending login has empty values: %+v", start.Pending)
	}

	if start.Pending.State == start.Pending.Nonce {
		t.Errorf("state and nonce must differ, both %q", start.Pending.State)
	}

	if gotState != start.Pending.State || gotNonce != start.Pending.Nonce || gotVerifier != start.Pending.Verifier {
		t.Errorf("AuthCodeURL got (%q, %q, %q), want %+v", gotState, gotNonce, gotVerifier, start.Pending)
	}
}

func TestCompleteLoginRejections(t *testing.T) {
	tests := []struct {
		name        string
		mutate      func(f *authFixture, callback *LoginCallback)
		wantErr     error
		wantOutcome telemetry.LoginOutcome
	}{
		{
			name: "state mismatch",
			mutate: func(_ *authFixture, callback *LoginCallback) {
				callback.State = "forged-state"
			},
			wantErr:     ErrInvalidState,
			wantOutcome: telemetry.LoginInvalidState,
		},
		{
			name: "empty pending state",
			mutate: func(_ *authFixture, callback *LoginCallback) {
				callback.State = ""
				callback.Pending.State = ""
			},
			wantErr:     ErrInvalidState,
			wantOutcome: telemetry.LoginInvalidState,
		},
		{
			name: "unverified email",
			mutate: func(f *authFixture, _ *LoginCallback) {
				f.claims.EmailVerified = false
			},
			wantErr:     errs.ErrNotAllowed,
			wantOutcome: telemetry.LoginNotAllowed,
		},
		{
			name: "email not on allow-list",
			mutate: func(f *authFixture, _ *LoginCallback) {
				f.claims.Email = "mallory@example.com"
			},
			wantErr:     errs.ErrNotAllowed,
			wantOutcome: telemetry.LoginNotAllowed,
		},
		{
			name: "google subject differs from stored subject",
			mutate: func(f *authFixture, _ *LoginCallback) {
				f.user.GoogleSub = new("google-subject-other")
			},
			wantErr:     errs.ErrNotAllowed,
			wantOutcome: telemetry.LoginNotAllowed,
		},
		{
			name: "identity exchange failure",
			mutate: func(f *authFixture, _ *LoginCallback) {
				f.identity.exchange = func(context.Context, string, string, string) (identity.Claims, error) {
					return identity.Claims{}, errExchangeFailed
				}
			},
			wantErr:     errExchangeFailed,
			wantOutcome: telemetry.LoginError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture(t)
			callback := validCallback()

			tt.mutate(f, &callback)

			token, err := f.service.CompleteLogin(t.Context(), callback)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CompleteLogin error = %v, want %v", err, tt.wantErr)
			}

			if token != "" {
				t.Errorf("token = %q, want empty", token)
			}

			if f.setGoogleSubCalls != 0 {
				t.Errorf("SetGoogleSub called %d times, want 0", f.setGoogleSubCalls)
			}

			if f.sessionsCreated != 0 {
				t.Errorf("sessions created = %d, want 0", f.sessionsCreated)
			}

			assertLoginOutcomes(t, f.recorder, tt.wantOutcome)
		})
	}
}

func TestCompleteLoginPassesCallbackToIdentityExchange(t *testing.T) {
	f := newAuthFixture(t)
	callback := validCallback()

	var gotCode, gotVerifier, gotNonce string

	f.identity.exchange = func(_ context.Context, code, verifier, nonce string) (identity.Claims, error) {
		gotCode, gotVerifier, gotNonce = code, verifier, nonce

		return f.claims, nil
	}

	if _, err := f.service.CompleteLogin(t.Context(), callback); err != nil {
		t.Fatalf("CompleteLogin: %v", err)
	}

	if gotCode != callback.Code || gotVerifier != callback.Pending.Verifier || gotNonce != callback.Pending.Nonce {
		t.Errorf("Exchange got (%q, %q, %q), want (%q, %q, %q)", gotCode, gotVerifier, gotNonce, callback.Code, callback.Pending.Verifier, callback.Pending.Nonce)
	}
}

func TestCompleteLoginMatchesAllowListedEmailCaseInsensitively(t *testing.T) {
	f := newAuthFixture(t)
	f.claims.Email = "Alice@Example.COM"

	var lookedUp []string

	allowListed := f.users.findByEmail
	f.users.findByEmail = func(ctx context.Context, email string) (users.User, error) {
		lookedUp = append(lookedUp, email)

		return allowListed(ctx, email)
	}

	token, err := f.service.CompleteLogin(t.Context(), validCallback())
	if err != nil {
		t.Fatalf("CompleteLogin: %v", err)
	}

	if token == "" {
		t.Error("token is empty")
	}

	if !slices.Equal(lookedUp, []string{"Alice@Example.COM"}) {
		t.Errorf("FindByEmail calls = %q, want the Google email as given", lookedUp)
	}

	if f.createdUserID != f.user.ID {
		t.Errorf("session user = %v, want %v", f.createdUserID, f.user.ID)
	}

	assertLoginOutcomes(t, f.recorder, telemetry.LoginSuccess)
}

func TestCompleteLoginStoresGoogleSubject(t *testing.T) {
	tests := []struct {
		name      string
		storedSub *string
	}{
		{name: "first login with no stored subject", storedSub: nil},
		{name: "returning login with matching subject", storedSub: new("google-subject-1")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture(t)
			f.user.GoogleSub = tt.storedSub

			if _, err := f.service.CompleteLogin(t.Context(), validCallback()); err != nil {
				t.Fatalf("CompleteLogin: %v", err)
			}

			if f.setGoogleSubCalls != 1 {
				t.Errorf("SetGoogleSub called %d times, want 1", f.setGoogleSubCalls)
			}

			assertLoginOutcomes(t, f.recorder, telemetry.LoginSuccess)
		})
	}
}

func TestCompleteLoginStoresHashOfTokenNeverTheToken(t *testing.T) {
	f := newAuthFixture(t)

	token, err := f.service.CompleteLogin(t.Context(), validCallback())
	if err != nil {
		t.Fatalf("CompleteLogin: %v", err)
	}

	if f.sessionsCreated != 1 {
		t.Fatalf("sessions created = %d, want 1", f.sessionsCreated)
	}

	want := sha256.Sum256([]byte(token))

	if !bytes.Equal(f.createdHash, want[:]) {
		t.Errorf("stored token hash = %x, want sha256(token) = %x", f.createdHash, want)
	}

	if bytes.Contains(f.createdHash, []byte(token)) {
		t.Error("stored token hash contains the raw token")
	}

	if f.createdUserID != f.user.ID {
		t.Errorf("session user = %v, want %v", f.createdUserID, f.user.ID)
	}

	if !f.createdExpiresAt.Equal(fixedNow.Add(sessionTTL)) {
		t.Errorf("session expires at %v, want %v", f.createdExpiresAt, fixedNow.Add(sessionTTL))
	}
}

func TestCompleteLoginIssuesDistinctTokens(t *testing.T) {
	f := newAuthFixture(t)

	first, err := f.service.CompleteLogin(t.Context(), validCallback())
	if err != nil {
		t.Fatalf("first CompleteLogin: %v", err)
	}

	second, err := f.service.CompleteLogin(t.Context(), validCallback())
	if err != nil {
		t.Fatalf("second CompleteLogin: %v", err)
	}

	if first == second {
		t.Errorf("both logins returned token %q", first)
	}
}

func TestResolveSessionUnauthenticated(t *testing.T) {
	tests := []struct {
		name    string
		token   string
		session func(f *authFixture) (Session, error)
	}{
		{
			name:  "empty token",
			token: "",
		},
		{
			name:  "session not found",
			token: "cookie-token",
			session: func(*authFixture) (Session, error) {
				return Session{}, errs.ErrNotFound
			},
		},
		{
			name:  "session expires exactly now",
			token: "cookie-token",
			session: func(f *authFixture) (Session, error) {
				return Session{UserID: f.user.ID, ExpiresAt: fixedNow}, nil
			},
		},
		{
			name:  "session expired in the past",
			token: "cookie-token",
			session: func(f *authFixture) (Session, error) {
				return Session{UserID: f.user.ID, ExpiresAt: fixedNow.Add(-time.Minute)}, nil
			},
		},
		{
			name:  "session user no longer exists",
			token: "cookie-token",
			session: func(*authFixture) (Session, error) {
				return Session{UserID: uuid.New(), ExpiresAt: fixedNow.Add(time.Hour)}, nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture(t)

			f.sessions.findValidByTokenHash = func(context.Context, []byte) (Session, error) {
				return tt.session(f)
			}

			user, err := f.service.ResolveSession(t.Context(), tt.token)
			if !errors.Is(err, ErrUnauthenticated) {
				t.Fatalf("ResolveSession error = %v, want %v", err, ErrUnauthenticated)
			}

			if user != (users.User{}) {
				t.Errorf("user = %+v, want zero value", user)
			}
		})
	}
}

func TestResolveSessionReturnsSessionUser(t *testing.T) {
	f := newAuthFixture(t)
	token := "cookie-token"

	var gotHash []byte

	f.sessions.findValidByTokenHash = func(_ context.Context, tokenHash []byte) (Session, error) {
		gotHash = tokenHash

		return Session{UserID: f.user.ID, ExpiresAt: fixedNow.Add(time.Second)}, nil
	}

	user, err := f.service.ResolveSession(t.Context(), token)
	if err != nil {
		t.Fatalf("ResolveSession: %v", err)
	}

	if user.ID != f.user.ID {
		t.Errorf("user = %v, want %v", user.ID, f.user.ID)
	}

	want := sha256.Sum256([]byte(token))

	if !bytes.Equal(gotHash, want[:]) {
		t.Errorf("looked up hash %x, want %x", gotHash, want)
	}
}

func TestLogoutDeletesSessionByTokenHash(t *testing.T) {
	f := newAuthFixture(t)
	token := "cookie-token"
	f.sessions.findValidByTokenHash = func(context.Context, []byte) (Session, error) {
		return Session{}, nil
	}

	var deleted [][]byte

	f.sessions.delete = func(_ context.Context, tokenHash []byte) error {
		deleted = append(deleted, tokenHash)

		return nil
	}

	if err := f.service.Logout(t.Context(), token); err != nil {
		t.Fatalf("Logout: %v", err)
	}

	want := sha256.Sum256([]byte(token))

	if len(deleted) != 1 || !bytes.Equal(deleted[0], want[:]) {
		t.Errorf("deleted hashes = %x, want [%x]", deleted, want)
	}
}

func TestLogoutWithoutTokenDeletesNothing(t *testing.T) {
	f := newAuthFixture(t)

	if err := f.service.Logout(t.Context(), ""); err != nil {
		t.Fatalf("Logout: %v", err)
	}
}

func TestCompleteLoginThroughTheSignInService(t *testing.T) {
	sessionID := uuid.New()

	tests := []struct {
		name          string
		storedAdmin   bool
		claimedAdmin  bool
		email         string
		wantAdminSets []bool
		wantNew       bool
	}{
		{name: "existing user keeps their account", email: "alice@example.com"},
		{name: "a new app admin is promoted", email: "alice@example.com", claimedAdmin: true, wantAdminSets: []bool{true}},
		{name: "a removed app admin is demoted", email: "alice@example.com", storedAdmin: true, wantAdminSets: []bool{false}},
		{name: "a person new to this app gets an account", email: "grace@example.com", wantNew: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture(t)
			f.user.IsAdmin = tt.storedAdmin
			f.claims.Email = tt.email
			f.claims.Access = &identity.Access{IsAdmin: tt.claimedAdmin}
			f.claims.SessionID = &sessionID
			f.users.setGoogleSub = func(context.Context, uuid.UUID, string, *string) error { return nil }

			sessionToken, err := f.service.CompleteLogin(t.Context(), validCallback())
			if err != nil {
				t.Fatalf("CompleteLogin: %v", err)
			}

			if !slices.Equal(f.upserted, []string{tt.email}) {
				t.Errorf("upserted %v, want %s", f.upserted, tt.email)
			}

			if !slices.Equal(f.adminSetTo, tt.wantAdminSets) {
				t.Errorf("admin set to %v, want %v", f.adminSetTo, tt.wantAdminSets)
			}

			if (f.createdUserID != f.user.ID) != tt.wantNew {
				t.Errorf("session user = %v, want new account %t", f.createdUserID, tt.wantNew)
			}

			if f.createdAuthID == nil || *f.createdAuthID != sessionID {
				t.Errorf("auth session = %v, want %v", f.createdAuthID, sessionID)
			}

			if len(f.identity.proofs) != 1 || f.identity.proofs[0] == "" {
				t.Fatalf("proofs = %v, want one", f.identity.proofs)
			}

			if f.identity.proofs[0] != Proof(sessionToken) {
				t.Errorf("proof = %q, want the proof of the session token the app set", f.identity.proofs[0])
			}

			if f.identity.proofs[0] == base64.RawURLEncoding.EncodeToString(f.createdHash) {
				t.Error("the proof equals the stored session hash, so the database alone could forge it")
			}

			assertLoginOutcomes(t, f.recorder, telemetry.LoginSuccess)
		})
	}
}

func TestCompleteLoginDeniedBySignInService(t *testing.T) {
	f := newAuthFixture(t)
	callback := validCallback()
	callback.Code = ""
	callback.Error = "access_denied"
	f.identity.exchange = func(context.Context, string, string, string) (identity.Claims, error) {
		t.Fatal("Exchange called for a denied sign-in")

		return identity.Claims{}, nil
	}

	if _, err := f.service.CompleteLogin(t.Context(), callback); !errors.Is(err, errs.ErrNotAllowed) {
		t.Fatalf("CompleteLogin error = %v, want %v", err, errs.ErrNotAllowed)
	}

	assertLoginOutcomes(t, f.recorder, telemetry.LoginNotAllowed)
}

func TestLogoutEndsTheSignInSession(t *testing.T) {
	authSessionID := uuid.New()

	tests := []struct {
		name      string
		session   Session
		findErr   error
		wantEnded []string
	}{
		{name: "a session started through the sign-in service", session: Session{AuthSessionID: &authSessionID}, wantEnded: []string{Proof("cookie-token")}},
		{name: "an older session", session: Session{}},
		{name: "an expired session", findErr: errs.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture(t)
			deleted := 0
			f.sessions.findValidByTokenHash = func(context.Context, []byte) (Session, error) {
				return tt.session, tt.findErr
			}
			f.sessions.delete = func(context.Context, []byte) error {
				deleted++

				return nil
			}

			if err := f.service.Logout(t.Context(), "cookie-token"); err != nil {
				t.Fatalf("Logout: %v", err)
			}

			if deleted != 1 {
				t.Errorf("deleted %d sessions, want 1", deleted)
			}

			if !slices.Equal(f.identity.ended, tt.wantEnded) {
				t.Errorf("ended %v, want %v", f.identity.ended, tt.wantEnded)
			}
		})
	}
}
