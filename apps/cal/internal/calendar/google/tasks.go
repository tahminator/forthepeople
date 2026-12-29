package google

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"google.golang.org/api/googleapi"
	tasksapi "google.golang.org/api/tasks/v1"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

const (
	tasksPageSize       = 100
	taskStatusOpen      = "needsAction"
	taskStatusCompleted = "completed"
)

func (p *Provider) tasksService(ctx context.Context, credentials calendar.Credentials) (*tasksapi.Service, error) {
	service, err := tasksapi.NewService(ctx, p.clientOptions(ctx, credentials)...)
	if err != nil {
		return nil, fmt.Errorf("create tasks client: %w", err)
	}

	return service, nil
}

func classifyTasks(err error) error {
	var apiErr *googleapi.Error

	if errors.As(err, &apiErr) && slices.Contains(apiReasons(apiErr), "insufficientPermissions") {
		return fmt.Errorf("%w: %s", calendar.ErrTasksConsent, apiErr.Message)
	}

	return classifyWrite(err)
}

func (p *Provider) TaskLists(ctx context.Context, credentials calendar.Credentials) ([]domain.TaskList, error) {
	service, err := p.tasksService(ctx, credentials)
	if err != nil {
		return nil, err
	}

	call := service.Tasklists.List().MaxResults(tasksPageSize).Context(ctx)
	lists := []domain.TaskList{}

	for {
		page, err := retry(ctx, func() (*tasksapi.TaskLists, error) {
			return call.Do()
		})
		if err != nil {
			return nil, classifyTasks(err)
		}

		for _, item := range page.Items {
			if item != nil {
				lists = append(lists, domain.TaskList{ExternalID: item.Id, Name: item.Title})
			}
		}

		if page.NextPageToken == "" {
			return lists, nil
		}

		call.PageToken(page.NextPageToken)
	}
}

func (p *Provider) Tasks(ctx context.Context, credentials calendar.Credentials, listID string, completedSince time.Time) ([]domain.Task, error) {
	service, err := p.tasksService(ctx, credentials)
	if err != nil {
		return nil, err
	}

	open, err := collectTasks(ctx, listID, service.Tasks.List(listID).ShowCompleted(false))
	if err != nil {
		return nil, err
	}

	done, err := collectTasks(ctx, listID, service.Tasks.List(listID).
		ShowCompleted(true).
		ShowHidden(true).
		CompletedMin(completedSince.UTC().Format(time.RFC3339)))
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{}, len(open))
	for _, task := range open {
		seen[task.ExternalID] = struct{}{}
	}

	for _, task := range done {
		if _, ok := seen[task.ExternalID]; !ok && task.CompletedAt != nil {
			open = append(open, task)
		}
	}

	return open, nil
}

func collectTasks(ctx context.Context, listID string, call *tasksapi.TasksListCall) ([]domain.Task, error) {
	call = call.ShowAssigned(true).MaxResults(tasksPageSize).Context(ctx)
	tasks := []domain.Task{}

	for {
		page, err := retry(ctx, func() (*tasksapi.Tasks, error) {
			return call.Do()
		})
		if err != nil {
			return nil, classifyTasks(err)
		}

		for _, item := range page.Items {
			if item != nil && !item.Deleted {
				tasks = append(tasks, taskData(listID, item))
			}
		}

		if page.NextPageToken == "" {
			return tasks, nil
		}

		call.PageToken(page.NextPageToken)
	}
}

func (p *Provider) CreateTask(ctx context.Context, credentials calendar.Credentials, listID string, task domain.NewTask) (domain.Task, error) {
	service, err := p.tasksService(ctx, credentials)
	if err != nil {
		return domain.Task{}, err
	}

	body := &tasksapi.Task{Title: task.Title, Notes: task.Notes}
	if task.Due != nil {
		body.Due = taskDue(*task.Due)
	}

	created, err := service.Tasks.Insert(listID, body).Context(ctx).Do()
	if err != nil {
		return domain.Task{}, classifyTasks(err)
	}

	return taskData(listID, created), nil
}

func (p *Provider) UpdateTask(ctx context.Context, credentials calendar.Credentials, listID, taskID string, update domain.TaskUpdate) (domain.Task, error) {
	service, err := p.tasksService(ctx, credentials)
	if err != nil {
		return domain.Task{}, err
	}

	body := taskPatch(update)

	updated, err := retry(ctx, func() (*tasksapi.Task, error) {
		return service.Tasks.Patch(listID, taskID, body).Context(ctx).Do()
	})
	if err != nil {
		return domain.Task{}, classifyTasks(err)
	}

	return taskData(listID, updated), nil
}

func taskPatch(update domain.TaskUpdate) *tasksapi.Task {
	body := &tasksapi.Task{}

	if update.Title != nil {
		body.Title = *update.Title
		body.ForceSendFields = append(body.ForceSendFields, "Title")
	}

	if update.Notes != nil {
		body.Notes = *update.Notes
		body.ForceSendFields = append(body.ForceSendFields, "Notes")
	}

	switch {
	case update.ClearDue:
		body.NullFields = append(body.NullFields, "Due")
	case update.Due != nil:
		body.Due = taskDue(*update.Due)
	}

	if update.Completed != nil {
		if *update.Completed {
			body.Status = taskStatusCompleted
		} else {
			body.Status = taskStatusOpen
			body.NullFields = append(body.NullFields, "Completed")
		}
	}

	return body
}

func (p *Provider) DeleteTask(ctx context.Context, credentials calendar.Credentials, listID, taskID string) error {
	service, err := p.tasksService(ctx, credentials)
	if err != nil {
		return err
	}

	_, err = retry(ctx, func() (struct{}, error) {
		return struct{}{}, service.Tasks.Delete(listID, taskID).Context(ctx).Do()
	})
	if err != nil && !isMissing(err) {
		return classifyTasks(err)
	}

	return nil
}

func taskDue(due time.Time) string {
	return due.UTC().Format(time.DateOnly) + "T00:00:00.000Z"
}

func taskData(listID string, item *tasksapi.Task) domain.Task {
	task := domain.Task{
		ExternalID:       item.Id,
		ListID:           listID,
		ParentExternalID: item.Parent,
		Title:            item.Title,
		Notes:            item.Notes,
		Position:         item.Position,
		WebViewLink:      item.WebViewLink,
	}

	if due, err := time.Parse(time.RFC3339, item.Due); err == nil {
		task.Due = new(due.UTC().Truncate(24 * time.Hour))
	}

	if item.Status == taskStatusCompleted {
		task.CompletedAt = new(time.Time{})

		if item.Completed != nil {
			if completed, err := time.Parse(time.RFC3339, *item.Completed); err == nil {
				task.CompletedAt = new(completed.UTC())
			}
		}
	}

	return task
}
