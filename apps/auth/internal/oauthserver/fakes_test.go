package oauthserver

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"slices"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/accesstoken"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/users"
)

type memoryOAuth struct {
	clients        map[string]Client
	authorizations []*memoryAuthorization
	grants         map[uuid.UUID]Grant
	tokens         []*memoryToken
	users          map[uuid.UUID]users.User
	now            func() time.Time
}

type memoryAuthorization struct {
	Authorization
	requestHash   []byte
	codeHash      []byte
	codeExpiresAt time.Time
	consumed      bool
}

type memoryToken struct {
	NewToken
	used bool
}

func newMemoryOAuth() *memoryOAuth {
	return &memoryOAuth{
		clients: map[string]Client{},
		grants:  map[uuid.UUID]Grant{},
		users:   map[uuid.UUID]users.User{},
		now:     fixedClock,
	}
}

func (m *memoryOAuth) repos() Repositories {
	return Repositories{
		Clients:        memoryClients{m},
		Authorizations: memoryAuthorizations{m},
		Grants:         memoryGrants{m},
		Tokens:         memoryTokens{m},
	}
}

type memoryClients struct{ m *memoryOAuth }

func (c memoryClients) Find(_ context.Context, id string) (Client, error) {
	client, ok := c.m.clients[id]
	if !ok {
		return Client{}, errs.ErrNotFound
	}

	return client, nil
}

func (c memoryClients) Create(_ context.Context, client Client) error {
	c.m.clients[client.ID] = client

	return nil
}

func (c memoryClients) Upsert(_ context.Context, client Client) error {
	c.m.clients[client.ID] = client

	return nil
}

func (memoryClients) DeleteUnusedRegistered(context.Context, time.Time) error {
	return nil
}

type memoryAuthorizations struct{ m *memoryOAuth }

func (a memoryAuthorizations) Create(_ context.Context, authorization NewAuthorization) error {
	a.m.authorizations = append(a.m.authorizations, &memoryAuthorization{
		Authorization: Authorization{
			ID:            uuid.New(),
			ClientID:      authorization.ClientID,
			RedirectURI:   authorization.RedirectURI,
			Scope:         authorization.Scope,
			Resource:      authorization.Resource,
			State:         authorization.State,
			CodeChallenge: authorization.CodeChallenge,
			ExpiresAt:     authorization.ExpiresAt,
		},
		requestHash: authorization.RequestTokenHash,
	})

	return nil
}

func (a memoryAuthorizations) FindPending(_ context.Context, hash []byte) (Authorization, error) {
	for _, auth := range a.m.authorizations {
		if bytes.Equal(auth.requestHash, hash) && auth.UserID == nil && auth.ExpiresAt.After(a.m.now()) {
			return auth.Authorization, nil
		}
	}

	return Authorization{}, errs.ErrNotFound
}

func (a memoryAuthorizations) Approve(_ context.Context, approval AuthorizationApproval) error {
	for _, auth := range a.m.authorizations {
		if auth.ID == approval.ID && auth.UserID == nil {
			auth.UserID = &approval.UserID
			auth.Scope = approval.Scope
			auth.GrantID = &approval.GrantID
			auth.codeHash = approval.CodeHash
			auth.codeExpiresAt = approval.CodeExpiresAt

			return nil
		}
	}

	return errs.ErrNotFound
}

func (a memoryAuthorizations) DeletePending(_ context.Context, id uuid.UUID) error {
	for i, auth := range a.m.authorizations {
		if auth.ID == id && auth.UserID == nil {
			a.m.authorizations = append(a.m.authorizations[:i], a.m.authorizations[i+1:]...)

			return nil
		}
	}

	return errs.ErrNotFound
}

func (a memoryAuthorizations) ConsumeCode(_ context.Context, hash []byte) (Authorization, error) {
	for _, auth := range a.m.authorizations {
		if auth.codeHash != nil && bytes.Equal(auth.codeHash, hash) && !auth.consumed && auth.codeExpiresAt.After(a.m.now()) {
			auth.consumed = true

			return auth.Authorization, nil
		}
	}

	return Authorization{}, errs.ErrNotFound
}

func (a memoryAuthorizations) FindConsumedGrantID(_ context.Context, hash []byte) (uuid.UUID, error) {
	for _, auth := range a.m.authorizations {
		if auth.codeHash != nil && bytes.Equal(auth.codeHash, hash) && auth.consumed && auth.GrantID != nil {
			return *auth.GrantID, nil
		}
	}

	return uuid.UUID{}, errs.ErrNotFound
}

func (memoryAuthorizations) DeleteExpired(context.Context) error {
	return nil
}

type memoryGrants struct{ m *memoryOAuth }

func (g memoryGrants) Upsert(_ context.Context, userID uuid.UUID, clientID, scope, resource string, expiresAt time.Time) (uuid.UUID, error) {
	for id, grant := range g.m.grants {
		if grant.UserID == userID && grant.ClientID == clientID && grant.Resource == resource {
			grant.Scope, grant.ExpiresAt = scope, expiresAt
			g.m.grants[id] = grant

			return id, nil
		}
	}

	id := uuid.New()
	g.m.grants[id] = Grant{ID: id, UserID: userID, ClientID: clientID, Scope: scope, Resource: resource, ExpiresAt: expiresAt}

	return id, nil
}

