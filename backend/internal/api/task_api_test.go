package api

import (
	"database/sql"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/joaopaulomendes95/goworkout/internal/middleware"
	"github.com/joaopaulomendes95/goworkout/internal/store"
)

type fakeTaskStore struct {
	tasks     []store.Task
	task      *store.Task
	err       error
	created   *store.Task
	updated   *store.Task
	status    string
	today     time.Time
	expected  *string
	limit     int
	offset    int
	deletedID int
}

func (f *fakeTaskStore) GetTasksForUser(userID, limit, offset int) ([]store.Task, error) {
	f.limit = limit
	f.offset = offset
	return f.tasks, f.err
}

func (f *fakeTaskStore) GetTaskByID(id, userID int) (*store.Task, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.task == nil || f.task.ID != id || f.task.UserID != userID {
		return nil, nil
	}
	return f.task, nil
}

func (f *fakeTaskStore) CreateTask(task *store.Task) (*store.Task, error) {
	if f.err != nil {
		return nil, f.err
	}
	task.ID = 1
	f.created = task
	return task, nil
}

func (f *fakeTaskStore) UpdateTask(task *store.Task) error {
	if f.err != nil {
		return f.err
	}
	f.updated = task
	return nil
}

func (f *fakeTaskStore) DeleteTask(id, userID int) error {
	f.deletedID = id
	return f.err
}

func (f *fakeTaskStore) SetTaskStatus(
	id, userID int,
	status string,
	today time.Time,
	expectedDueDate *string,
) (*store.Task, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.status = status
	f.today = today
	f.expected = expectedDueDate
	return f.task, nil
}

func TestTaskLimitFromRequest(t *testing.T) {
	tests := []struct {
		query string
		want  int
	}{
		{"", defaultTaskLimit},
		{"?limit=5", 5},
		{"?limit=0", defaultTaskLimit},
		{"?limit=abc", defaultTaskLimit},
		{"?limit=5000", maxTaskLimit},
	}
	for _, tc := range tests {
		req := httptest.NewRequest(http.MethodGet, "/tasks"+tc.query, nil)
		if got := taskLimitFromRequest(req); got != tc.want {
			t.Errorf("%q: got %d, want %d", tc.query, got, tc.want)
		}
	}
}

func TestTaskOffsetFromRequest(t *testing.T) {
	tests := []struct {
		query string
		want  int
	}{
		{"", 0},
		{"?offset=25", 25},
		{"?offset=-1", 0},
		{"?offset=abc", 0},
	}
	for _, tc := range tests {
		req := httptest.NewRequest(http.MethodGet, "/tasks"+tc.query, nil)
		if got := taskOffsetFromRequest(req); got != tc.want {
			t.Errorf("%q: got %d, want %d", tc.query, got, tc.want)
		}
	}
}

func TestValidateTaskRequest(t *testing.T) {
	due := "2026-02-01"
	badDue := "tomorrow"
	tests := []struct {
		name    string
		req     taskRequest
		wantErr bool
	}{
		{"valid with defaults", taskRequest{Title: " Pay rent ", ProjectID: new(int), LabelIDs: []int{2, 2, 3}}, false},
		{"empty title", taskRequest{Title: "   "}, true},
		{"long title", taskRequest{Title: strings.Repeat("a", 256)}, true},
		{"bad priority", taskRequest{Title: "x", Priority: "urgent"}, true},
		{"bad recurrence", taskRequest{Title: "x", Recurrence: "yearly"}, true},
		{"bad due date", taskRequest{Title: "x", DueDate: &badDue}, true},
		{"valid due date", taskRequest{Title: "x", DueDate: &due}, false},
		{"invalid label", taskRequest{Title: "x", LabelIDs: []int{0}}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			details, err := validateTaskRequest(tc.req)
			if (err != nil) != tc.wantErr {
				t.Fatalf("got error %v, want error %v", err, tc.wantErr)
			}
			if err == nil && tc.name == "valid with defaults" {
				if details.Priority != "medium" || details.Recurrence != "none" || len(details.LabelIDs) != 2 {
					t.Fatalf("unexpected details: %+v", details)
				}
			}
		})
	}
}

func TestCreateTaskHandler(t *testing.T) {
	logger := log.New(io.Discard, "", 0)
	tests := []struct {
		name       string
		body       string
		storeErr   error
		wantStatus int
	}{
		{"created", `{"title":"Pay rent","priority":"high","project_id":2,"label_ids":[3]}`, nil, http.StatusCreated},
		{"invalid", `{"title":""}`, nil, http.StatusBadRequest},
		{"bad reference", `{"title":"Pay rent","project_id":99}`, store.ErrInvalidReference, http.StatusBadRequest},
		{"store failure", `{"title":"Pay rent"}`, errors.New("db down"), http.StatusInternalServerError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fs := &fakeTaskStore{err: tc.storeErr}
			h := NewTaskAPI(fs, logger)
			req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(tc.body))
			req = middleware.SetUser(req, &store.User{ID: 1})
			rec := httptest.NewRecorder()
			h.HandleCreateTask(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("got %d, want %d (body %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if tc.wantStatus == http.StatusCreated && (fs.created == nil || fs.created.Status != "todo") {
				t.Fatalf("task not created correctly: %+v", fs.created)
			}
		})
	}
}

