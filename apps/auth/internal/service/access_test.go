package service

import (
	"errors"
	"slices"
	"testing"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
)

type accessFixture struct {
	global   domain.Member
	calAdmin domain.Member
	target   domain.Member
	members  *fakeMembers
	events   *fakePublisher
	grants   *fakeGrants
	service  *AccessService
}

func newAccessFixture() *accessFixture {
	f := &accessFixture{
		global:   member("root@example.com", true),
		calAdmin: member("cal-admin@example.com", false, admin("cal"), allow("fin")),
		target:   member("ada@example.com", false, allow("cal"), admin("fin")),
		events:   &fakePublisher{},
		grants:   &fakeGrants{},
	}
	f.members = newFakeMembers(f.global, f.calAdmin, f.target)
	f.service = NewAccessService(f.members, f.events, f.grants, testClients())

	return f
}

func (f *accessFixture) access(id uuid.UUID) []domain.Access {
	access := slices.Clone(f.members.byID[id].Access)
	slices.SortFunc(access, func(a, b domain.Access) int {
		if a.App < b.App {
			return -1
		}

		return 1
	})

	return access
}

func TestAccessListScopesAppAdminsToTheirApps(t *testing.T) {
	tests := []struct {
		name  string
		actor func(f *accessFixture) domain.Member
		want  []string
	}{
		{name: "global admin sees everyone", actor: func(f *accessFixture) domain.Member { return f.global }},
		{name: "app admin sees their apps", actor: func(f *accessFixture) domain.Member { return f.calAdmin }, want: []string{"cal"}},
		{name: "another app's admin sees theirs", actor: func(f *accessFixture) domain.Member { return f.target }, want: []string{"fin"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAccessFixture()

			_, _, err := f.service.List(t.Context(), tt.actor(f).User, 25, 0)
			if err != nil {
				t.Fatalf("List: %v", err)
			}

			if !slices.Equal(f.members.listed[0], tt.want) {
				t.Errorf("listed apps = %v, want %v", f.members.listed[0], tt.want)
			}
		})
	}
}

func TestAccessListRefusesPeopleWhoManageNothing(t *testing.T) {
	f := newAccessFixture()
	plain := member("plain@example.com", false, allow("cal"))
	f.members.byID[plain.ID] = plain

	if _, _, err := f.service.List(t.Context(), plain.User, 25, 0); !errors.Is(err, domain.ErrNotAnAdmin) {
		t.Fatalf("List error = %v, want %v", err, domain.ErrNotAnAdmin)
	}
}

func TestAccessUpdate(t *testing.T) {
	tests := []struct {
		name       string
		actor      func(f *accessFixture) domain.Member
		input      domain.MemberInput
		wantErr    error
		wantAccess []domain.Access
		wantEvents []string
	}{
		{
			name:       "global admin removes an app and promotes in another",
			actor:      func(f *accessFixture) domain.Member { return f.global },
			input:      domain.MemberInput{Email: "ada@example.com", Access: []domain.Access{admin("cal")}},
			wantAccess: []domain.Access{admin("cal")},
			wantEvents: []string{"cal admin ada@example.com", "fin removed ada@example.com"},
		},
		{
			name:       "making someone a global admin makes them admin in every app they use",
			actor:      func(f *accessFixture) domain.Member { return f.global },
			input:      domain.MemberInput{Email: "ada@example.com", IsAdmin: true, Access: []domain.Access{allow("cal"), admin("fin")}},
			wantAccess: []domain.Access{allow("cal"), admin("fin")},
			wantEvents: []string{"cal admin ada@example.com"},
		},
		{
			name:       "app admin changes only their app and cannot touch the rest",
			actor:      func(f *accessFixture) domain.Member { return f.calAdmin },
			input:      domain.MemberInput{Email: "evil@example.com", IsAdmin: true, Access: []domain.Access{admin("cal"), admin("eml")}},
			wantAccess: []domain.Access{admin("cal"), admin("fin")},
			wantEvents: []string{"cal admin ada@example.com"},
		},
		{
			name:       "app admin removes someone from their app",
			actor:      func(f *accessFixture) domain.Member { return f.calAdmin },
			input:      domain.MemberInput{Access: nil},
			wantAccess: []domain.Access{admin("fin")},
			wantEvents: []string{"cal removed ada@example.com"},
		},
		{
			name:    "unknown apps are refused",
			actor:   func(f *accessFixture) domain.Member { return f.global },
			input:   domain.MemberInput{Email: "ada@example.com", Access: []domain.Access{allow("nope")}},
			wantErr: errs.ErrInvalid,
		},
		{
			name:    "an app listed twice is refused",
			actor:   func(f *accessFixture) domain.Member { return f.global },
			input:   domain.MemberInput{Email: "ada@example.com", Access: []domain.Access{allow("cal"), admin("cal")}},
			wantErr: errs.ErrInvalid,
		},
		{
			name:    "the email of someone who signed in cannot change",
			actor:   func(f *accessFixture) domain.Member { return f.global },
			input:   domain.MemberInput{Email: "other@example.com", Access: []domain.Access{allow("cal")}},
			wantErr: errs.ErrConflict,
		},
		{
			name:    "someone who manages nothing is refused",
			actor:   func(f *accessFixture) domain.Member { return member("x@example.com", false, allow("cal")) },
			input:   domain.MemberInput{},
			wantErr: domain.ErrNotAnAdmin,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAccessFixture()
			actor := tt.actor(f)
			f.members.byID[actor.ID] = actor

			_, err := f.service.Update(t.Context(), actor.User, f.target.ID, tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if len(f.events.events) != 0 {
					t.Errorf("events = %v, want none", f.events.described())
				}

				return
			}

			if got := f.access(f.target.ID); !slices.Equal(got, tt.wantAccess) {
				t.Errorf("access = %v, want %v", got, tt.wantAccess)
			}

			if got := f.events.described(); !slices.Equal(got, tt.wantEvents) {
				t.Errorf("events = %v, want %v", got, tt.wantEvents)
			}
		})
	}
}

