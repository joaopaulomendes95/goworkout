package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidReference = errors.New("invalid project or label")
	ErrDueDateMismatch  = errors.New("task changed; reload and try again")
)

type Task struct {
	ID          int     `json:"id"`
	UserID      int     `json:"user_id"`
	ProjectID   *int    `json:"project_id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"due_date"`
	Recurrence  string  `json:"recurrence"`
	// RecurrenceDay keeps a monthly task's intended day of month across short months.
	RecurrenceDay *int       `json:"-"`
	CompletedAt   *time.Time `json:"completed_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	LabelIDs      []int      `json:"label_ids"`
}

type TaskStore interface {
	GetTasksForUser(userID, limit, offset int) ([]Task, error)
	GetTaskByID(id, userID int) (*Task, error)
	CreateTask(*Task) (*Task, error)
	UpdateTask(*Task) error
	DeleteTask(id, userID int) error
	SetTaskStatus(id, userID int, status string, today time.Time, expectedDueDate *string) (*Task, error)
}

type PostgresTaskStore struct {
	db *sql.DB
}

func NewPostgresTaskStore(db *sql.DB) *PostgresTaskStore {
	return &PostgresTaskStore{db: db}
}

const taskColumns = `
	id, user_id, project_id, title, description, status, priority,
	to_char(due_date, 'YYYY-MM-DD'), recurrence, recurrence_day, completed_at, created_at, updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner rowScanner) (*Task, error) {
	var task Task
	var projectID sql.NullInt64
	var dueDate sql.NullString
	var recurrenceDay sql.NullInt64
	var completedAt sql.NullTime
	err := scanner.Scan(
		&task.ID,
		&task.UserID,
		&projectID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.Priority,
		&dueDate,
		&task.Recurrence,
		&recurrenceDay,
		&completedAt,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if projectID.Valid {
		v := int(projectID.Int64)
		task.ProjectID = &v
	}
	if dueDate.Valid {
		v := dueDate.String
		task.DueDate = &v
	}
	if recurrenceDay.Valid {
		v := int(recurrenceDay.Int64)
		task.RecurrenceDay = &v
	}
	if completedAt.Valid {
		v := completedAt.Time
		task.CompletedAt = &v
	}
	task.LabelIDs = []int{}
	return &task, nil
}

func dateParam(value *string) any {
	if value == nil || *value == "" {
		return nil
	}
	parsed, err := time.Parse("2006-01-02", *value)
	if err != nil {
		return nil
	}
	return parsed
}

func recurrenceDayParam(recurrence string, dueDate *string) any {
	if recurrence != "monthly" || dueDate == nil || *dueDate == "" {
		return nil
	}
	parsed, err := time.Parse("2006-01-02", *dueDate)
	if err != nil {
		return nil
	}
	return parsed.Day()
}

func checkProject(tx *sql.Tx, projectID *int, userID int) error {
	if projectID == nil {
		return nil
	}
	var exists bool
	if err := tx.QueryRow(
		`SELECT EXISTS (SELECT 1 FROM projects WHERE id = $1 AND user_id = $2)`,
		*projectID,
		userID,
	).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrInvalidReference
	}
	return nil
}

