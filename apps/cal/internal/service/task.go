package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
	"uuid"

	"golang.org/x/sync/errgroup"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	completedTaskDays   = 30
	taskLookupTimeout   = 10 * time.Second
	taskListConcurrency = 6
	maxTaskTitle        = 1024
	maxTaskNotes        = 8192
)

var errTimeNeedsDate = fmt.Errorf("%w: a task needs a date to have a time", errs.ErrInvalid)

type AccountTasks struct {
	AccountID uuid.UUID
	Access    domain.TasksAccess
	Lists     []domain.TaskList
	Tasks     []domain.Task
}

type TaskService struct {
	access   CalendarOpener
	accounts repository.AccountRepository
	times    repository.TaskTimeRepository
	provider calendar.TaskProvider
	limiter  *ratelimit.Limiter
	recorder metrics.Recorder
	now      func() time.Time
}

func NewTaskService(
	access CalendarOpener,
	accounts repository.AccountRepository,
	times repository.TaskTimeRepository,
	provider calendar.TaskProvider,
	limiter *ratelimit.Limiter,
	recorder metrics.Recorder,
	now func() time.Time,
) *TaskService {
	return &TaskService{access: access, accounts: accounts, times: times, provider: provider, limiter: limiter, recorder: recorder, now: now}
}