func TestAccessUpdateRefusesRemovingYourOwnAdmin(t *testing.T) {
	tests := []struct {
		name  string
		actor func(f *accessFixture) domain.Member
		input domain.MemberInput
	}{
		{
			name:  "global admin",
			actor: func(f *accessFixture) domain.Member { return f.global },
			input: domain.MemberInput{Email: "root@example.com"},
		},
		{
			name:  "app admin",
			actor: func(f *accessFixture) domain.Member { return f.calAdmin },
			input: domain.MemberInput{Access: []domain.Access{allow("cal")}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAccessFixture()
			actor := tt.actor(f)

			_, err := f.service.Update(t.Context(), actor.User, actor.ID, tt.input)
			if !errors.Is(err, domain.ErrSelfAdminRemoval) {
				t.Fatalf("Update error = %v, want %v", err, domain.ErrSelfAdminRemoval)
			}
		})
	}
}

func TestAccessUpdateHidesPeopleOutsideAnAppAdminsApps(t *testing.T) {
	f := newAccessFixture()
	outsider := member("outsider@example.com", false, allow("eml"))
	f.members.byID[outsider.ID] = outsider

	_, err := f.service.Update(t.Context(), f.calAdmin.User, outsider.ID, domain.MemberInput{Access: []domain.Access{allow("cal")}})
	if !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Update error = %v, want %v", err, errs.ErrNotFound)
	}
}

func TestAccessCreate(t *testing.T) {
	tests := []struct {
		name       string
		actor      func(f *accessFixture) domain.Member
		input      domain.MemberInput
		wantErr    error
		wantAdmin  bool
		wantAccess []domain.Access
	}{
		{
			name:       "global admin adds a global admin",
			actor:      func(f *accessFixture) domain.Member { return f.global },
			input:      domain.MemberInput{Email: " new@example.com ", IsAdmin: true, Access: []domain.Access{allow("eml")}},
			wantAdmin:  true,
			wantAccess: []domain.Access{allow("eml")},
		},
		{
			name:       "app admin adds someone to their app only",
			actor:      func(f *accessFixture) domain.Member { return f.calAdmin },
			input:      domain.MemberInput{Email: "new@example.com", IsAdmin: true, Access: []domain.Access{allow("cal"), allow("eml")}},
			wantAccess: []domain.Access{allow("cal")},
		},
		{
			name:    "app admin must grant one of their apps",
			actor:   func(f *accessFixture) domain.Member { return f.calAdmin },
			input:   domain.MemberInput{Email: "new@example.com", Access: []domain.Access{allow("eml")}},
			wantErr: domain.ErrNoManagedAccess,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAccessFixture()

			created, err := f.service.Create(t.Context(), tt.actor(f).User, tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Create error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if created.Email != "new@example.com" || created.IsAdmin != tt.wantAdmin {
				t.Errorf("created = %s admin %t, want new@example.com admin %t", created.Email, created.IsAdmin, tt.wantAdmin)
			}

			if got := f.access(created.ID); !slices.Equal(got, tt.wantAccess) {
				t.Errorf("access = %v, want %v", got, tt.wantAccess)
			}

			if len(f.events.events) != 0 {
				t.Errorf("events = %v, want none for a new person", f.events.described())
			}
		})
	}
}

func TestAccessCreateExistingEmail(t *testing.T) {
	t.Run("global admin gets a conflict", func(t *testing.T) {
		f := newAccessFixture()

		_, err := f.service.Create(t.Context(), f.global.User, domain.MemberInput{Email: "ADA@example.com", Access: []domain.Access{allow("eml")}})
		if !errors.Is(err, errs.ErrConflict) {
			t.Fatalf("Create error = %v, want %v", err, errs.ErrConflict)
		}
	})

	t.Run("app admin adds access without removing any", func(t *testing.T) {
		f := newAccessFixture()
		outsider := member("outsider@example.com", false, allow("eml"))
		f.members.byID[outsider.ID] = outsider

		if _, err := f.service.Create(t.Context(), f.calAdmin.User, domain.MemberInput{Email: "outsider@example.com", Access: []domain.Access{admin("cal")}}); err != nil {
			t.Fatalf("Create: %v", err)
		}

		want := []domain.Access{admin("cal"), allow("eml")}
		if got := f.access(outsider.ID); !slices.Equal(got, want) {
			t.Errorf("access = %v, want %v", got, want)
		}
	})
}

