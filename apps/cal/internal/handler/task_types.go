package handler

import (
	"fmt"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
)

type TaskAccount struct {
	AccountID uuid.UUID `json:"accountId"`
	Access    string    `json:"access" enum:"granted,needs_consent,unavailable" doc:"needs_consent means the user has not let cal use Google Tasks for this account"`
}

type TaskList struct {
	ID        string    `json:"id"`
	AccountID uuid.UUID `json:"accountId"`
	Name      string    `json:"name"`
}

type Task struct {
	ID          string    `json:"id"`
	AccountID   uuid.UUID `json:"accountId"`
	ListID      string    `json:"listId"`
	ParentID    string    `json:"parentId" doc:"Task this is a subtask of, empty for a top-level task"`
	Title       string    `json:"title"`
	Notes       string    `json:"notes"`
	Due         string    `json:"due" doc:"YYYY-MM-DD, empty when the task has no date"`
	Time        string    `json:"time" doc:"HH:MM on the due date, empty when the task has no time. Stored in cal, not in Google Tasks"`
	Completed   bool      `json:"completed"`
	CompletedAt string    `json:"completedAt" doc:"RFC 3339, empty while the task is open"`
	Position    string    `json:"position"`
	WebViewLink string    `json:"webViewLink"`
}

func newTask(accountID uuid.UUID, task domain.Task) Task {
	result := Task{
		ID:          task.ExternalID,
		AccountID:   accountID,
		ListID:      task.ListID,
		ParentID:    task.ParentExternalID,
		Title:       task.Title,
		Notes:       task.Notes,
		Completed:   task.CompletedAt != nil,
		Position:    task.Position,
		WebViewLink: task.WebViewLink,
	}

	if task.Due != nil {
		result.Due = task.Due.Format(time.DateOnly)
	}

	if task.StartMinute != nil {
		result.Time = fmt.Sprintf("%02d:%02d", *task.StartMinute/60, *task.StartMinute%60)
	}

	if task.CompletedAt != nil && !task.CompletedAt.IsZero() {
		result.CompletedAt = task.CompletedAt.Format(time.RFC3339)
	}

	return result
}

type TaskBoard struct {
	Accounts []TaskAccount `json:"accounts" nullable:"false"`
	Lists    []TaskList    `json:"lists" nullable:"false"`
	Items    []Task        `json:"items" nullable:"false"`
}

func newTaskBoard(accounts []service.AccountTasks) TaskBoard {
	board := TaskBoard{Accounts: []TaskAccount{}, Lists: []TaskList{}, Items: []Task{}}

	for _, account := range accounts {
		board.Accounts = append(board.Accounts, TaskAccount{AccountID: account.AccountID, Access: string(account.Access)})

		for _, list := range account.Lists {
			board.Lists = append(board.Lists, TaskList{ID: list.ExternalID, AccountID: account.AccountID, Name: list.Name})
		}

		for _, task := range account.Tasks {
			board.Items = append(board.Items, newTask(account.AccountID, task))
		}
	}

	return board
}

type TaskBoardOutput struct {
	Body TaskBoard
}

type TaskOutput struct {
	Body Task
}

type TaskListPathInput struct {
	AccountID string `path:"accountId" format:"uuid"`
	ListID    string `path:"listId" minLength:"1" maxLength:"256"`
}

type TaskPathInput struct {
	TaskListPathInput
	TaskID string `path:"taskId" minLength:"1" maxLength:"256"`
}

type CreateTaskBody struct {
	Title string `json:"title" minLength:"1" maxLength:"1024"`
	Notes string `json:"notes,omitempty" maxLength:"8192" required:"false"`
	Due   string `json:"due,omitempty" required:"false" doc:"YYYY-MM-DD, or empty for no date"`
	Time  string `json:"time,omitempty" required:"false" doc:"HH:MM on the due date, or empty for no time"`
}

type CreateTaskInput struct {
	TaskListPathInput
	Body CreateTaskBody
}

type UpdateTaskBody struct {
	Title     *string `json:"title,omitempty" minLength:"1" maxLength:"1024" required:"false"`
	Notes     *string `json:"notes,omitempty" maxLength:"8192" required:"false"`
	Due       *string `json:"due,omitempty" required:"false" doc:"YYYY-MM-DD, or empty to clear the date and time"`
	Time      *string `json:"time,omitempty" required:"false" doc:"HH:MM on the due date, or empty to clear the time"`
	Completed *bool   `json:"completed,omitempty" required:"false"`
}

type UpdateTaskInput struct {
	TaskPathInput
	Body UpdateTaskBody
}
