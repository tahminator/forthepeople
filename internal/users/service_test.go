package users

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/tahminator/forthepeople/internal/errs"
)

type allowList struct {
	AllowList
	users   map[uuid.UUID]User
	admins  int
	updated []updateCall
	deleted []uuid.UUID
}

type updateCall struct {
	id      uuid.UUID
	email   string
	isAdmin bool
}

func (a *allowList) CountAdmins(context.Context) (int, error) {
	return a.admins, nil
}

func (a *allowList) FindByID(_ context.Context, id uuid.UUID) (User, error) {
	user, ok := a.users[id]
	if !ok {
		return User{}, errs.ErrNotFound
	}

	return user, nil
}

func (a *allowList) Update(_ context.Context, id uuid.UUID, input Update) (User, error) {
	a.updated = append(a.updated, updateCall{id: id, email: input.Email, isAdmin: input.IsAdmin})

	return User{ID: id, Email: input.Email, IsAdmin: input.IsAdmin}, nil
}

func (a *allowList) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := a.users[id]; !ok {
		return errs.ErrNotFound
	}

	a.deleted = append(a.deleted, id)

	return nil
}

func TestUpdateAllowedUser(t *testing.T) {
	admin := User{ID: uuid.New(), Email: "admin@example.com", GoogleSub: new("admin-sub"), IsAdmin: true}
	signedIn := User{ID: uuid.New(), Email: "ada@example.com", GoogleSub: new("ada-sub")}
	invited := User{ID: uuid.New(), Email: "grace@exmaple.com"}

	tests := []struct {
		name      string
		id        uuid.UUID
		email     string
		isAdmin   bool
		wantEmail string
		wantErr   error
	}{
		{name: "invited user's typo can be fixed", id: invited.ID, email: " grace@example.com ", wantEmail: "grace@example.com"},
		{name: "signed-in user can be promoted", id: signedIn.ID, email: "ada@example.com", isAdmin: true, wantEmail: "ada@example.com"},
		{name: "signed-in user's email may change case only", id: signedIn.ID, email: "Ada@Example.com", wantEmail: "Ada@Example.com"},
		{name: "signed-in user's email cannot change", id: signedIn.ID, email: "eve@example.com", wantErr: errs.ErrConflict},
		{name: "admin cannot remove their own admin access", id: admin.ID, email: admin.Email, wantErr: errs.ErrConflict},
		{name: "admin can rename themselves while staying admin", id: admin.ID, email: "ADMIN@example.com", isAdmin: true, wantEmail: "ADMIN@example.com"},
		{name: "unknown user is not found", id: uuid.New(), email: "x@example.com", wantErr: errs.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &allowList{users: map[uuid.UUID]User{admin.ID: admin, signedIn.ID: signedIn, invited.ID: invited}}

			_, err := NewService(users, &revoker{}).Update(t.Context(), admin, tt.id, Update{Email: tt.email, IsAdmin: tt.isAdmin})

			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if len(users.updated) != 0 {
					t.Fatalf("updated %+v after error", users.updated)
				}

				return
			}

			want := updateCall{id: tt.id, email: tt.wantEmail, isAdmin: tt.isAdmin}

			if len(users.updated) != 1 || users.updated[0] != want {
				t.Fatalf("updated %+v, want %+v", users.updated, want)
			}
		})
	}
}

func TestDeleteAllowedUser(t *testing.T) {
	admin := User{ID: uuid.New(), Email: "admin@example.com", IsAdmin: true}
	other := User{ID: uuid.New(), Email: "ada@example.com"}

	tests := []struct {
		name    string
		id      uuid.UUID
		wantErr error
	}{
		{name: "other user is removed", id: other.ID},
		{name: "admin cannot remove themselves", id: admin.ID, wantErr: errs.ErrConflict},
		{name: "unknown user is not found", id: uuid.New(), wantErr: errs.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &allowList{users: map[uuid.UUID]User{admin.ID: admin, other.ID: other}}

			err := NewService(users, &revoker{}).Delete(t.Context(), admin, tt.id)

			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			wantDeleted := 0
			if tt.wantErr == nil {
				wantDeleted = 1
			}

			if len(users.deleted) != wantDeleted {
				t.Fatalf("deleted %v, want %d", users.deleted, wantDeleted)
			}
		})
	}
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
			users := &allowList{users: map[uuid.UUID]User{admin.ID: admin, member.ID: member}, admins: tt.admins}

			revokers := &revoker{}

			err := NewService(users, revokers).DeleteAccount(t.Context(), tt.user, tt.confirmation)

			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if len(users.deleted) != 0 || len(revokers.revoked) != 0 {
					t.Fatalf("deleted %v and revoked %v after error", users.deleted, revokers.revoked)
				}

				return
			}

			if len(users.deleted) != 1 || users.deleted[0] != tt.user.ID {
				t.Fatalf("deleted %v, want %v", users.deleted, tt.user.ID)
			}

			if len(revokers.revoked) != 1 || revokers.revoked[0] != tt.user.ID {
				t.Fatalf("revoked %v, want %v", revokers.revoked, tt.user.ID)
			}
		})
	}
}

type revoker struct {
	revoked []uuid.UUID
}

func (r *revoker) RevokeAll(_ context.Context, userID uuid.UUID) error {
	r.revoked = append(r.revoked, userID)

	return nil
}
