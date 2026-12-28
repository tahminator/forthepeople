package users

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/tahminator/forthepeople/internal/errs"
)

type accounts struct {
	Accounts
	users   map[uuid.UUID]User
	admins  int
	deleted []uuid.UUID
	setTo   map[uuid.UUID]bool
}

func newAccounts(list ...User) *accounts {
	a := &accounts{users: map[uuid.UUID]User{}, setTo: map[uuid.UUID]bool{}}
	for _, user := range list {
		a.users[user.ID] = user
	}

	return a
}

func (a *accounts) CountAdmins(context.Context) (int, error) {
	return a.admins, nil
}

func (a *accounts) FindByEmail(_ context.Context, email string) (User, error) {
	for _, user := range a.users {
		if strings.EqualFold(user.Email, email) {
			return user, nil
		}
	}

	return User{}, errs.ErrNotFound
}

func (a *accounts) SetAdmin(_ context.Context, id uuid.UUID, isAdmin bool) error {
	a.setTo[id] = isAdmin

	return nil
}

func (a *accounts) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := a.users[id]; !ok {
		return errs.ErrNotFound
	}

	delete(a.users, id)
	a.deleted = append(a.deleted, id)

	return nil
}

type leaver struct {
	left int
	err  error
}

func (l *leaver) Leave(context.Context) error {
	if l.err != nil {
		return l.err
	}

	l.left++

	return nil
}

type revoker struct {
	revoked []uuid.UUID
}

func (r *revoker) RevokeAll(_ context.Context, userID uuid.UUID) error {
	r.revoked = append(r.revoked, userID)

	return nil
}

func TestDeleteAccount(t *testing.T) {
	admin := User{ID: uuid.New(), Email: "admin@example.com", IsAdmin: true}
	member := User{ID: uuid.New(), Email: "ada@example.com"}

	tests := []struct {
		name         string
		user         User
		confirmation string
		admins       int
		wantErr      error
	}{
		{name: "member deletes their account", user: member, confirmation: AccountDeletionPhrase, admins: 1},
		{name: "surrounding whitespace is ignored", user: member, confirmation: "  I want to delete my account ", admins: 1},
		{name: "wrong phrase is refused", user: member, confirmation: "delete", admins: 1, wantErr: errs.ErrNotConfirmed},
		{name: "phrase is case sensitive", user: member, confirmation: "i want to delete my account", admins: 1, wantErr: errs.ErrNotConfirmed},
		{name: "only admin cannot delete themselves", user: admin, confirmation: AccountDeletionPhrase, admins: 1, wantErr: errs.ErrConflict},
		{name: "admin can delete when another admin remains", user: admin, confirmation: AccountDeletionPhrase, admins: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := newAccounts(admin, member)
			users.admins = tt.admins
			access := &leaver{}
			revokers := &revoker{}

			err := NewService(users, access, revokers).DeleteAccount(t.Context(), tt.user, tt.confirmation)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if len(users.deleted) != 0 || len(revokers.revoked) != 0 || access.left != 0 {
					t.Fatalf("deleted %v, revoked %v and left %v after error", users.deleted, revokers.revoked, access.left)
				}

				return
			}

			if access.left != 1 {
				t.Errorf("left %d times, want once", access.left)
			}

			if !slices.Equal(users.deleted, []uuid.UUID{tt.user.ID}) || !slices.Equal(revokers.revoked, []uuid.UUID{tt.user.ID}) {
				t.Errorf("deleted %v and revoked %v, want %v", users.deleted, revokers.revoked, tt.user.ID)
			}
		})
	}
}

func TestDeleteAccountKeepsEverythingWhenTheSignInServiceIsDown(t *testing.T) {
	member := User{ID: uuid.New(), Email: "ada@example.com"}
	users := newAccounts(member)
	revokers := &revoker{}

	err := NewService(users, &leaver{err: fmt.Errorf("%w: auth is down", errs.ErrUnavailable)}, revokers).DeleteAccount(t.Context(), member, AccountDeletionPhrase)
	if !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("err = %v, want %v", err, errs.ErrUnavailable)
	}

	if len(users.deleted) != 0 || len(revokers.revoked) != 0 {
		t.Errorf("deleted %v and revoked %v, want nothing", users.deleted, revokers.revoked)
	}
}

func TestDeleteAccountAlreadyRemovedByTheSignInService(t *testing.T) {
	member := User{ID: uuid.New(), Email: "ada@example.com"}

	if err := NewService(newAccounts(), &leaver{}).DeleteAccount(t.Context(), member, AccountDeletionPhrase); err != nil {
		t.Fatalf("DeleteAccount: %v", err)
	}
}

func TestRemoveByEmail(t *testing.T) {
	member := User{ID: uuid.New(), Email: "ada@example.com"}

	tests := []struct {
		name        string
		email       string
		wantDeleted []uuid.UUID
	}{
		{name: "removes the user and revokes their grants", email: "ADA@example.com", wantDeleted: []uuid.UUID{member.ID}},
		{name: "an unknown email is already gone", email: "nobody@example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := newAccounts(member)
			revokers := &revoker{}

			if err := NewService(users, &leaver{}, revokers).RemoveByEmail(t.Context(), tt.email); err != nil {
				t.Fatalf("RemoveByEmail: %v", err)
			}

			if !slices.Equal(users.deleted, tt.wantDeleted) || !slices.Equal(revokers.revoked, tt.wantDeleted) {
				t.Errorf("deleted %v and revoked %v, want %v", users.deleted, revokers.revoked, tt.wantDeleted)
			}
		})
	}
}

func TestSetAdmin(t *testing.T) {
	member := User{ID: uuid.New(), Email: "ada@example.com"}
	users := newAccounts(member)
	service := NewService(users, &leaver{})

	if err := service.SetAdmin(t.Context(), "Ada@Example.com", true); err != nil {
		t.Fatalf("SetAdmin: %v", err)
	}

	if err := service.SetAdmin(t.Context(), "nobody@example.com", true); err != nil {
		t.Fatalf("SetAdmin for an unknown email: %v", err)
	}

	if len(users.setTo) != 1 || !users.setTo[member.ID] {
		t.Errorf("set = %v, want only ada as admin", users.setTo)
	}
}
