package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/joaopaulomendes95/goworkout/internal/middleware"
	"github.com/joaopaulomendes95/goworkout/internal/store"
	"github.com/joaopaulomendes95/goworkout/internal/utils"
)

const (
	defaultTaskLimit = 500
	maxTaskLimit     = 1000
)

type taskRequest struct {
	ProjectID   *int    `json:"project_id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"due_date"`
	Recurrence  string  `json:"recurrence"`
	LabelIDs    []int   `json:"label_ids"`
}

type taskDetails struct {
	ProjectID   *int
	Title       string
	Description string
	Priority    string
	DueDate     *string
	Recurrence  string
	LabelIDs    []int
}

func validTaskPriority(value string) bool {
	return value == "low" || value == "medium" || value == "high"
}

func validTaskRecurrence(value string) bool {
	return value == "none" || value == "daily" || value == "weekly" || value == "monthly"
}

func validateTaskRequest(req taskRequest) (taskDetails, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return taskDetails{}, errors.New("title is required")
	}
	if utf8.RuneCountInString(title) > 255 {
		return taskDetails{}, errors.New("title must be at most 255 characters")
	}
	priority := strings.ToLower(strings.TrimSpace(req.Priority))
	if priority == "" {
		priority = "medium"
	}
	if !validTaskPriority(priority) {
		return taskDetails{}, errors.New("priority must be low, medium or high")
	}
	recurrence := strings.ToLower(strings.TrimSpace(req.Recurrence))
	if recurrence == "" {
		recurrence = "none"
	}
	if !validTaskRecurrence(recurrence) {
		return taskDetails{}, errors.New("recurrence must be none, daily, weekly or monthly")
	}
	var dueDate *string
	if req.DueDate != nil && strings.TrimSpace(*req.DueDate) != "" {
		value := strings.TrimSpace(*req.DueDate)
		if _, err := time.Parse("2006-01-02", value); err != nil {
			return taskDetails{}, errors.New("due date must use YYYY-MM-DD")
		}
		dueDate = &value
	}
	labelIDs := make([]int, 0, len(req.LabelIDs))
	seen := make(map[int]bool, len(req.LabelIDs))
	for _, labelID := range req.LabelIDs {
		if labelID <= 0 {
			return taskDetails{}, errors.New("invalid label")
		}
		if !seen[labelID] {
			seen[labelID] = true
			labelIDs = append(labelIDs, labelID)
		}
	}
	return taskDetails{
		ProjectID:   req.ProjectID,
		Title:       title,
		Description: strings.TrimSpace(req.Description),
		Priority:    priority,
		DueDate:     dueDate,
		Recurrence:  recurrence,
		LabelIDs:    labelIDs,
	}, nil
}

func taskLimitFromRequest(r *http.Request) int {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return defaultTaskLimit
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return defaultTaskLimit
	}
	if value > maxTaskLimit {
		return maxTaskLimit
	}
	return value
}

func taskOffsetFromRequest(r *http.Request) int {
	raw := r.URL.Query().Get("offset")
	if raw == "" {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return 0
	}
	return value
}

type TaskAPI struct {
	taskStore store.TaskStore
	logger    *log.Logger
}

func NewTaskAPI(taskStore store.TaskStore, logger *log.Logger) *TaskAPI {
	return &TaskAPI{taskStore: taskStore, logger: logger}
}

func writeTaskStoreError(w http.ResponseWriter, logger *log.Logger, err error, action string) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "task not found"})
	case errors.Is(err, store.ErrInvalidReference):
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "project or label not found"})
	case errors.Is(err, store.ErrDueDateMismatch):
		utils.WriteJSON(w, http.StatusConflict, utils.Envelope{"error": "task changed; reload and try again"})
	default:
		logger.Printf("ERROR: %s: %v", action, err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
	}
}