func (g memoryGrants) ListByUser(_ context.Context, userID uuid.UUID, _, _ int) ([]Grant, int, error) {
	var grants []Grant

	for _, grant := range g.m.grants {
		if grant.UserID == userID {
			grants = append(grants, grant)
		}
	}

	return grants, len(grants), nil
}

func (g memoryGrants) Delete(ctx context.Context, userID, id uuid.UUID) error {
	grant, ok := g.m.grants[id]
	if !ok || grant.UserID != userID {
		return errs.ErrNotFound
	}

	return g.DeleteByID(ctx, id)
}

func (g memoryGrants) DeleteByID(_ context.Context, id uuid.UUID) error {
	delete(g.m.grants, id)

	kept := g.m.tokens[:0]

	for _, token := range g.m.tokens {
		if token.GrantID != id {
			kept = append(kept, token)
		}
	}

	g.m.tokens = kept

	return nil
}

func (g memoryGrants) DeleteByUserResources(ctx context.Context, userID uuid.UUID, resources []string) error {
	for id, grant := range g.m.grants {
		if grant.UserID == userID && slices.Contains(resources, grant.Resource) {
			_ = g.DeleteByID(ctx, id)
		}
	}

	return nil
}

func (memoryGrants) TouchLastUsed(context.Context, uuid.UUID) error {
	return nil
}

type fakeMembers struct {
	m       *memoryOAuth
	removed map[uuid.UUID]bool
}

func (f fakeMembers) Member(_ context.Context, userID uuid.UUID, _ string) (Member, error) {
	user, ok := f.m.users[userID]
	if !ok || f.removed[userID] {
		return Member{}, errs.ErrNotAllowed
	}

	return Member{Email: user.Email, Name: user.Name}, nil
}

type testSigner struct {
	key ed25519.PrivateKey
}

func (s testSigner) Sign(claims accesstoken.Claims) (string, error) {
	return accesstoken.Sign(s.key, "kid-1", claims)
}

type memoryTokens struct{ m *memoryOAuth }

func (t memoryTokens) Create(_ context.Context, tokens ...NewToken) error {
	for _, token := range tokens {
		t.m.tokens = append(t.m.tokens, &memoryToken{NewToken: token})
	}

	return nil
}

func (t memoryTokens) find(hash []byte) *memoryToken {
	for _, token := range t.m.tokens {
		if bytes.Equal(token.TokenHash, hash) {
			return token
		}
	}

	return nil
}

func (t memoryTokens) ConsumeRefresh(_ context.Context, hash []byte) (RefreshTokenRecord, error) {
	token := t.find(hash)
	if token == nil || token.Kind != TokenKindRefresh || token.used {
		return RefreshTokenRecord{}, errs.ErrNotFound
	}

	grant, ok := t.m.grants[token.GrantID]
	if !ok {
		return RefreshTokenRecord{}, errs.ErrNotFound
	}

	token.used = true

	return RefreshTokenRecord{
		GrantID:    grant.ID,
		UserID:     token.UserID,
		ClientID:   grant.ClientID,
		TokenScope: token.Scope,
		GrantScope: grant.Scope,
		Resource:   grant.Resource,
	}, nil
}

func (t memoryTokens) FindOwner(_ context.Context, hash []byte) (TokenOwner, error) {
	token := t.find(hash)
	if token == nil {
		return TokenOwner{}, errs.ErrNotFound
	}

	return TokenOwner{GrantID: token.GrantID, ClientID: t.m.grants[token.GrantID].ClientID, Kind: token.Kind, Used: token.used}, nil
}

func (t memoryTokens) DeleteByHash(_ context.Context, hash []byte) error {
	kept := t.m.tokens[:0]

	for _, token := range t.m.tokens {
		if !bytes.Equal(token.TokenHash, hash) {
			kept = append(kept, token)
		}
	}

	t.m.tokens = kept

	return nil
}

func (memoryTokens) DeleteExpired(context.Context) error {
	return nil
}

type unusedFetcher struct{}

func (unusedFetcher) Fetch(context.Context, string) (FetchedClient, error) {
	return FetchedClient{}, oauth.NewError(oauth.ErrInvalidClient, "no network in tests")
}

type oauthRecorder struct {
	telemetry.Noop
	tokens   []telemetry.OAuthOutcome
	consents []telemetry.ConsentDecision
}

func (r *oauthRecorder) OAuthTokenRequested(_ telemetry.OAuthGrantType, outcome telemetry.OAuthOutcome) {
	r.tokens = append(r.tokens, outcome)
}

func (r *oauthRecorder) OAuthConsentDecided(decision telemetry.ConsentDecision) {
	r.consents = append(r.consents, decision)
}

var fixedNow = time.Date(2026, time.March, 14, 9, 30, 0, 0, time.UTC)

func fixedClock() time.Time {
	return fixedNow
}
