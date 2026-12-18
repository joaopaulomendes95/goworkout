package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/joaopaulomendes95/goworkout/internal/middleware"
	"github.com/joaopaulomendes95/goworkout/internal/store"
)

type fakeWorkoutStore struct {
	workout *store.Workout
	err     error
}

func (f fakeWorkoutStore) CreateWorkout(w *store.Workout) (*store.Workout, error) {
	return w, f.err
}

// Mirrors the real store: a workout is only returned when the caller owns it.
func (f fakeWorkoutStore) GetWorkoutByID(id, userID int) (*store.Workout, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.workout == nil || f.workout.ID != id || f.workout.UserID != userID {
		return nil, nil
	}
	return f.workout, nil
}

func (f fakeWorkoutStore) UpdateWorkout(*store.Workout) error { return f.err }
func (f fakeWorkoutStore) DeleteWorkout(id, userID int) error { return f.err }
func (f fakeWorkoutStore) GetWorkoutsForUser(int, int, int) ([]store.Workout, error) {
	return nil, f.err
}

func TestWorkoutCaloriesUseTheDocumentedJSONName(t *testing.T) {
	var incoming store.Workout
	err := json.Unmarshal([]byte(`{"title":"run","calories_burned":300}`), &incoming)
	if err != nil {
		t.Fatal(err)
	}
	if incoming.CaloriesBurned != 300 {
		t.Fatalf("calories_burned was not decoded, got %d", incoming.CaloriesBurned)
	}

	out, err := json.Marshal(store.Workout{Title: "run", CaloriesBurned: 300})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"calories_burned":300`) {
		t.Fatalf("calories_burned missing from response: %s", out)
	}
}

func TestGetWorkoutByIDOnlyReturnsTheOwnersWorkout(t *testing.T) {
	owner := &store.User{ID: 42}
	other := &store.User{ID: 7}
	legs := &store.Workout{ID: 1, UserID: owner.ID, Title: "legs"}

	tests := []struct {
		name       string
		user       *store.User
		workout    *store.Workout
		wantStatus int
	}{
		{"owner", owner, legs, http.StatusOK},
		{"other user", other, legs, http.StatusNotFound},
		{"missing workout", owner, nil, http.StatusNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := NewWorkoutAPI(fakeWorkoutStore{workout: tc.workout}, log.New(io.Discard, "", 0))

			router := chi.NewRouter()
			router.Get("/workouts/{id}", h.HandleGetWorkoutByID)

			req := httptest.NewRequest(http.MethodGet, "/workouts/1", nil)
			req = middleware.SetUser(req, tc.user)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("got status %d, want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestWorkoutOffset(t *testing.T) {
	tests := []struct {
		query string
		want  int
	}{
		{"", 0},
		{"?offset=20", 20},
		{"?offset=0", 0},
		{"?offset=-3", 0},
		{"?offset=abc", 0},
	}

	for _, tc := range tests {
		req := httptest.NewRequest(http.MethodGet, "/workouts"+tc.query, nil)
		if got := workoutOffset(req); got != tc.want {
			t.Errorf("%q: got %d, want %d", tc.query, got, tc.want)
		}
	}
}

func TestWorkoutLimit(t *testing.T) {
	tests := []struct {
		query string
		want  int
	}{
		{"", defaultWorkoutLimit},
		{"?limit=5", 5},
		{"?limit=0", defaultWorkoutLimit},
		{"?limit=-3", defaultWorkoutLimit},
		{"?limit=abc", defaultWorkoutLimit},
		{"?limit=1000", maxWorkoutLimit},
	}

	for _, tc := range tests {
		req := httptest.NewRequest(http.MethodGet, "/workouts"+tc.query, nil)
		if got := workoutLimit(req); got != tc.want {
			t.Errorf("%q: got %d, want %d", tc.query, got, tc.want)
		}
	}
}

func TestValidateWorkout(t *testing.T) {
	reps := 10
	negative := -1
	tooHeavy := 1000.0

	tests := []struct {
		name    string
		workout store.Workout
		wantErr bool
	}{
		{"valid", store.Workout{Title: "legs", DurationMinutes: 60, CaloriesBurned: 300, Entries: []store.WorkoutEntry{{ExerciseName: "Squat", Sets: 3, Reps: &reps}}}, false},
		{"empty title", store.Workout{Title: "   "}, true},
		{"no entries", store.Workout{Title: "legs", DurationMinutes: 60}, true},
		{"duration overflow", store.Workout{Title: "legs", DurationMinutes: 2_147_483_648, Entries: []store.WorkoutEntry{{ExerciseName: "Squat", Sets: 1, Reps: &reps}}}, true},
		{"long title", store.Workout{Title: strings.Repeat("a", 256)}, true},
		{"multibyte title counts characters", store.Workout{Title: strings.Repeat("é", 255), DurationMinutes: 1, Entries: []store.WorkoutEntry{{ExerciseName: "Squat", Sets: 1, Reps: &reps}}}, false},
		{"long multibyte title", store.Workout{Title: strings.Repeat("é", 256), DurationMinutes: 1, Entries: []store.WorkoutEntry{{ExerciseName: "Squat", Sets: 1, Reps: &reps}}}, true},
		{"negative duration", store.Workout{Title: "legs", DurationMinutes: -1}, true},
		{"negative calories", store.Workout{Title: "legs", CaloriesBurned: -1}, true},
		{"no sets", store.Workout{Title: "legs", Entries: []store.WorkoutEntry{{ExerciseName: "Squat"}}}, true},
		{"heavy weight", store.Workout{Title: "legs", Entries: []store.WorkoutEntry{{ExerciseName: "Squat", Sets: 1, Weight: &tooHeavy}}}, true},
		{"negative reps", store.Workout{Title: "legs", Entries: []store.WorkoutEntry{{ExerciseName: "Squat", Sets: 1, Reps: &negative}}}, true},
		{"empty exercise", store.Workout{Title: "legs", Entries: []store.WorkoutEntry{{Sets: 1, Reps: &reps}}}, true},
		{"neither reps nor duration", store.Workout{Title: "legs", Entries: []store.WorkoutEntry{{ExerciseName: "Squat", Sets: 3}}}, true},
		{"both reps and duration", store.Workout{Title: "legs", Entries: []store.WorkoutEntry{{ExerciseName: "Squat", Sets: 3, Reps: &reps, DurationSeconds: &reps}}}, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateWorkout(&tc.workout)
			if (err != nil) != tc.wantErr {
				t.Fatalf("got error %v, want error %v", err, tc.wantErr)
			}
		})
	}
}

func TestCreateWorkoutRequiresEntries(t *testing.T) {
	h := NewWorkoutAPI(fakeWorkoutStore{}, log.New(io.Discard, "", 0))
	req := httptest.NewRequest(http.MethodPost, "/workouts", strings.NewReader(`{"title":"run","duration_minutes":10,"calories_burned":50}`))
	req = middleware.SetUser(req, &store.User{ID: 1})
	rec := httptest.NewRecorder()
	h.HandleCreateWorkout(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want 400 (body %s)", rec.Code, rec.Body.String())
	}
}

func TestDeleteWorkoutByID(t *testing.T) {
	tests := []struct {
		name       string
		storeErr   error
		wantStatus int
	}{
		{"deleted", nil, http.StatusNoContent},
		{"not found", sql.ErrNoRows, http.StatusNotFound},
		{"server error", errors.New("db down"), http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := NewWorkoutAPI(fakeWorkoutStore{err: tc.storeErr}, log.New(io.Discard, "", 0))
			router := chi.NewRouter()
			router.Delete("/workouts/{id}", h.HandleDeleteWorkoutByID)
			req := httptest.NewRequest(http.MethodDelete, "/workouts/1", nil)
			req = middleware.SetUser(req, &store.User{ID: 1})
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("got status %d, want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestUpdateWorkoutByID(t *testing.T) {
	reps := 10
	existing := &store.Workout{
		ID:              1,
		UserID:          1,
		Title:           "legs",
		DurationMinutes: 30,
		Entries: []store.WorkoutEntry{
			{ExerciseName: "Squat", Sets: 3, Reps: &reps, OrderIndex: 1},
		},
	}
	h := NewWorkoutAPI(fakeWorkoutStore{workout: existing}, log.New(io.Discard, "", 0))
	router := chi.NewRouter()
	router.Put("/workouts/{id}", h.HandleUpdateWorkoutByID)

	body := `{"title":"push","entries":[{"exercise_name":"Bench","sets":2,"reps":5,"order_index":1}]}`
	req := httptest.NewRequest(http.MethodPut, "/workouts/1", strings.NewReader(body))
	req = middleware.SetUser(req, &store.User{ID: 1})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if existing.Title != "push" || len(existing.Entries) != 1 || existing.Entries[0].ExerciseName != "Bench" {
		t.Fatalf("workout was not updated: %+v", existing)
	}
}
