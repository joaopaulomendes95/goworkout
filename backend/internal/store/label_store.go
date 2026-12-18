package store

import (
	"database/sql"
	"time"
)

type Label struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LabelStore interface {
	GetLabelsForUser(userID int) ([]Label, error)
	CreateLabel(*Label) error
	UpdateLabel(*Label) error
	DeleteLabel(id, userID int) error
}

type PostgresLabelStore struct {
	db *sql.DB
}

func NewPostgresLabelStore(db *sql.DB) *PostgresLabelStore {
	return &PostgresLabelStore{db: db}
}

func (s *PostgresLabelStore) GetLabelsForUser(userID int) ([]Label, error) {
	rows, err := s.db.Query(
		`SELECT id, user_id, name, color, created_at, updated_at FROM labels WHERE user_id = $1 ORDER BY name, id`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	labels := []Label{}
	for rows.Next() {
		var label Label
		if err := rows.Scan(&label.ID, &label.UserID, &label.Name, &label.Color, &label.CreatedAt, &label.UpdatedAt); err != nil {
			return nil, err
		}
		labels = append(labels, label)
	}
	return labels, rows.Err()
}

func (s *PostgresLabelStore) CreateLabel(label *Label) error {
	return s.db.QueryRow(
		`INSERT INTO labels (user_id, name, color)
		 VALUES ($1, $2, $3)
		 RETURNING id, created_at, updated_at`,
		label.UserID,
		label.Name,
		label.Color,
	).Scan(&label.ID, &label.CreatedAt, &label.UpdatedAt)
}

func (s *PostgresLabelStore) UpdateLabel(label *Label) error {
	err := s.db.QueryRow(
		`UPDATE labels
		 SET name = $1, color = $2, updated_at = CURRENT_TIMESTAMP
		 WHERE id = $3 AND user_id = $4
		 RETURNING created_at, updated_at`,
		label.Name,
		label.Color,
		label.ID,
		label.UserID,
	).Scan(&label.CreatedAt, &label.UpdatedAt)
	if err == sql.ErrNoRows {
		return sql.ErrNoRows
	}
	return err
}

func (s *PostgresLabelStore) DeleteLabel(id, userID int) error {
	result, err := s.db.Exec(`DELETE FROM labels WHERE id = $1 AND user_id = $2`, id, userID)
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
