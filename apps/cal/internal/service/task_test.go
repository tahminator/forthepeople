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
	create func(task domain.NewTask) (domain.Task, error)
	remove func(taskID string) error
}

func (f fakeTaskProvider) TaskLists(_ context.Context, credentials calendar.Credentials) ([]domain.TaskList, error) {
	return f.lists(credentials.Email)
}

func (f fakeTaskProvider) Tasks(_ context.Context, _ calendar.Credentials, listID string, since time.Time) ([]domain.Task, error) {
	return f.tasks(listID, since)
}

func (f fakeTaskProvider) CreateTask(_ context.Context, _ calendar.Credentials, _ string, task domain.NewTask) (domain.Task, error) {
	return f.create(task)
}

func (f fakeTaskProvider) DeleteTask(_ context.Context, _ calendar.Credentials, _, taskID string) error {
	return f.remove(taskID)
}

func (f fakeTaskProvider) UpdateTask(_ context.Context, _ calendar.Credentials, listID, taskID string, update domain.TaskUpdate) (domain.Task, error) {
	return f.update(listID, taskID, update)
}

type fakeTaskTimes struct {
	times   map[string]int
	failSet error
}

func (f *fakeTaskTimes) List(context.Context, uuid.UUID) (map[string]int, error) {
	return f.times, nil
}

func (f *fakeTaskTimes) Set(_ context.Context, _ uuid.UUID, taskID string, startMinute int) error {
	if f.failSet != nil {
		return f.failSet
	}

	f.times[taskID] = startMinute

	return nil
}

func (f *fakeTaskTimes) Delete(_ context.Context, _ uuid.UUID, taskID string) error {
	delete(f.times, taskID)

	return nil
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

	return NewTaskService(NewCalendarAccess(accounts, fakeSealer{}, nil), accounts, &fakeTaskTimes{times: map[string]int{}}, provider, nil, metrics.Noop{}, now), items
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

func TestTaskTimesStayInCal(t *testing.T) {
	user := users.User{ID: uuid.New()}
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	stored := domain.Task{ExternalID: "task", ListID: "list", Due: &due}

	var removed []string

	provider := fakeTaskProvider{
		lists:  func(string) ([]domain.TaskList, error) { return []domain.TaskList{{ExternalID: "list"}}, nil },
		tasks:  func(string, time.Time) ([]domain.Task, error) { return []domain.Task{stored}, nil },
		create: func(domain.NewTask) (domain.Task, error) { return stored, nil },
		remove: func(taskID string) error {
			removed = append(removed, taskID)

			return nil
		},
		update: func(_, _ string, update domain.TaskUpdate) (domain.Task, error) {
			task := stored
			if update.ClearDue {
				task.Due = nil
			}

			return task, nil
		},
	}

	var statuses []domain.AccountStatus

	svc, accounts := taskFixture(user, provider, &statuses, "ada@example.com")
	times := &fakeTaskTimes{times: map[string]int{}}
	svc.times = times
	ctx := context.Background()
	id := accounts[0].ID

	if _, err := svc.Create(ctx, user, id, "list", domain.NewTask{Title: "a", StartMinute: new(60)}); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("time without a date: error = %v", err)
	}

	created, err := svc.Create(ctx, user, id, "list", domain.NewTask{Title: "a", Due: &due, StartMinute: new(870)})
	if err != nil || created.StartMinute == nil || *created.StartMinute != 870 {
		t.Fatalf("Create = %+v, %v", created, err)
	}

	listed, err := svc.List(ctx, user)
	if err != nil || listed[0].Tasks[0].StartMinute == nil || *listed[0].Tasks[0].StartMinute != 870 {
		t.Fatalf("List = %+v, %v", listed, err)
	}

	renamed, err := svc.Update(ctx, user, id, "list", "task", domain.TaskUpdate{Title: new("b")})
	if err != nil || renamed.StartMinute == nil || *renamed.StartMinute != 870 {
		t.Fatalf("rename lost the time: %+v, %v", renamed, err)
	}

	cleared, err := svc.Update(ctx, user, id, "list", "task", domain.TaskUpdate{ClearDue: true})
	if err != nil || cleared.StartMinute != nil || len(times.times) != 0 {
		t.Fatalf("clearing the date kept the time: %+v, %v, %v", cleared, times.times, err)
	}

	times.times["task"] = 5
	if err := svc.Delete(ctx, user, id, "list", "task"); err != nil || len(times.times) != 0 {
		t.Fatalf("Delete left %v, %v", times.times, err)
	}

	removed = nil
	times.failSet = errors.New("database down")

	if _, err := svc.Create(ctx, user, id, "list", domain.NewTask{Title: "a", Due: &due, StartMinute: new(1)}); err == nil || len(removed) != 1 {
		t.Errorf("failed time save: error = %v, removed = %v", err, removed)
	}
}