func replaceLabels(tx *sql.Tx, taskID, userID int, labelIDs []int) error {
	if _, err := tx.Exec(`DELETE FROM task_labels WHERE task_id = $1`, taskID); err != nil {
		return err
	}
	for _, labelID := range labelIDs {
		result, err := tx.Exec(
			`INSERT INTO task_labels (task_id, label_id)
			 SELECT $1, id FROM labels WHERE id = $2 AND user_id = $3`,
			taskID,
			labelID,
			userID,
		)
		if err != nil {
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if rows == 0 {
			return ErrInvalidReference
		}
	}
	return nil
}

func (s *PostgresTaskStore) attachLabels(userID int, tasks []Task) error {
	if len(tasks) == 0 {
		return nil
	}
	byID := make(map[int]int, len(tasks))
	placeholders := make([]string, len(tasks))
	args := make([]any, 1, len(tasks)+1)
	args[0] = userID
	for i := range tasks {
		byID[tasks[i].ID] = i
		placeholders[i] = fmt.Sprintf("$%d", i+2)
		args = append(args, tasks[i].ID)
	}
	rows, err := s.db.Query(
		`SELECT tl.task_id, tl.label_id
		 FROM task_labels tl
		 JOIN tasks t ON t.id = tl.task_id
		 WHERE t.user_id = $1 AND tl.task_id IN (`+strings.Join(placeholders, ", ")+`)
		 ORDER BY tl.label_id`,
		args...,
	)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var taskID, labelID int
		if err := rows.Scan(&taskID, &labelID); err != nil {
			return err
		}
		if i, ok := byID[taskID]; ok {
			tasks[i].LabelIDs = append(tasks[i].LabelIDs, labelID)
		}
	}
	return rows.Err()
}

