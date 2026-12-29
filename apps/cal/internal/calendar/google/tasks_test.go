package google

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"

	tasksapi "google.golang.org/api/tasks/v1"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

const tasksPath = "/tasks/v1/lists/list-1/tasks"

func TestTasksMergesOpenAndCompleted(t *testing.T) {
	fake := newFakeGoogle()
	fake.handle("GET "+tasksPath, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()

		switch {
		case query.Get("showCompleted") == "true":
			writeJSON(w, tasksapi.Tasks{Items: []*tasksapi.Task{
				{Id: "done", Title: "Done", Status: "completed", Completed: new("2026-12-20T10:00:00.000Z")},
				{Id: "open-1", Title: "Pay rent", Status: "needsAction"},
			}})
		case query.Get("pageToken") == "":
			writeJSON(w, tasksapi.Tasks{NextPageToken: "next", Items: []*tasksapi.Task{
				{Id: "open-1", Title: "Pay rent", Status: "needsAction", Due: "2026-12-31T00:00:00.000Z"},
			}})
		default:
			writeJSON(w, tasksapi.Tasks{Items: []*tasksapi.Task{
				{Id: "open-2", Title: "Sub", Parent: "open-1", Status: "needsAction"},
				{Id: "gone", Deleted: true, Status: "needsAction"},
			}})
		}
	})

	since := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	tasks, err := fake.provider(t).Tasks(context.Background(), calendar.Credentials{}, "list-1", since)
	if err != nil {
		t.Fatalf("Tasks: %v", err)
	}

	ids := make([]string, 0, len(tasks))
	for _, task := range tasks {
		ids = append(ids, task.ExternalID)
	}

	if want := []string{"open-1", "open-2", "done"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}

	if due := tasks[0].Due; due == nil || !due.Equal(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("due = %v", due)
	}

	if tasks[0].CompletedAt != nil || tasks[2].CompletedAt == nil {
		t.Errorf("completed = %v, %v", tasks[0].CompletedAt, tasks[2].CompletedAt)
	}

	for _, request := range fake.find(http.MethodGet, tasksPath) {
		if request.param("showAssigned") != "true" {
			t.Errorf("showAssigned = %q", request.param("showAssigned"))
		}

		if request.param("showCompleted") == "true" && (request.param("showHidden") != "true" || request.param("completedMin") != "2026-12-01T00:00:00Z") {
			t.Errorf("completed query = %v", request.query)
		}
	}
}

func TestUpdateTaskBody(t *testing.T) {
	tests := []struct {
		name   string
		update domain.TaskUpdate
		want   map[string]any
	}{
		{name: "complete", update: domain.TaskUpdate{Completed: new(true)}, want: map[string]any{"status": "completed"}},
		{name: "reopen", update: domain.TaskUpdate{Completed: new(false)}, want: map[string]any{"status": "needsAction", "completed": nil}},
		{name: "clear notes and date", update: domain.TaskUpdate{Notes: new(""), ClearDue: true}, want: map[string]any{"notes": "", "due": nil}},
		{
			name:   "rename and move",
			update: domain.TaskUpdate{Title: new("Call"), Due: new(time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC))},
			want:   map[string]any{"title": "Call", "due": "2027-01-02T00:00:00.000Z"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeGoogle()
			fake.handle("PATCH "+tasksPath+"/task-1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tasksapi.Task{Id: "task-1", Status: "needsAction"})
			})

			if _, err := fake.provider(t).UpdateTask(context.Background(), calendar.Credentials{}, "list-1", "task-1", tt.update); err != nil {
				t.Fatalf("UpdateTask: %v", err)
			}

			var body map[string]any
			if err := json.Unmarshal(fake.find(http.MethodPatch, tasksPath+"/task-1")[0].body, &body); err != nil {
				t.Fatalf("decode body: %v", err)
			}

			if !reflect.DeepEqual(body, tt.want) {
				t.Errorf("body = %v, want %v", body, tt.want)
			}
		})
	}
}

func TestDeleteTaskIgnoresMissing(t *testing.T) {
	fake := newFakeGoogle()
	fake.handle("DELETE "+tasksPath+"/task-1", writeStatus(http.StatusNotFound))

	if err := fake.provider(t).DeleteTask(context.Background(), calendar.Credentials{}, "list-1", "task-1"); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
}

func TestClassifyTasks(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want error
	}{
		{name: "scope not granted", err: apiError(http.StatusForbidden, "insufficientPermissions"), want: calendar.ErrTasksConsent},
		{name: "api not enabled", err: apiError(http.StatusForbidden, "accessNotConfigured"), want: calendar.ErrUnavailable},
		{name: "forbidden", err: apiError(http.StatusForbidden, "forbidden"), want: calendar.ErrForbidden},
		{name: "unauthorized", err: apiError(http.StatusUnauthorized, ""), want: calendar.ErrReauthRequired},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classifyTasks(tt.err); !errors.Is(got, tt.want) {
				t.Errorf("classifyTasks = %v, want %v", got, tt.want)
			}
		})
	}
}