func TestAccessDelete(t *testing.T) {
	tests := []struct {
		name    string
		actor   func(f *accessFixture) domain.Member
		target  func(f *accessFixture) uuid.UUID
		wantErr error
	}{
		{name: "global admin removes someone", actor: func(f *accessFixture) domain.Member { return f.global }, target: func(f *accessFixture) uuid.UUID { return f.target.ID }},
		{name: "app admins cannot remove people", actor: func(f *accessFixture) domain.Member { return f.calAdmin }, target: func(f *accessFixture) uuid.UUID { return f.target.ID }, wantErr: domain.ErrGlobalAdminOnly},
		{name: "nobody removes themselves", actor: func(f *accessFixture) domain.Member { return f.global }, target: func(f *accessFixture) uuid.UUID { return f.global.ID }, wantErr: errs.ErrConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAccessFixture()

			err := f.service.Delete(t.Context(), tt.actor(f).User, tt.target(f))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Delete error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if len(f.members.deleted) != 0 {
					t.Errorf("deleted = %v, want none", f.members.deleted)
				}

				return
			}

			want := []string{"cal removed ada@example.com", "fin removed ada@example.com"}
			if got := f.events.described(); !slices.Equal(got, want) {
				t.Errorf("events = %v, want %v", got, want)
			}

			if !slices.Equal(f.members.deleted, []uuid.UUID{f.target.ID}) {
				t.Errorf("deleted = %v, want %v", f.members.deleted, f.target.ID)
			}
		})
	}
}

func TestAccessDeleteAccount(t *testing.T) {
	t.Run("removes the person from every app", func(t *testing.T) {
		f := newAccessFixture()

		if err := f.service.DeleteAccount(t.Context(), f.target.User, "I want to delete my account"); err != nil {
			t.Fatalf("DeleteAccount: %v", err)
		}

		want := []string{"cal removed ada@example.com", "fin removed ada@example.com"}
		if got := f.events.described(); !slices.Equal(got, want) {
			t.Errorf("events = %v, want %v", got, want)
		}
	})

	t.Run("the only global admin cannot leave", func(t *testing.T) {
		f := newAccessFixture()

		err := f.service.DeleteAccount(t.Context(), f.global.User, "I want to delete my account")
		if !errors.Is(err, errs.ErrConflict) {
			t.Fatalf("DeleteAccount error = %v, want %v", err, errs.ErrConflict)
		}

		if len(f.members.deleted) != 0 || len(f.events.events) != 0 {
			t.Errorf("deleted %v and published %v, want nothing", f.members.deleted, f.events.described())
		}
	})

	t.Run("needs the confirmation phrase", func(t *testing.T) {
		f := newAccessFixture()

		if err := f.service.DeleteAccount(t.Context(), f.target.User, "yes"); !errors.Is(err, errs.ErrNotConfirmed) {
			t.Fatalf("DeleteAccount error = %v, want %v", err, errs.ErrNotConfirmed)
		}
	})
}

func TestAccessLeave(t *testing.T) {
	tests := []struct {
		name       string
		app        string
		unknown    bool
		wantAccess []domain.Access
		wantEvents []string
		wantGrants []string
	}{
		{name: "removes the app and its MCP connections without telling the app, since it deletes the data itself", app: "cal", wantAccess: []domain.Access{admin("fin")}, wantGrants: []string{"https://cal.example.com/mcp", "https://cal.example.com/api/embeds"}},
		{name: "an app they cannot use is a no-op", app: "eml", wantAccess: []domain.Access{allow("cal"), admin("fin")}},
		{name: "a person who is gone is a no-op", app: "cal", unknown: true, wantAccess: []domain.Access{allow("cal"), admin("fin")}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAccessFixture()

			userID := f.target.ID
			if tt.unknown {
				userID = uuid.New()
			}

			if err := f.service.Leave(t.Context(), tt.app, userID); err != nil {
				t.Fatalf("Leave: %v", err)
			}

			if got := f.access(f.target.ID); !slices.Equal(got, tt.wantAccess) {
				t.Errorf("access = %v, want %v", got, tt.wantAccess)
			}

			if got := f.events.described(); !slices.Equal(got, tt.wantEvents) {
				t.Errorf("events = %v, want %v", got, tt.wantEvents)
			}

			if !slices.Equal(f.grants.revoked, tt.wantGrants) {
				t.Errorf("revoked grants for %v, want %v", f.grants.revoked, tt.wantGrants)
			}
		})
	}
}
