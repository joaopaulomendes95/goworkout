package store

import (
	"database/sql"
	"time"
)

type Project struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ProjectStore interface {
	GetProjectsForUser(userID int) ([]Project, error)
	CreateProject(*Project) error
	UpdateProject(*Project) error
	DeleteProject(id, userID int) error
}

type PostgresProjectStore struct {
	db *sql.DB
}

func NewPostgresProjectStore(db *sql.DB) *PostgresProjectStore {
	return &PostgresProjectStore{db: db}
}

func (s *PostgresProjectStore) GetProjectsForUser(userID int) ([]Project, error) {
	rows, err := s.db.Query(
		`SELECT id, user_id, name, color, created_at, updated_at FROM projects WHERE user_id = $1 ORDER BY name, id`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := []Project{}
	for rows.Next() {
		var project Project
		if err := rows.Scan(&project.ID, &project.UserID, &project.Name, &project.Color, &project.CreatedAt, &project.UpdatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}
	return projects, rows.Err()
}

func (s *PostgresProjectStore) CreateProject(project *Project) error {
	return s.db.QueryRow(
		`INSERT INTO projects (user_id, name, color)
		 VALUES ($1, $2, $3)
		 RETURNING id, created_at, updated_at`,
		project.UserID,
		project.Name,
		project.Color,
	).Scan(&project.ID, &project.CreatedAt, &project.UpdatedAt)
}

func (s *PostgresProjectStore) UpdateProject(project *Project) error {
	err := s.db.QueryRow(
		`UPDATE projects
		 SET name = $1, color = $2, updated_at = CURRENT_TIMESTAMP
		 WHERE id = $3 AND user_id = $4
		 RETURNING created_at, updated_at`,
		project.Name,
		project.Color,
		project.ID,
		project.UserID,
	).Scan(&project.CreatedAt, &project.UpdatedAt)
	if err == sql.ErrNoRows {
		return sql.ErrNoRows
	}
	return err
}

func (s *PostgresProjectStore) DeleteProject(id, userID int) error {
	result, err := s.db.Exec(`DELETE FROM projects WHERE id = $1 AND user_id = $2`, id, userID)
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