func (s *TaskService) List(ctx context.Context, user users.User) ([]AccountTasks, error) {
	accounts, err := s.accounts.List(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	lookupCtx, cancel := context.WithTimeout(ctx, taskLookupTimeout)
	defer cancel()

	results := make([]AccountTasks, len(accounts))

	var wg sync.WaitGroup

	for i, account := range accounts {
		wg.Go(func() {
			results[i] = s.accountTasks(lookupCtx, account)
		})
	}

	wg.Wait()

	if len(results) == 0 {
		return results, nil
	}

	for _, result := range results {
		if result.Access != domain.TasksAccessUnavailable {
			return results, nil
		}
	}

	return nil, fmt.Errorf("%w: Google Tasks could not be reached", errs.ErrUnavailable)
}

func (s *TaskService) accountTasks(ctx context.Context, account domain.Account) AccountTasks {
	result := AccountTasks{AccountID: account.ID, Access: domain.TasksAccessUnavailable}

	if account.Status == domain.AccountStatusNeedsReauth {
		return result
	}

	open, err := s.access.For(account)
	if err != nil {
		slog.WarnContext(ctx, "open account for tasks", "account", account.ID, "err", err)

		return result
	}

	lists, tasks, err := s.load(ctx, open)
	recordProviderCall(s.recorder, metrics.ProviderOperationTasks, err)

	switch {
	case errors.Is(err, calendar.ErrTasksConsent):
		result.Access = domain.TasksAccessNeedsConsent
	case err != nil:
		slog.WarnContext(ctx, "load tasks", "account", account.ID, "err", err)
	default:
		times, err := s.times.List(ctx, account.ID)
		if err != nil {
			slog.WarnContext(ctx, "load task times", "account", account.ID, "err", err)

			return result
		}

		for i := range tasks {
			if minute, ok := times[tasks[i].ExternalID]; ok && tasks[i].Due != nil {
				tasks[i].StartMinute = &minute
			}
		}

		result.Access = domain.TasksAccessGranted
		result.Lists = lists
		result.Tasks = tasks
	}

	return result
}

func (s *TaskService) load(ctx context.Context, open OpenAccount) ([]domain.TaskList, []domain.Task, error) {
	lists, err := s.provider.TaskLists(ctx, open.Credentials)
	if err != nil {
		return nil, nil, err
	}

	since := s.now().AddDate(0, 0, -completedTaskDays)
	batches := make([][]domain.Task, len(lists))
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(taskListConcurrency)

	for i, list := range lists {
		group.Go(func() error {
			batch, err := s.provider.Tasks(groupCtx, open.Credentials, list.ExternalID, since)
			batches[i] = batch

			return err
		})
	}

	if err := group.Wait(); err != nil {
		return nil, nil, err
	}

	var tasks []domain.Task
	for _, batch := range batches {
		tasks = append(tasks, batch...)
	}

	return lists, tasks, nil
}

func (s *TaskService) Create(ctx context.Context, user users.User, accountID uuid.UUID, listID string, task domain.NewTask) (domain.Task, error) {
	task.Title = strings.TrimSpace(task.Title)

	if err := checkTaskText(&task.Title, &task.Notes); err != nil {
		return domain.Task{}, err
	}

	if task.StartMinute != nil && task.Due == nil {
		return domain.Task{}, errTimeNeedsDate
	}

	open, err := s.openForWrite(ctx, user, accountID)
	if err != nil {
		return domain.Task{}, err
	}

	created, err := s.provider.CreateTask(ctx, open.Credentials, listID, task)
	if err := s.finishWrite(ctx, open, err); err != nil {
		return domain.Task{}, err
	}

	if task.StartMinute == nil {
		return created, nil
	}

	if err := s.times.Set(ctx, accountID, created.ExternalID, *task.StartMinute); err != nil {
		if undoErr := s.provider.DeleteTask(context.WithoutCancel(ctx), open.Credentials, listID, created.ExternalID); undoErr != nil {
			slog.WarnContext(ctx, "undo task without its time", "account", accountID, "err", undoErr)
		}

		return domain.Task{}, err
	}

	created.StartMinute = task.StartMinute

	return created, nil
}

func (s *TaskService) Update(ctx context.Context, user users.User, accountID uuid.UUID, listID, taskID string, update domain.TaskUpdate) (domain.Task, error) {
	if update.Title != nil {
		update.Title = new(strings.TrimSpace(*update.Title))
	}

	if err := checkTaskText(update.Title, update.Notes); err != nil {
		return domain.Task{}, err
	}

	open, err := s.openForWrite(ctx, user, accountID)
	if err != nil {
		return domain.Task{}, err
	}

	updated, err := s.provider.UpdateTask(ctx, open.Credentials, listID, taskID, update)
	if err := s.finishWrite(ctx, open, err); err != nil {
		return domain.Task{}, err
	}

	updated.StartMinute, err = s.saveTime(ctx, accountID, updated, update)

	return updated, err
}

func (s *TaskService) saveTime(ctx context.Context, accountID uuid.UUID, task domain.Task, update domain.TaskUpdate) (*int, error) {
	switch {
	case update.ClearTime || update.ClearDue:
		return nil, s.times.Delete(ctx, accountID, task.ExternalID)
	case update.StartMinute != nil && task.Due == nil:
		return nil, errTimeNeedsDate
	case update.StartMinute != nil:
		return update.StartMinute, s.times.Set(ctx, accountID, task.ExternalID, *update.StartMinute)
	}

	times, err := s.times.List(ctx, accountID)
	if err != nil {
		return nil, err
	}

	if minute, ok := times[task.ExternalID]; ok && task.Due != nil {
		return &minute, nil
	}

	return nil, nil
}

func (s *TaskService) Delete(ctx context.Context, user users.User, accountID uuid.UUID, listID, taskID string) error {
	open, err := s.openForWrite(ctx, user, accountID)
	if err != nil {
		return err
	}

	if err := s.finishWrite(ctx, open, s.provider.DeleteTask(ctx, open.Credentials, listID, taskID)); err != nil {
		return err
	}

	return s.times.Delete(ctx, accountID, taskID)
}

func (s *TaskService) openForWrite(ctx context.Context, user users.User, accountID uuid.UUID) (OpenAccount, error) {
	open, err := s.access.Open(ctx, user, accountID)
	if err != nil {
		return OpenAccount{}, err
	}

	if err := allowEventWrite(ctx, s.limiter, user.ID); err != nil {
		return OpenAccount{}, err
	}

	return open, nil
}

func (s *TaskService) finishWrite(ctx context.Context, open OpenAccount, err error) error {
	recordProviderCall(s.recorder, metrics.ProviderOperationTaskWrite, err)

	switch {
	case errors.Is(err, calendar.ErrTasksConsent):
		return fmt.Errorf("%w: allow cal to use Google Tasks for this account", errs.ErrNotAllowed)
	case errors.Is(err, calendar.ErrNotFound):
		return fmt.Errorf("%w: this task no longer exists in Google Tasks", errs.ErrNotFound)
	case errors.Is(err, calendar.ErrForbidden), errors.Is(err, calendar.ErrAdminPolicy):
		return fmt.Errorf("%w: Google Tasks does not allow this change", errs.ErrNotAllowed)
	case errors.Is(err, calendar.ErrUnavailable):
		return fmt.Errorf("%w: Google Tasks could not be reached", errs.ErrUnavailable)
	}

	return providerFailure(ctx, s.accounts, open, err)
}

func checkTaskText(title, notes *string) error {
	if title != nil && *title == "" {
		return fmt.Errorf("%w: a task needs a title", errs.ErrInvalid)
	}

	if title != nil && utf8.RuneCountInString(*title) > maxTaskTitle {
		return fmt.Errorf("%w: a task title can have at most %d characters", errs.ErrInvalid, maxTaskTitle)
	}

	if notes != nil && utf8.RuneCountInString(*notes) > maxTaskNotes {
		return fmt.Errorf("%w: task notes can have at most %d characters", errs.ErrInvalid, maxTaskNotes)
	}

	return nil
}