func (s *PostgresTaskStore) GetTasksForUser(userID, limit, offset int) ([]Task, error) {
	if limit <= 0 {
		limit = 500
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.db.Query(
		`SELECT `+taskColumns+`
		 FROM tasks
		 WHERE user_id = $1
		 ORDER BY
		   CASE status WHEN 'done' THEN 1 ELSE 0 END,
		   due_date ASC NULLS LAST,
		   CASE priority WHEN 'high' THEN 0 WHEN 'medium' THEN 1 ELSE 2 END,
		   created_at DESC,
		   id DESC
		 LIMIT $2 OFFSET $3`,
		userID,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}
	tasks := []Task{}
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		tasks = append(tasks, *task)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	if err := s.attachLabels(userID, tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *PostgresTaskStore) GetTaskByID(id, userID int) (*Task, error) {
	task, err := scanTask(s.db.QueryRow(
		`SELECT `+taskColumns+` FROM tasks WHERE id = $1 AND user_id = $2`,
		id,
		userID,
	))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(
		`SELECT tl.label_id
		 FROM task_labels tl
		 JOIN labels l ON l.id = tl.label_id
		 WHERE tl.task_id = $1 AND l.user_id = $2
		 ORDER BY tl.label_id`,
		id,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var labelID int
		if err := rows.Scan(&labelID); err != nil {
			return nil, err
		}
		task.LabelIDs = append(task.LabelIDs, labelID)
	}
	return task, rows.Err()
}

func (s *PostgresTaskStore) CreateTask(task *Task) (*Task, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := checkProject(tx, task.ProjectID, task.UserID); err != nil {
		return nil, err
	}

	var projectID any
	if task.ProjectID != nil {
		projectID = *task.ProjectID
	}
	err = tx.QueryRow(
		`INSERT INTO tasks (user_id, project_id, title, description, status, priority, due_date, recurrence, recurrence_day)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 RETURNING id, created_at, updated_at`,
		task.UserID,
		projectID,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		dateParam(task.DueDate),
		task.Recurrence,
		recurrenceDayParam(task.Recurrence, task.DueDate),
	).Scan(&task.ID, &task.CreatedAt, &task.UpdatedAt)
	if err != nil {
		return nil, err
	}

	if err := replaceLabels(tx, task.ID, task.UserID, task.LabelIDs); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *PostgresTaskStore) UpdateTask(task *Task) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := checkProject(tx, task.ProjectID, task.UserID); err != nil {
		return err
	}

	var projectID any
	if task.ProjectID != nil {
		projectID = *task.ProjectID
	}
	result, err := tx.Exec(
		`UPDATE tasks
		 SET title = $1, description = $2, priority = $3, due_date = $4,
		     recurrence = $5,
		     recurrence_day = CASE
		       WHEN recurrence = 'monthly' AND $5::varchar = 'monthly' AND due_date IS NOT DISTINCT FROM $4::date
		       THEN recurrence_day
		       ELSE $6
		     END,
		     project_id = $7, updated_at = CURRENT_TIMESTAMP
		 WHERE id = $8 AND user_id = $9`,
		task.Title,
		task.Description,
		task.Priority,
		dateParam(task.DueDate),
		task.Recurrence,
		recurrenceDayParam(task.Recurrence, task.DueDate),
		projectID,
		task.ID,
		task.UserID,
	)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	if err := replaceLabels(tx, task.ID, task.UserID, task.LabelIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PostgresTaskStore) DeleteTask(id, userID int) error {
	result, err := s.db.Exec(`DELETE FROM tasks WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func nextDueDate(current sql.NullString, recurrence string, recurrenceDay sql.NullInt64, now time.Time) (string, sql.NullInt64) {
	base := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if current.Valid {
		if parsed, err := time.Parse("2006-01-02", current.String); err == nil && !parsed.Before(base) {
			base = parsed
		}
	}
	switch recurrence {
	case "daily":
		base = base.AddDate(0, 0, 1)
	case "weekly":
		base = base.AddDate(0, 0, 7)
	case "monthly":
		next := time.Date(base.Year(), base.Month()+1, 1, 0, 0, 0, 0, time.UTC)
		lastDay := time.Date(next.Year(), next.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		day := base.Day()
		if recurrenceDay.Valid && recurrenceDay.Int64 >= 1 && recurrenceDay.Int64 <= 31 {
			day = int(recurrenceDay.Int64)
		}
		anchor := sql.NullInt64{Int64: int64(day), Valid: true}
		if day > lastDay {
			day = lastDay
		}
		base = time.Date(next.Year(), next.Month(), day, 0, 0, 0, 0, time.UTC)
		return base.Format("2006-01-02"), anchor
	}
	return base.Format("2006-01-02"), recurrenceDay
}

// SetTaskStatus updates a task status. Completing a recurring task advances its due date from
// today and keeps it open so there is always one next occurrence to do. expectedDueDate, when
// non-nil, rejects a stale completion whose due date changed in the meantime.
func (s *PostgresTaskStore) SetTaskStatus(id, userID int, status string, today time.Time, expectedDueDate *string) (*Task, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if today.IsZero() {
		today = time.Now().UTC()
	}

	var recurrence string
	var recurrenceDay sql.NullInt64
	var dueDate sql.NullString
	err = tx.QueryRow(
		`SELECT recurrence, recurrence_day, to_char(due_date, 'YYYY-MM-DD')
		 FROM tasks WHERE id = $1 AND user_id = $2 FOR UPDATE`,
		id,
		userID,
	).Scan(&recurrence, &recurrenceDay, &dueDate)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if expectedDueDate != nil {
		actual := ""
		if dueDate.Valid {
			actual = dueDate.String
		}
		if strings.TrimSpace(*expectedDueDate) != actual {
			return nil, ErrDueDateMismatch
		}
	}

	if status == "done" && recurrence != "none" {
		next, anchor := nextDueDate(dueDate, recurrence, recurrenceDay, today)
		var anchorParam any
		if anchor.Valid {
			anchorParam = int(anchor.Int64)
		}
		_, err = tx.Exec(
			`UPDATE tasks
			 SET due_date = $1, recurrence_day = $2, status = 'todo', completed_at = NULL, updated_at = CURRENT_TIMESTAMP
			 WHERE id = $3 AND user_id = $4`,
			dateParam(&next),
			anchorParam,
			id,
			userID,
		)
	} else {
		var completedAt any
		if status == "done" {
			completedAt = time.Now().UTC()
		}
		_, err = tx.Exec(
			`UPDATE tasks
			 SET status = $1, completed_at = $2, updated_at = CURRENT_TIMESTAMP
			 WHERE id = $3 AND user_id = $4`,
			status,
			completedAt,
			id,
			userID,
		)
	}
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetTaskByID(id, userID)
}
