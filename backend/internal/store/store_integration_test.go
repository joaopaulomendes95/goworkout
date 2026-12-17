package store

import (
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/joaopaulomendes95/goworkout/internal/database"
	"github.com/joaopaulomendes95/goworkout/migrations"
)

// TestWorkoutOwnership needs a real Postgres. Run it with
// `make itest` (GOWORKOUT_TEST_DB=1) after `make dev`.
func TestWorkoutOwnership(t *testing.T) {
	if os.Getenv("GOWORKOUT_TEST_DB") == "" {
		t.Skip("set GOWORKOUT_TEST_DB=1 and start the database to run")
	}

	db := database.New().GetDB()
	if err := db.Ping(); err != nil {
		t.Fatalf("database not reachable: %v", err)
	}
	if err := database.MigrateFS(db, migrations.FS, "."); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	users := NewPostgresUserStore(db)
	workouts := NewPostgresWorkoutStore(db)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	newUser := func(name string) *User {
		user := &User{Username: name + suffix, Email: name + suffix + "@test.local"}
		if err := user.PasswordHash.Set("password123"); err != nil {
			t.Fatal(err)
		}
		if err := users.CreateUser(user); err != nil {
			t.Fatalf("create user: %v", err)
		}
		t.Cleanup(func() { db.Exec("DELETE FROM users WHERE id = $1", user.ID) })
		return user
	}

	owner := newUser("owner")
	other := newUser("other")

	reps := 10
	created, err := workouts.CreateWorkout(&Workout{
		UserID:          owner.ID,
		Title:           "legs",
		Description:     "squat day",
		DurationMinutes: 60,
		CaloriesBurned:  300,
		Entries: []WorkoutEntry{
			{ExerciseName: "Squat", Sets: 3, Reps: &reps, OrderIndex: 1},
		},
	})
	if err != nil {
		t.Fatalf("create workout: %v", err)
	}

	// Another user must not read the workout.
	got, err := workouts.GetWorkoutByID(created.ID, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatal("workout is readable by another user")
	}

	// The owner reads it with its entries and calories.
	got, err = workouts.GetWorkoutByID(created.ID, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("owner cannot read own workout")
	}
	if got.CaloriesBurned != 300 {
		t.Fatalf("calories came back as %d, want 300", got.CaloriesBurned)
	}
	if len(got.Entries) != 1 || got.Entries[0].ExerciseName != "Squat" {
		t.Fatalf("entries came back as %+v", got.Entries)
	}

	// The list has one workout with its entry.
	list, err := workouts.GetWorkoutsForUser(owner.ID, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || len(list[0].Entries) != 1 {
		t.Fatalf("list came back as %+v", list)
	}

	// A second workout, then a page of one: the newest wins and keeps its entry.
	second, err := workouts.CreateWorkout(&Workout{
		UserID:          owner.ID,
		Title:           "push",
		DurationMinutes: 30,
		Entries:         []WorkoutEntry{{ExerciseName: "Bench", Sets: 3, Reps: &reps, OrderIndex: 1}},
	})
	if err != nil {
		t.Fatalf("create second workout: %v", err)
	}
	page, err := workouts.GetWorkoutsForUser(owner.ID, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 1 || page[0].ID != second.ID || len(page[0].Entries) != 1 {
		t.Fatalf("page came back as %+v", page)
	}
	older, err := workouts.GetWorkoutsForUser(owner.ID, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(older) != 1 || older[0].ID != created.ID {
		t.Fatalf("offset page came back as %+v, want workout %d", older, created.ID)
	}

	// Updating a user writes the new values and bumps updated_at.
	owner.Bio = "updated bio"
	if err := users.UpdateUser(owner); err != nil {
		t.Fatalf("update user: %v", err)
	}
	reloaded, err := users.GetUserByUsername(owner.Username)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded == nil || reloaded.Bio != "updated bio" || !reloaded.UpdatedAt.After(owner.CreatedAt) {
		t.Fatalf("user did not keep the update: %+v", reloaded)
	}

	// Another user must not delete the workout.
	if err := workouts.DeleteWorkout(created.ID, other.ID); err != sql.ErrNoRows {
		t.Fatalf("delete by another user returned %v, want sql.ErrNoRows", err)
	}

	// The owner can.
	if err := workouts.DeleteWorkout(created.ID, owner.ID); err != nil {
		t.Fatalf("owner could not delete workout: %v", err)
	}
}