func (h *TaskAPI) HandleGetTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.taskStore.GetTasksForUser(
		middleware.GetUser(r).ID,
		taskLimitFromRequest(r),
		taskOffsetFromRequest(r),
	)
	if err != nil {
		h.logger.Printf("ERROR: get tasks: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}
	if tasks == nil {
		tasks = []store.Task{}
	}
	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"tasks": tasks})
}

func (h *TaskAPI) HandleGetTaskByID(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ReadIDParam(r)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid task ID"})
		return
	}
	task, err := h.taskStore.GetTaskByID(id, middleware.GetUser(r).ID)
	if err != nil {
		writeTaskStoreError(w, h.logger, err, "get task")
		return
	}
	if task == nil {
		utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "task not found"})
		return
	}
	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"task": task})
}

func (h *TaskAPI) HandleCreateTask(w http.ResponseWriter, r *http.Request) {
	var req taskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request payload"})
		return
	}
	details, err := validateTaskRequest(req)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
		return
	}
	task := &store.Task{
		UserID:      middleware.GetUser(r).ID,
		ProjectID:   details.ProjectID,
		Title:       details.Title,
		Description: details.Description,
		Status:      "todo",
		Priority:    details.Priority,
		DueDate:     details.DueDate,
		Recurrence:  details.Recurrence,
		LabelIDs:    details.LabelIDs,
	}
	created, err := h.taskStore.CreateTask(task)
	if err != nil {
		writeTaskStoreError(w, h.logger, err, "create task")
		return
	}
	utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"task": created})
}

func (h *TaskAPI) HandleUpdateTask(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ReadIDParam(r)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid task ID"})
		return
	}
	var req taskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request payload"})
		return
	}
	details, err := validateTaskRequest(req)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
		return
	}
	task := &store.Task{
		ID:          id,
		UserID:      middleware.GetUser(r).ID,
		ProjectID:   details.ProjectID,
		Title:       details.Title,
		Description: details.Description,
		Priority:    details.Priority,
		DueDate:     details.DueDate,
		Recurrence:  details.Recurrence,
		LabelIDs:    details.LabelIDs,
	}
	if err := h.taskStore.UpdateTask(task); err != nil {
		writeTaskStoreError(w, h.logger, err, "update task")
		return
	}
	updated, err := h.taskStore.GetTaskByID(id, task.UserID)
	if err != nil {
		writeTaskStoreError(w, h.logger, err, "reload task")
		return
	}
	if updated == nil {
		utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "task not found"})
		return
	}
	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"task": updated})
}

func (h *TaskAPI) HandleSetTaskStatus(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ReadIDParam(r)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid task ID"})
		return
	}
	var req struct {
		Status          string  `json:"status"`
		Today           string  `json:"today"`
		ExpectedDueDate *string `json:"expected_due_date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request payload"})
		return
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status != "todo" && status != "doing" && status != "done" {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "status must be todo, doing or done"})
		return
	}
	today := time.Now().UTC()
	if raw := strings.TrimSpace(req.Today); raw != "" {
		parsed, err := time.Parse("2006-01-02", raw)
		if err != nil {
			utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "today must use YYYY-MM-DD"})
			return
		}
		today = parsed
	}
	var expectedDueDate *string
	if req.ExpectedDueDate != nil {
		value := strings.TrimSpace(*req.ExpectedDueDate)
		if value != "" {
			if _, err := time.Parse("2006-01-02", value); err != nil {
				utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "expected_due_date must use YYYY-MM-DD"})
				return
			}
		}
		expectedDueDate = &value
	}
	task, err := h.taskStore.SetTaskStatus(id, middleware.GetUser(r).ID, status, today, expectedDueDate)
	if err != nil {
		writeTaskStoreError(w, h.logger, err, "set task status")
		return
	}
	if task == nil {
		utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "task not found"})
		return
	}
	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"task": task})
}

func (h *TaskAPI) HandleDeleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ReadIDParam(r)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid task ID"})
		return
	}
	if err := h.taskStore.DeleteTask(id, middleware.GetUser(r).ID); err != nil {
		writeTaskStoreError(w, h.logger, err, "delete task")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