func TestUpdateTaskHandler(t *testing.T) {
	logger := log.New(io.Discard, "", 0)
	existing := &store.Task{ID: 1, UserID: 1, Title: "old", Status: "todo"}
	fs := &fakeTaskStore{task: existing}
	h := NewTaskAPI(fs, logger)
	router := chi.NewRouter()
	router.Put("/tasks/{id}", h.HandleUpdateTask)
	req := httptest.NewRequest(http.MethodPut, "/tasks/1", strings.NewReader(`{"title":"new","due_date":"2026-02-01"}`))
	req = middleware.SetUser(req, &store.User{ID: 1})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fs.updated == nil || fs.updated.Title != "new" || fs.updated.DueDate == nil || *fs.updated.DueDate != "2026-02-01" {
		t.Fatalf("updated task wrong: %+v", fs.updated)
	}

	fs.task = nil
	req = httptest.NewRequest(http.MethodPut, "/tasks/1", strings.NewReader(`{"title":"new"}`))
	req = middleware.SetUser(req, &store.User{ID: 1})
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing task reload: got %d, want 404", rec.Code)
	}
}

func TestGetTasksHandlerPassesPage(t *testing.T) {
	fs := &fakeTaskStore{}
	h := NewTaskAPI(fs, log.New(io.Discard, "", 0))
	req := httptest.NewRequest(http.MethodGet, "/tasks?limit=20&offset=40", nil)
	req = middleware.SetUser(req, &store.User{ID: 1})
	rec := httptest.NewRecorder()
	h.HandleGetTasks(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200", rec.Code)
	}
	if fs.limit != 20 || fs.offset != 40 {
		t.Fatalf("got limit=%d offset=%d, want 20 and 40", fs.limit, fs.offset)
	}
}

func TestSetTaskStatusHandler(t *testing.T) {
	logger := log.New(io.Discard, "", 0)
	task := &store.Task{ID: 1, UserID: 1, Title: "task", Status: "todo"}
	fs := &fakeTaskStore{task: task}
	h := NewTaskAPI(fs, logger)
	router := chi.NewRouter()
	router.Patch("/tasks/{id}/status", h.HandleSetTaskStatus)

	do := func(body string) int {
		req := httptest.NewRequest(http.MethodPatch, "/tasks/1/status", strings.NewReader(body))
		req = middleware.SetUser(req, &store.User{ID: 1})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}
	if got := do(`{"status":"done"}`); got != http.StatusOK || fs.status != "done" {
		t.Fatalf("done: got %d status %q", got, fs.status)
	}
	if got := do(`{"status":"later"}`); got != http.StatusBadRequest {
		t.Fatalf("invalid status: got %d, want 400", got)
	}
	fs.task = nil
	if got := do(`{"status":"doing"}`); got != http.StatusNotFound {
		t.Fatalf("missing task: got %d, want 404", got)
	}
	fs.err = sql.ErrNoRows
	if got := do(`{"status":"doing"}`); got != http.StatusNotFound {
		t.Fatalf("store not found: got %d, want 404", got)
	}
}

func TestSetTaskStatusValidatesDateAndConflict(t *testing.T) {
	fs := &fakeTaskStore{task: &store.Task{ID: 1, UserID: 1, Title: "task", Status: "todo"}}
	h := NewTaskAPI(fs, log.New(io.Discard, "", 0))
	router := chi.NewRouter()
	router.Patch("/tasks/{id}/status", h.HandleSetTaskStatus)

	do := func(body string) int {
		req := httptest.NewRequest(http.MethodPatch, "/tasks/1/status", strings.NewReader(body))
		req = middleware.SetUser(req, &store.User{ID: 1})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}

	if got := do(`{"status":"done","today":"2026-06-02","expected_due_date":""}`); got != http.StatusOK {
		t.Fatalf("valid status: got %d, want 200", got)
	}
	if fs.today.Format("2006-01-02") != "2026-06-02" || fs.expected == nil || *fs.expected != "" {
		t.Fatalf("got today=%v expected=%v", fs.today, fs.expected)
	}
	if got := do(`{"status":"done","today":"tomorrow"}`); got != http.StatusBadRequest {
		t.Fatalf("bad today: got %d, want 400", got)
	}
	if got := do(`{"status":"done","expected_due_date":"tomorrow"}`); got != http.StatusBadRequest {
		t.Fatalf("bad expected due date: got %d, want 400", got)
	}
	fs.err = store.ErrDueDateMismatch
	if got := do(`{"status":"done","expected_due_date":"2026-06-02"}`); got != http.StatusConflict {
		t.Fatalf("stale due date: got %d, want 409", got)
	}
}
