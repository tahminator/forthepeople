package service

import (
	"context"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/apps/auth/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

var fixedNow = time.Date(2026, time.December, 27, 9, 0, 0, 0, time.UTC)

func fixedClock() time.Time {
	return fixedNow
}

type fakeGrants struct {
	revoked []string
}

func (f *fakeGrants) RevokeResources(_ context.Context, _ uuid.UUID, resources []string) error {
	f.revoked = append(f.revoked, resources...)

	return nil
}

func testClients() domain.Clients {
	return domain.Clients{
		{ID: "cal", URL: "https://cal.example.com", ServiceAccount: "system:serviceaccount:production:cal", Google: true},
		{ID: "eml", URL: "https://eml.example.com", ServiceAccount: "system:serviceaccount:production:eml"},
		{ID: "fin", URL: "https://fin.example.com", ServiceAccount: "system:serviceaccount:production:fin"},
	}
}

func member(email string, isAdmin bool, access ...domain.Access) domain.Member {
	sub := "sub-" + email

	return domain.Member{
		User:   users.User{ID: uuid.New(), Email: email, IsAdmin: isAdmin, GoogleSub: &sub},
		Access: access,
	}
}

func allow(app string) domain.Access {
	return domain.Access{App: app}
}

func admin(app string) domain.Access {
	return domain.Access{App: app, IsAdmin: true}
}

type fakeMembers struct {
	repository.MemberRepository
	byID    map[uuid.UUID]domain.Member
	admins  int
	deleted []uuid.UUID
	listed  [][]string
}

func newFakeMembers(list ...domain.Member) *fakeMembers {
	f := &fakeMembers{byID: map[uuid.UUID]domain.Member{}}
	for _, m := range list {
		f.byID[m.ID] = m
		if m.IsAdmin {
			f.admins++
		}
	}

	return f
}

func (f *fakeMembers) Find(_ context.Context, id uuid.UUID) (domain.Member, error) {
	m, ok := f.byID[id]
	if !ok {
		return domain.Member{}, errs.ErrNotFound
	}

	m.Access = slices.Clone(m.Access)

	return m, nil
}

func (f *fakeMembers) FindByEmail(ctx context.Context, email string) (domain.Member, error) {
	for id, m := range f.byID {
		if strings.EqualFold(m.Email, email) {
			return f.Find(ctx, id)
		}
	}

	return domain.Member{}, errs.ErrNotFound
}

func (f *fakeMembers) List(_ context.Context, apps []string, _, _ int) ([]domain.Member, int, error) {
	f.listed = append(f.listed, apps)

	return nil, 0, nil
}

func (f *fakeMembers) Create(_ context.Context, email string, isAdmin bool) (users.User, error) {
	user := users.User{ID: uuid.New(), Email: email, IsAdmin: isAdmin}
	f.byID[user.ID] = domain.Member{User: user}

	return user, nil
}

func (f *fakeMembers) Update(_ context.Context, id uuid.UUID, email string, isAdmin bool) (users.User, error) {
	m := f.byID[id]
	m.Email = email
	m.IsAdmin = isAdmin
	f.byID[id] = m

	return m.User, nil
}

func (f *fakeMembers) Remove(_ context.Context, id uuid.UUID, events []domain.Event) ([]domain.Event, error) {
	if _, ok := f.byID[id]; !ok {
		return nil, errs.ErrNotFound
	}

	f.deleted = append(f.deleted, id)
	delete(f.byID, id)

	return withIDs(events), nil
}

func (f *fakeMembers) Apply(ctx context.Context, change domain.AccessChange) ([]domain.Event, error) {
	if change.Account != nil {
		if _, err := f.Update(ctx, change.UserID, change.Account.Email, change.Account.IsAdmin); err != nil {
			return nil, err
		}
	}

	for _, app := range change.Removed {
		if err := f.RemoveAccess(ctx, change.UserID, app); err != nil {
			return nil, err
		}
	}

	for _, access := range change.Granted {
		if err := f.SetAccess(ctx, change.UserID, access); err != nil {
			return nil, err
		}
	}

	return withIDs(change.Events), nil
}

func withIDs(events []domain.Event) []domain.Event {
	created := slices.Clone(events)
	for i := range created {
		created[i].ID = uuid.New()
	}

	return created
}

func (f *fakeMembers) CountAdmins(context.Context) (int, error) {
	return f.admins, nil
}

func (f *fakeMembers) SetAccess(_ context.Context, userID uuid.UUID, access domain.Access) error {
	m := f.byID[userID]
	m.Access = slices.DeleteFunc(m.Access, func(a domain.Access) bool { return a.App == access.App })
	m.Access = append(m.Access, access)
	f.byID[userID] = m

	return nil
}

func (f *fakeMembers) AddAccess(ctx context.Context, userID uuid.UUID, access domain.Access) error {
	if _, ok := f.byID[userID].AccessTo(access.App); ok {
		return nil
	}

	return f.SetAccess(ctx, userID, access)
}

func (f *fakeMembers) RemoveAccess(_ context.Context, userID uuid.UUID, app string) error {
	m := f.byID[userID]
	m.Access = slices.DeleteFunc(m.Access, func(a domain.Access) bool { return a.App == app })
	f.byID[userID] = m

	return nil
}

func (f *fakeMembers) SetIdentity(_ context.Context, id uuid.UUID, googleSub string, name *string) error {
	m := f.byID[id]
	m.GoogleSub = &googleSub
	m.Name = name
	f.byID[id] = m

	return nil
}

type fakePublisher struct {
	events []domain.Event
}

func (f *fakePublisher) Publish(_ context.Context, events ...domain.Event) error {
	f.events = append(f.events, events...)

	return nil
}

func (f *fakePublisher) Deliver(_ context.Context, events ...domain.Event) {
	f.events = append(f.events, events...)
}

func (f *fakePublisher) described() []string {
	var out []string
	for _, e := range f.events {
		out = append(out, describeEvent(e))
	}

	return out
}

func describeEvent(e domain.Event) string {
	switch e.Kind {
	case domain.EventLogout:
		return e.App + " logout " + e.SessionID.String()
	case domain.EventAccessUpdated:
		if *e.IsAdmin {
			return e.App + " admin " + *e.Email
		}

		return e.App + " member " + *e.Email
	case domain.EventAccessRemoved:
		return e.App + " removed " + *e.Email
	}

	return "unknown"
}

type fakeAuthorizations struct {
	repository.AuthorizationRepository
	created  []domain.NewAuthorization
	pending  map[string]domain.Authorization
	codes    map[string]domain.Authorization
	approved []domain.SignIn
	now      func() time.Time
}

func newFakeAuthorizations() *fakeAuthorizations {
	return &fakeAuthorizations{pending: map[string]domain.Authorization{}, codes: map[string]domain.Authorization{}, now: fixedClock}
}

func (f *fakeAuthorizations) Create(_ context.Context, a domain.NewAuthorization) error {
	f.created = append(f.created, a)
	stored := domain.Authorization{
		ID:            uuid.New(),
		App:           a.App,
		UserID:        a.UserID,
		SessionID:     a.SessionID,
		State:         a.State,
		Nonce:         a.Nonce,
		CodeChallenge: a.CodeChallenge,
		ExpiresAt:     a.ExpiresAt,
	}

	if a.RequestHash != nil {
		f.pending[string(a.RequestHash)] = stored
	}

	if a.CodeHash != nil {
		f.codes[string(a.CodeHash)] = stored
	}

	return nil
}

func (f *fakeAuthorizations) FindPending(_ context.Context, requestHash []byte) (domain.Authorization, error) {
	a, ok := f.pending[string(requestHash)]
	if !ok || !a.ExpiresAt.After(f.now()) {
		return domain.Authorization{}, errs.ErrNotFound
	}

	return a, nil
}

func (f *fakeAuthorizations) Approve(_ context.Context, id uuid.UUID, signIn domain.SignIn, codeHash []byte, expiresAt time.Time) error {
	for key, a := range f.pending {
		if a.ID != id {
			continue
		}

		delete(f.pending, key)
		a.UserID = &signIn.UserID
		a.SessionID = &signIn.SessionID
		a.ExpiresAt = expiresAt
		f.codes[string(codeHash)] = a
		f.approved = append(f.approved, signIn)

		return nil
	}

	return errs.ErrNotFound
}

func (f *fakeAuthorizations) ConsumeCode(_ context.Context, codeHash []byte) (domain.Authorization, error) {
	a, ok := f.codes[string(codeHash)]
	if !ok || !a.ExpiresAt.After(f.now()) {
		return domain.Authorization{}, errs.ErrNotFound
	}

	delete(f.codes, string(codeHash))

	return a, nil
}

func (f *fakeAuthorizations) DeleteExpired(context.Context) error {
	return nil
}

type fakeSessions struct {
	byHash  map[string]session.Session
	deleted []uuid.UUID
}

func (f *fakeSessions) FindValidByTokenHash(_ context.Context, tokenHash []byte) (session.Session, error) {
	s, ok := f.byHash[string(tokenHash)]
	if !ok {
		return session.Session{}, errs.ErrNotFound
	}

	return s, nil
}

func (f *fakeSessions) DeleteByID(_ context.Context, id uuid.UUID) error {
	f.deleted = append(f.deleted, id)

	return nil
}

type fakeLinks struct {
	byHash map[string]domain.Link
}

func (f *fakeLinks) Create(_ context.Context, link domain.NewLink) error {
	f.byHash[string(link.ProofHash)] = link.Link

	return nil
}

func (f *fakeLinks) FindByProof(_ context.Context, proofHash []byte) (domain.Link, error) {
	link, ok := f.byHash[string(proofHash)]
	if !ok {
		return domain.Link{}, errs.ErrNotFound
	}

	return link, nil
}
