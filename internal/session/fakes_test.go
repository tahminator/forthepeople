package session

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/identity"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/users"
)

var fixedNow = time.Date(2026, time.March, 14, 9, 30, 0, 0, time.UTC)

func fixedClock() time.Time {
	return fixedNow
}

type fakeUsers struct {
	users.Store
	findByEmail  func(ctx context.Context, email string) (users.User, error)
	findByID     func(ctx context.Context, id uuid.UUID) (users.User, error)
	setGoogleSub func(ctx context.Context, id uuid.UUID, googleSub string, name *string) error
	upsert       func(ctx context.Context, email string) (users.User, error)
	setAdmin     func(ctx context.Context, id uuid.UUID, isAdmin bool) error
}

func (f *fakeUsers) Upsert(ctx context.Context, email string) (users.User, error) {
	return f.upsert(ctx, email)
}

func (f *fakeUsers) SetAdmin(ctx context.Context, id uuid.UUID, isAdmin bool) error {
	return f.setAdmin(ctx, id, isAdmin)
}

func (f *fakeUsers) FindByEmail(ctx context.Context, email string) (users.User, error) {
	return f.findByEmail(ctx, email)
}

func (f *fakeUsers) FindByID(ctx context.Context, id uuid.UUID) (users.User, error) {
	return f.findByID(ctx, id)
}

func (f *fakeUsers) SetGoogleSub(ctx context.Context, id uuid.UUID, googleSub string, name *string) error {
	return f.setGoogleSub(ctx, id, googleSub, name)
}

type fakeSessions struct {
	Store
	create               func(ctx context.Context, session NewSession) error
	findValidByTokenHash func(ctx context.Context, tokenHash []byte) (Session, error)
	delete               func(ctx context.Context, tokenHash []byte) error
	deleteExpired        func(ctx context.Context) error
	deleteByAuthSession  func(ctx context.Context, authSessionID uuid.UUID) error
}

func (f *fakeSessions) Create(ctx context.Context, session NewSession) error {
	return f.create(ctx, session)
}

func (f *fakeSessions) DeleteByAuthSession(ctx context.Context, authSessionID uuid.UUID) error {
	return f.deleteByAuthSession(ctx, authSessionID)
}

func (f *fakeSessions) FindValidByTokenHash(ctx context.Context, tokenHash []byte) (Session, error) {
	return f.findValidByTokenHash(ctx, tokenHash)
}

func (f *fakeSessions) Delete(ctx context.Context, tokenHash []byte) error {
	return f.delete(ctx, tokenHash)
}

func (f *fakeSessions) DeleteExpired(ctx context.Context) error {
	return f.deleteExpired(ctx)
}

type fakeIdentity struct {
	identity.IdentityProvider
	authCodeURL func(state, nonce, verifier string) string
	exchange    func(ctx context.Context, code, verifier, nonce string) (identity.Claims, error)
	proofs      []string
	ended       []string
}

func (f *fakeIdentity) EndSession(_ context.Context, sessionProof string) error {
	f.ended = append(f.ended, sessionProof)

	return nil
}

func (f *fakeIdentity) AuthCodeURL(state, nonce, verifier string) string {
	return f.authCodeURL(state, nonce, verifier)
}

func (f *fakeIdentity) Exchange(ctx context.Context, code, verifier, nonce, sessionProof string) (identity.Claims, error) {
	f.proofs = append(f.proofs, sessionProof)

	return f.exchange(ctx, code, verifier, nonce)
}

type loginRecorder struct {
	telemetry.Noop
	outcomes []telemetry.LoginOutcome
}

func (r *loginRecorder) LoginAttempted(outcome telemetry.LoginOutcome) {
	r.outcomes = append(r.outcomes, outcome)
}
