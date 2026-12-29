package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/users"
)

type fakeTaskProvider struct {
	calendar.TaskProvider
	lists  func(email string) ([]domain.TaskList, error)
	tasks  func(listID string, since time.Time) ([]domain.Task, error)
	update func(listID, taskID string, update domain.TaskUpdate) (domain.Task, error)
}

func (f fakeTaskProvider) TaskLists(_ context.Context, credentials calendar.Credentials) ([]domain.TaskList, error) {
	return f.lists(credentials.Email)
}

func (f fakeTaskProvider) Tasks(_ context.Context, _ calendar.Credentials, listID string, since time.Time) ([]domain.Task, error) {
	return f.tasks(listID, since)
}

func (f fakeTaskProvider) UpdateTask(_ context.Context, _ calendar.Credentials, listID, taskID string, update domain.TaskUpdate) (domain.Task, error) {
	return f.update(listID, taskID, update)
}

func taskFixture(user users.User, provider calendar.TaskProvider, statuses *[]domain.AccountStatus, emails ...string) (*TaskService, []domain.Account) {
	items := make([]domain.Account, 0, len(emails))

	for _, email := range emails {
		id := uuid.New()
		cipher := fakeSealer{}.EncryptBound("token", refreshTokenContext(user.ID, id))
		items = append(items, domain.Account{ID: id, UserID: user.ID, Email: email, Status: domain.AccountStatusActive, RefreshTokenCiphertext: &cipher})
	}

	accounts := &fakeAccounts{
		list: func(context.Context, uuid.UUID) ([]domain.Account, error) { return items, nil },
		find: func(_ context.Context, userID, id uuid.UUID) (domain.Account, error) {
			for _, item := range items {
				if item.ID == id && item.UserID == userID {
					return item, nil
				}
			}

			return domain.Account{}, errs.ErrNotFound
		},
		setSyncState: func(_ context.Context, _, _ uuid.UUID, result domain.AccountSyncResult) error {
			*statuses = append(*statuses, result.Status)

			return nil
		},
	}

	now := func() time.Time { return time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC) }

	return NewTaskService(NewCalendarAccess(accounts, fakeSealer{}, nil), accounts, provider, nil, metrics.Noop{}, now), items
}

func TestTaskListReportsAccessPerAccount(t *testing.T) {
	user := users.User{ID: uuid.New()}
	provider := fakeTaskProvider{
		lists: func(email string) ([]domain.TaskList, error) {
			switch email {
			case "old@example.com":
				return nil, calendar.ErrTasksConsent
			case "down@example.com":
				return nil, calendar.ErrUnavailable
			}

			return []domain.TaskList{{ExternalID: "a", Name: "A"}, {ExternalID: "b", Name: "B"}}, nil
		},
		tasks: func(listID string, since time.Time) ([]domain.Task, error) {
			if want := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC); !since.Equal(want) {
				return nil, errors.New("unexpected completed since " + since.String())
			}

			return []domain.Task{{ExternalID: "task-" + listID, ListID: listID}}, nil
		},
	}

	var statuses []domain.AccountStatus

	svc, _ := taskFixture(user, provider, &statuses, "ada@example.com", "old@example.com", "down@example.com")

	got, err := svc.List(context.Background(), user)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	want := []domain.TasksAccess{domain.TasksAccessGranted, domain.TasksAccessNeedsConsent, domain.TasksAccessUnavailable}
	for i, account := range got {
		if account.Access != want[i] {
			t.Errorf("access[%d] = %s, want %s", i, account.Access, want[i])
		}
	}

	if tasks := got[0].Tasks; len(tasks) != 2 || tasks[0].ExternalID != "task-a" || tasks[1].ExternalID != "task-b" {
		t.Errorf("tasks = %+v", tasks)
	}

	if len(statuses) != 0 {
		t.Errorf("account statuses changed: %v", statuses)
	}
}

func TestTaskListFailsWhenEveryAccountIsUnavailable(t *testing.T) {
	user := users.User{ID: uuid.New()}
	provider := fakeTaskProvider{lists: func(string) ([]domain.TaskList, error) { return nil, calendar.ErrUnavailable }}

	var statuses []domain.AccountStatus

	svc, _ := taskFixture(user, provider, &statuses, "ada@example.com")

	if _, err := svc.List(context.Background(), user); !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("List error = %v", err)
	}
}

func TestTaskUpdateMapsErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		want       error
		wantStatus int
	}{
		{name: "no consent keeps the account active", err: calendar.ErrTasksConsent, want: errs.ErrNotAllowed},
		{name: "admin policy keeps the account active", err: calendar.ErrAdminPolicy, want: errs.ErrNotAllowed},
		{name: "missing", err: calendar.ErrNotFound, want: errs.ErrNotFound},
		{name: "unavailable", err: calendar.ErrUnavailable, want: errs.ErrUnavailable},
		{name: "revoked marks the account", err: calendar.ErrReauthRequired, want: errs.ErrReauthRequired, wantStatus: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := users.User{ID: uuid.New()}
			provider := fakeTaskProvider{update: func(string, string, domain.TaskUpdate) (domain.Task, error) { return domain.Task{}, tt.err }}

			var statuses []domain.AccountStatus

			svc, accounts := taskFixture(user, provider, &statuses, "ada@example.com")

			_, err := svc.Update(context.Background(), user, accounts[0].ID, "list", "task", domain.TaskUpdate{Completed: new(true)})
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}

			if len(statuses) != tt.wantStatus {
				t.Errorf("statuses = %v", statuses)
			}
		})
	}
}

func TestTaskUpdateValidatesAndChecksTenancy(t *testing.T) {
	user := users.User{ID: uuid.New()}

	var statuses []domain.AccountStatus

	svc, accounts := taskFixture(user, fakeTaskProvider{}, &statuses, "ada@example.com")

	for _, title := range []string{"   ", strings.Repeat("a", maxTaskTitle+1)} {
		if _, err := svc.Update(context.Background(), user, accounts[0].ID, "list", "task", domain.TaskUpdate{Title: &title}); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("title of %d characters: error = %v", len(title), err)
		}
	}

	stranger := users.User{ID: uuid.New()}
	if err := svc.Delete(context.Background(), stranger, accounts[0].ID, "list", "task"); !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("another user's account: error = %v", err)
	}
}
