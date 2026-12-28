package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/tahminator/forthepeople/apps/fin/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/users"
)

type allowList struct {
	repository.UserRepository
	users   map[uuid.UUID]users.User
	admins  int
	deleted []uuid.UUID
}

type fakeLeaver struct {
	left int
	err  error
}

func (f *fakeLeaver) Leave(context.Context) error {
	if f.err != nil {
		return f.err
	}

	f.left++

	return nil
}

func (a *allowList) CountAdmins(context.Context) (int, error) {
	return a.admins, nil
}

type fakeRevoker struct {
	revoked   []uuid.UUID
	unrevoked []string
	err       error
}

func (f *fakeRevoker) RevokeAll(_ context.Context, userID uuid.UUID) ([]string, error) {
	if f.err != nil {
		return nil, f.err
	}

	f.revoked = append(f.revoked, userID)

	return f.unrevoked, nil
}

func (a *allowList) FindByEmail(_ context.Context, email string) (users.User, error) {
	for _, user := range a.users {
		if strings.EqualFold(user.Email, email) {
			return user, nil
		}
	}

	return users.User{}, errs.ErrNotFound
}

func (a *allowList) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := a.users[id]; !ok {
		return errs.ErrNotFound
	}

	a.deleted = append(a.deleted, id)

	return nil
}

func TestRemoveByEmail(t *testing.T) {
	member := users.User{ID: uuid.New(), Email: "ada@example.com"}

	tests := []struct {
		name        string
		email       string
		wantDeleted []uuid.UUID
	}{
		{name: "removes the user and disconnects their banks", email: "ADA@example.com", wantDeleted: []uuid.UUID{member.ID}},
		{name: "an unknown email is already gone", email: "nobody@example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &allowList{users: map[uuid.UUID]users.User{member.ID: member}}
			revoker := &fakeRevoker{unrevoked: []string{"Chase"}}

			if err := NewUserService(users, &fakeLeaver{}, revoker).RemoveByEmail(t.Context(), tt.email); err != nil {
				t.Fatalf("RemoveByEmail: %v", err)
			}

			if !slices.Equal(users.deleted, tt.wantDeleted) || !slices.Equal(revoker.revoked, tt.wantDeleted) {
				t.Fatalf("deleted %v and revoked %v, want %v", users.deleted, revoker.revoked, tt.wantDeleted)
			}
		})
	}
}

func TestDeleteAccount(t *testing.T) {
	admin := users.User{ID: uuid.New(), Email: "admin@example.com", IsAdmin: true}
	member := users.User{ID: uuid.New(), Email: "ada@example.com"}
	revokeFailed := errors.New("plaid down")

	tests := []struct {
		name          string
		user          users.User
		confirmation  string
		admins        int
		revokeErr     error
		unrevoked     []string
		wantErr       error
		wantUnrevoked []string
	}{
		{name: "member deletes their account", user: member, confirmation: users.AccountDeletionPhrase, admins: 1, unrevoked: []string{}, wantUnrevoked: []string{}},
		{name: "surrounding whitespace is ignored", user: member, confirmation: "  I want to delete my account ", admins: 1, unrevoked: []string{}, wantUnrevoked: []string{}},
		{name: "banks still linked at Plaid are reported", user: member, confirmation: users.AccountDeletionPhrase, admins: 1, unrevoked: []string{"Chase"}, wantUnrevoked: []string{"Chase"}},
		{name: "wrong phrase is refused", user: member, confirmation: "delete", admins: 1, wantErr: errs.ErrNotConfirmed},
		{name: "phrase is case sensitive", user: member, confirmation: "i want to delete my account", admins: 1, wantErr: errs.ErrNotConfirmed},
		{name: "only admin cannot delete themselves", user: admin, confirmation: users.AccountDeletionPhrase, admins: 1, wantErr: errs.ErrConflict},
		{name: "admin can delete when another admin remains", user: admin, confirmation: users.AccountDeletionPhrase, admins: 2, unrevoked: []string{}, wantUnrevoked: []string{}},
		{name: "revocation listing failure keeps the account", user: member, confirmation: users.AccountDeletionPhrase, admins: 1, revokeErr: revokeFailed, wantErr: revokeFailed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &allowList{users: map[uuid.UUID]users.User{admin.ID: admin, member.ID: member}, admins: tt.admins}
			revoker := &fakeRevoker{unrevoked: tt.unrevoked, err: tt.revokeErr}
			leaver := &fakeLeaver{}

			unrevoked, err := NewUserService(users, leaver, revoker).DeleteAccount(t.Context(), tt.user, tt.confirmation)

			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if len(users.deleted) != 0 {
					t.Fatalf("deleted %v after error", users.deleted)
				}

				return
			}

			if len(users.deleted) != 1 || users.deleted[0] != tt.user.ID {
				t.Fatalf("deleted %v, want %v", users.deleted, tt.user.ID)
			}

			if leaver.left != 1 {
				t.Fatalf("left %d times, want once", leaver.left)
			}

			if !slices.Equal(revoker.revoked, []uuid.UUID{tt.user.ID}) {
				t.Fatalf("revoked %v, want the deletion itself to revoke %v's banks once", revoker.revoked, tt.user.ID)
			}

			if !slices.Equal(unrevoked, tt.wantUnrevoked) {
				t.Fatalf("unrevoked = %v, want %v", unrevoked, tt.wantUnrevoked)
			}
		})
	}
}

func TestDeleteAccountKeepsEverythingWhenTheSignInServiceIsDown(t *testing.T) {
	member := users.User{ID: uuid.New(), Email: "ada@example.com"}
	users := &allowList{users: map[uuid.UUID]users.User{member.ID: member}, admins: 1}
	revoker := &fakeRevoker{}

	_, err := NewUserService(users, &fakeLeaver{err: fmt.Errorf("%w: connection refused", errs.ErrUnavailable)}, revoker).DeleteAccount(t.Context(), member, "I want to delete my account")
	if !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("err = %v, want %v", err, errs.ErrUnavailable)
	}

	if len(users.deleted) != 0 || len(revoker.revoked) != 0 {
		t.Fatalf("deleted %v and revoked %v, want nothing", users.deleted, revoker.revoked)
	}
}
