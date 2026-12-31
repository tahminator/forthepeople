package handler

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	taskListPath = "/accounts/{accountId}/task-lists/{listId}/tasks"
	taskPath     = taskListPath + "/{taskId}"
)

type TaskHandler struct {
	tasks *service.TaskService
}

func NewTaskHandler(tasks *service.TaskService) *TaskHandler {
	return &TaskHandler{tasks: tasks}
}

func (h *TaskHandler) Register(api huma.API) {
	tags := []string{"tasks"}

	huma.Register(api, huma.Operation{
		OperationID: "list-tasks",
		Method:      http.MethodGet,
		Path:        "/tasks",
		Summary:     "Google Tasks across the user's accounts: open tasks and those completed in the last 30 days",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID:   "create-task",
		Method:        http.MethodPost,
		Path:          taskListPath,
		Summary:       "Add a task to a Google Tasks list",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusCreated,
	}, h.create)

	huma.Register(api, huma.Operation{
		OperationID: "update-task",
		Method:      http.MethodPatch,
		Path:        taskPath,
		Summary:     "Change, complete or reopen a task",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID:   "delete-task",
		Method:        http.MethodDelete,
		Path:          taskPath,
		Summary:       "Delete a task",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)
}

func parseDue(raw string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}

	due, err := time.Parse(time.DateOnly, raw)
	if err != nil {
		return nil, fmt.Errorf("%w: due must be YYYY-MM-DD", errs.ErrInvalid)
	}

	return &due, nil
}

func parseTaskTime(raw string) (*int, error) {
	if raw == "" {
		return nil, nil
	}

	parsed, err := time.Parse("15:04", raw)
	if err != nil {
		return nil, fmt.Errorf("%w: time must be HH:MM", errs.ErrInvalid)
	}

	return new(parsed.Hour()*60 + parsed.Minute()), nil
}

func (h *TaskHandler) list(ctx context.Context, _ *struct{}) (*TaskBoardOutput, error) {
	accounts, err := h.tasks.List(ctx, users.Current(ctx))
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &TaskBoardOutput{Body: newTaskBoard(accounts)}, nil
}

func (h *TaskHandler) create(ctx context.Context, input *CreateTaskInput) (*TaskOutput, error) {
	accountID, err := httpkit.ParseID(input.AccountID)
	if err != nil {
		return nil, err
	}

	due, err := parseDue(input.Body.Due)
	if err != nil {
		return nil, problem(ctx, err)
	}

	startMinute, err := parseTaskTime(input.Body.Time)
	if err != nil {
		return nil, problem(ctx, err)
	}

	task, err := h.tasks.Create(ctx, users.Current(ctx), accountID, input.ListID, domain.NewTask{
		Title:       input.Body.Title,
		Notes:       input.Body.Notes,
		Due:         due,
		StartMinute: startMinute,
	})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &TaskOutput{Body: newTask(accountID, task)}, nil
}

func (h *TaskHandler) update(ctx context.Context, input *UpdateTaskInput) (*TaskOutput, error) {
	accountID, err := httpkit.ParseID(input.AccountID)
	if err != nil {
		return nil, err
	}

	update := domain.TaskUpdate{Title: input.Body.Title, Notes: input.Body.Notes, Completed: input.Body.Completed}

	if input.Body.Due != nil {
		update.Due, err = parseDue(*input.Body.Due)
		if err != nil {
			return nil, problem(ctx, err)
		}

		update.ClearDue = update.Due == nil
	}

	if input.Body.Time != nil {
		update.StartMinute, err = parseTaskTime(*input.Body.Time)
		if err != nil {
			return nil, problem(ctx, err)
		}

		update.ClearTime = update.StartMinute == nil
	}

	task, err := h.tasks.Update(ctx, users.Current(ctx), accountID, input.ListID, input.TaskID, update)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &TaskOutput{Body: newTask(accountID, task)}, nil
}

func (h *TaskHandler) remove(ctx context.Context, input *TaskPathInput) (*struct{}, error) {
	accountID, err := httpkit.ParseID(input.AccountID)
	if err != nil {
		return nil, err
	}

	if err := h.tasks.Delete(ctx, users.Current(ctx), accountID, input.ListID, input.TaskID); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}
