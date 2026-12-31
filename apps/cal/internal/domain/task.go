package domain

import "time"

type TasksAccess string

const (
	TasksAccessGranted      TasksAccess = "granted"
	TasksAccessNeedsConsent TasksAccess = "needs_consent"
	TasksAccessUnavailable  TasksAccess = "unavailable"
)

func (a TasksAccess) Valid() bool {
	switch a {
	case TasksAccessGranted, TasksAccessNeedsConsent, TasksAccessUnavailable:
		return true
	}

	return false
}

type TaskList struct {
	ExternalID string
	Name       string
}

type Task struct {
	ExternalID       string
	ListID           string
	ParentExternalID string
	Title            string
	Notes            string
	Due              *time.Time
	StartMinute      *int
	CompletedAt      *time.Time
	Position         string
	WebViewLink      string
}

type NewTask struct {
	Title       string
	Notes       string
	Due         *time.Time
	StartMinute *int
}

type TaskUpdate struct {
	Title       *string
	Notes       *string
	Due         *time.Time
	ClearDue    bool
	StartMinute *int
	ClearTime   bool
	Completed   *bool
}
