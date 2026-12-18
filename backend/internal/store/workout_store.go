package store

import "database/sql"

type Workout struct {
	ID              int            `json:"id"`
	UserID          int            `json:"user_id"`
	Title           string         `json:"title"`
	Description     string         `json:"description"`
	DurationMinutes int            `json:"duration_minutes"`
	CaloriesBurned  int            `json:"calories_burned"`
	Entries         []WorkoutEntry `json:"entries"`
}

type WorkoutEntry struct {
	ID              int      `json:"id"`
	ExerciseName    string   `json:"exercise_name"`
	Sets            int      `json:"sets"`
	Reps            *int     `json:"reps"`
	DurationSeconds *int     `json:"duration_seconds"`
	Weight          *float64 `json:"weight"`
	Notes           string   `json:"notes"`
	OrderIndex      int      `json:"order_index"`
}

type PostgresWorkoutStore struct {
	db *sql.DB
}

func NewPostgresWorkoutStore(db *sql.DB) *PostgresWorkoutStore {
	return &PostgresWorkoutStore{
		db: db,
	}
}

// Every method takes the caller's user ID: a workout is only ever visible to its owner.
type WorkoutStore interface {
	CreateWorkout(*Workout) (*Workout, error)
	GetWorkoutByID(id, userID int) (*Workout, error)
	UpdateWorkout(*Workout) error
	DeleteWorkout(id, userID int) error
	GetWorkoutsForUser(userID, limit, offset int) ([]Workout, error)
}

func (s *PostgresWorkoutStore) CreateWorkout(workout *Workout) (*Workout, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	query := `
	INSERT INTO workouts (user_id, title, description, duration_minutes, calories_burned)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id
	`

	err = tx.QueryRow(
		query,
		workout.UserID,
		workout.Title,
		workout.Description,
		workout.DurationMinutes,
		workout.CaloriesBurned,
	).Scan(
		&workout.ID,
	)
	if err != nil {
		return nil, err
	}

	for i := range workout.Entries {
		entry := &workout.Entries[i]

		query = `
		INSERT INTO workout_entries (workout_id, exercise_name, sets, reps, duration_seconds, weight, notes, order_index)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
		`

		err = tx.QueryRow(
			query,
			workout.ID,
			entry.ExerciseName,
			entry.Sets,
			entry.Reps,
			entry.DurationSeconds,
			entry.Weight,
			entry.Notes,
			entry.OrderIndex,
		).Scan(
			&entry.ID,
		)
		if err != nil {
			return nil, err
		}
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return workout, nil
}

func (pg *PostgresWorkoutStore) GetWorkoutByID(id, userID int) (*Workout, error) {
	workout := &Workout{}
	var description sql.NullString

	query := `
	SELECT id, user_id, title, description, duration_minutes, calories_burned
	FROM workouts
	WHERE id = $1 AND user_id = $2
	`

	err := pg.db.QueryRow(query, id, userID).Scan(
		&workout.ID,
		&workout.UserID,
		&workout.Title,
		&description,
		&workout.DurationMinutes,
		&workout.CaloriesBurned,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	workout.Description = description.String

	entryQuery := `
	SELECT workout_id, id, exercise_name, sets, reps, duration_seconds, weight, notes, order_index
	FROM workout_entries
	WHERE workout_id = $1
	ORDER BY order_index
	`

	rows, err := pg.db.Query(entryQuery, workout.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries, err := scanEntries(rows)
	if err != nil {
		return nil, err
	}

	workout.Entries = entries[workout.ID]

	return workout, nil
}

func (pg *PostgresWorkoutStore) UpdateWorkout(workout *Workout) error {
	tx, err := pg.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
	UPDATE workouts
	SET title = $1, description = $2, duration_minutes = $3, calories_burned = $4,
		updated_at = CURRENT_TIMESTAMP
	WHERE id = $5 AND user_id = $6
	`

	result, err := tx.Exec(query, workout.Title, workout.Description, workout.DurationMinutes, workout.CaloriesBurned, workout.ID, workout.UserID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	_, err = tx.Exec("DELETE FROM workout_entries WHERE workout_id = $1", workout.ID)
	if err != nil {
		return err
	}

	for _, entry := range workout.Entries {
		query = `
		INSERT INTO workout_entries (workout_id, exercise_name, sets, reps, duration_seconds, weight, notes, order_index)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`

		_, err = tx.Exec(query,
			workout.ID,
			entry.ExerciseName,
			entry.Sets,
			entry.Reps,
			entry.DurationSeconds,
			entry.Weight,
			entry.Notes,
			entry.OrderIndex,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (pg *PostgresWorkoutStore) DeleteWorkout(id, userID int) error {
	query := `
	DELETE FROM workouts
	WHERE id = $1 AND user_id = $2
	`

	result, err := pg.db.Exec(query, id, userID)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// GetWorkoutsForUser returns the user's newest `limit` workouts with their entries.
// One query: the subquery picks the page, the join brings its entries, so the read is
// consistent and does not open one query per workout.
func (pg *PostgresWorkoutStore) GetWorkoutsForUser(userID, limit, offset int) ([]Workout, error) {
	query := `
	SELECT w.id, w.user_id, w.title, w.description, w.duration_minutes, w.calories_burned,
	       e.id, e.exercise_name, e.sets, e.reps, e.duration_seconds, e.weight, e.notes, e.order_index
	FROM (
		SELECT id, user_id, title, description, duration_minutes, calories_burned
		FROM workouts
		WHERE user_id = $1
		ORDER BY id DESC
		LIMIT $2 OFFSET $3
	) w
	LEFT JOIN workout_entries e ON e.workout_id = w.id
	ORDER BY w.id DESC, e.order_index
	`

	rows, err := pg.db.Query(query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var workouts []Workout
	index := make(map[int]int, limit)

	for rows.Next() {
		var w Workout
		var description, exerciseName, notes sql.NullString
		var entryID, sets, reps, durationSeconds, orderIndex sql.NullInt64
		var weight sql.NullFloat64

		err := rows.Scan(
			&w.ID,
			&w.UserID,
			&w.Title,
			&description,
			&w.DurationMinutes,
			&w.CaloriesBurned,
			&entryID,
			&exerciseName,
			&sets,
			&reps,
			&durationSeconds,
			&weight,
			&notes,
			&orderIndex,
		)
		if err != nil {
			return nil, err
		}

		i, seen := index[w.ID]
		if !seen {
			w.Description = description.String
			workouts = append(workouts, w)
			i = len(workouts) - 1
			index[w.ID] = i
		}

		// A workout with no entries produces one row with all entry columns NULL.
		if !entryID.Valid {
			continue
		}

		entry := WorkoutEntry{
			ID:           int(entryID.Int64),
			ExerciseName: exerciseName.String,
			Sets:         int(sets.Int64),
			Notes:        notes.String,
			OrderIndex:   int(orderIndex.Int64),
		}
		if reps.Valid {
			v := int(reps.Int64)
			entry.Reps = &v
		}
		if durationSeconds.Valid {
			v := int(durationSeconds.Int64)
			entry.DurationSeconds = &v
		}
		if weight.Valid {
			v := weight.Float64
			entry.Weight = &v
		}
		workouts[i].Entries = append(workouts[i].Entries, entry)
	}

	return workouts, rows.Err()
}

// scanEntries reads rows selected as:
// workout_id, id, exercise_name, sets, reps, duration_seconds, weight, notes, order_index
func scanEntries(rows *sql.Rows) (map[int][]WorkoutEntry, error) {
	byWorkout := make(map[int][]WorkoutEntry)
	for rows.Next() {
		var workoutID int
		var entry WorkoutEntry
		var notes sql.NullString
		err := rows.Scan(
			&workoutID,
			&entry.ID,
			&entry.ExerciseName,
			&entry.Sets,
			&entry.Reps,
			&entry.DurationSeconds,
			&entry.Weight,
			&notes,
			&entry.OrderIndex,
		)
		if err != nil {
			return nil, err
		}
		entry.Notes = notes.String
		byWorkout[workoutID] = append(byWorkout[workoutID], entry)
	}

	return byWorkout, rows.Err()
}
