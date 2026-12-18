package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/joaopaulomendes95/goworkout/internal/middleware"
	"github.com/joaopaulomendes95/goworkout/internal/store"
	"github.com/joaopaulomendes95/goworkout/internal/utils"
)

const (
	defaultWorkoutLimit = 20
	// One extra row lets the frontend tell whether another page exists.
	maxWorkoutLimit  = 201
	maxWorkoutOffset = 2_147_483_647
)

// workoutLimit reads ?limit= from the request, clamped to something a page can render.
func workoutLimit(r *http.Request) int {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return defaultWorkoutLimit
	}

	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return defaultWorkoutLimit
	}
	if n > maxWorkoutLimit {
		return maxWorkoutLimit
	}
	return n
}

// workoutOffset reads ?offset= from the request, defaulting to the newest page.
func workoutOffset(r *http.Request) int {
	raw := r.URL.Query().Get("offset")
	if raw == "" {
		return 0
	}

	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0
	}
	if n > maxWorkoutOffset {
		return maxWorkoutOffset
	}
	return n
}

const maxPGInt = 2_147_483_647 // PostgreSQL INTEGER upper bound.

// validateWorkout rejects values the database would otherwise reject with a 500.
func validateWorkout(workout *store.Workout) error {
	if strings.TrimSpace(workout.Title) == "" {
		return errors.New("title is required")
	}
	if utf8.RuneCountInString(workout.Title) > 255 {
		return errors.New("title must be at most 255 characters")
	}
	if workout.DurationMinutes < 0 || workout.CaloriesBurned < 0 {
		return errors.New("duration and calories cannot be negative")
	}
	if workout.DurationMinutes > maxPGInt || workout.CaloriesBurned > maxPGInt {
		return errors.New("duration and calories are too large")
	}
	if len(workout.Entries) == 0 {
		return errors.New("at least one entry is required")
	}

	for _, entry := range workout.Entries {
		if strings.TrimSpace(entry.ExerciseName) == "" {
			return errors.New("each entry needs an exercise name")
		}
		if utf8.RuneCountInString(entry.ExerciseName) > 255 {
			return errors.New("exercise name must be at most 255 characters")
		}
		if entry.Sets < 1 || entry.Sets > maxPGInt {
			return errors.New("each entry needs between 1 and 2147483647 sets")
		}
		// Mirrors the valid_workout_entry constraint: exactly one of reps or duration.
		if (entry.Reps == nil) == (entry.DurationSeconds == nil) {
			return errors.New("each entry needs sets of reps or a duration, not both")
		}
		if entry.Reps != nil && (*entry.Reps < 0 || *entry.Reps > maxPGInt) {
			return errors.New("reps must be between 0 and 2147483647")
		}
		if entry.DurationSeconds != nil && (*entry.DurationSeconds < 0 || *entry.DurationSeconds > maxPGInt) {
			return errors.New("duration must be between 0 and 2147483647")
		}
		if entry.OrderIndex < 0 || entry.OrderIndex > maxPGInt {
			return errors.New("entry order index is out of range")
		}
		if entry.Weight != nil && (*entry.Weight < 0 || *entry.Weight > 999.99) {
			return errors.New("weight must be between 0 and 999.99")
		}
	}

	return nil
}

type WorkoutAPI struct {
	workoutStore store.WorkoutStore
	logger       *log.Logger
}

func NewWorkoutAPI(workoutStore store.WorkoutStore, logger *log.Logger) *WorkoutAPI {
	return &WorkoutAPI{
		workoutStore: workoutStore,
		logger:       logger,
	}
}

func (wh *WorkoutAPI) HandleGetUserWorkouts(w http.ResponseWriter, r *http.Request) {
	currentUser := middleware.GetUser(r) // Middleware should have set this
	if currentUser == nil || currentUser.IsAnonymous() {
		// This should ideally be caught by RequireUser middleware already,
		// but good for a sanity check.
		wh.logger.Println("WARN: [WorkoutAPI.HandleGetUserWorkouts] Attempt to get workouts without authenticated user.")
		utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "Authentication required"})
		return
	}

	wh.logger.Printf("INFO: [WorkoutAPI.HandleGetUserWorkouts] Fetching workouts for user ID: %d", currentUser.ID)

	workouts, err := wh.workoutStore.GetWorkoutsForUser(currentUser.ID, workoutLimit(r), workoutOffset(r))
	if err != nil {
		wh.logger.Printf("ERROR: [WorkoutAPI.HandleGetUserWorkouts] Failed to get workouts for user ID %d: %v", currentUser.ID, err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "Failed to retrieve workouts"})
		return
	}

	if workouts == nil { // Handle case where GetWorkoutsForUser might return nil slice for no workouts
		workouts = []store.Workout{} // Return empty array instead of null for JSON
	}

	wh.logger.Printf("INFO: [WorkoutAPI.HandleGetUserWorkouts] Successfully fetched %d workouts for user ID: %d", len(workouts), currentUser.ID)
	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"workouts": workouts})
}

func (wh *WorkoutAPI) HandleGetWorkoutByID(w http.ResponseWriter, r *http.Request) {
	workoutID, err := utils.ReadIDParam(r)
	if err != nil {
		wh.logger.Printf("ERROR: readIDParam: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid workout ID"})
		return
	}

	currentUser := middleware.GetUser(r)

	workout, err := wh.workoutStore.GetWorkoutByID(workoutID, currentUser.ID)
	if err != nil {
		wh.logger.Printf("ERROR: getWorkoutByID: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}

	if workout == nil {
		utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "workout not found"})
		return
	}

	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"workout": workout})
}

func (wh *WorkoutAPI) HandleCreateWorkout(w http.ResponseWriter, r *http.Request) {
	var workout store.Workout
	err := json.NewDecoder(r.Body).Decode(&workout)
	if err != nil {
		wh.logger.Printf("ERROR: decodingCreateWorkout: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request sent"})
		return
	}

	currentUser := middleware.GetUser(r)
	if currentUser == nil || currentUser.IsAnonymous() {
		utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "you must be logged in"})
		return
	}

	err = validateWorkout(&workout)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
		return
	}

	workout.UserID = currentUser.ID

	createdWorkout, err := wh.workoutStore.CreateWorkout(&workout)
	if err != nil {
		wh.logger.Printf("ERROR: creatingWorkout: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "failed to create workout"})
		return
	}

	utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"workout": createdWorkout})
}

func (wh *WorkoutAPI) HandleUpdateWorkoutByID(w http.ResponseWriter, r *http.Request) {
	workoutID, err := utils.ReadIDParam(r)
	if err != nil {
		wh.logger.Printf("ERROR: readIDParam: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid workout update ID"})
		return
	}

	currentUser := middleware.GetUser(r)
	if currentUser == nil || currentUser.IsAnonymous() {
		utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "you must be logged in"})
		return
	}

	existingWorkout, err := wh.workoutStore.GetWorkoutByID(workoutID, currentUser.ID)
	if err != nil {
		wh.logger.Printf("ERROR: getWorkoutByID: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}

	if existingWorkout == nil {
		utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "workout not found"})
		return
	}

	var updateWorkoutRequest struct {
		Title           *string              `json:"title"`
		Description     *string              `json:"description"`
		DurationMinutes *int                 `json:"duration_minutes"`
		CaloriesBurned  *int                 `json:"calories_burned"`
		Entries         []store.WorkoutEntry `json:"entries"`
	}

	err = json.NewDecoder(r.Body).Decode(&updateWorkoutRequest)
	if err != nil {
		wh.logger.Printf("ERROR: decondingUpdateRequest: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request payload"})
		return
	}

	if updateWorkoutRequest.Title != nil {
		existingWorkout.Title = *updateWorkoutRequest.Title
	}
	if updateWorkoutRequest.Description != nil {
		existingWorkout.Description = *updateWorkoutRequest.Description
	}
	if updateWorkoutRequest.DurationMinutes != nil {
		existingWorkout.DurationMinutes = *updateWorkoutRequest.DurationMinutes
	}
	if updateWorkoutRequest.CaloriesBurned != nil {
		existingWorkout.CaloriesBurned = *updateWorkoutRequest.CaloriesBurned
	}
	if updateWorkoutRequest.Entries != nil {
		existingWorkout.Entries = updateWorkoutRequest.Entries
	}

	err = validateWorkout(existingWorkout)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
		return
	}

	err = wh.workoutStore.UpdateWorkout(existingWorkout)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "workout not found"})
			return
		}
		wh.logger.Printf("ERROR: updatingWorkout: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}

	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"workout": existingWorkout})
}

func (wh *WorkoutAPI) HandleDeleteWorkoutByID(w http.ResponseWriter, r *http.Request) {
	workoutID, err := utils.ReadIDParam(r)
	if err != nil {
		wh.logger.Printf("ERROR: readIDParam: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid workout delete ID"})
		return
	}

	currentUser := middleware.GetUser(r)
	if currentUser == nil || currentUser.IsAnonymous() {
		utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "you must be logged in"})
		return
	}

	err = wh.workoutStore.DeleteWorkout(workoutID, currentUser.ID)
	if errors.Is(err, sql.ErrNoRows) {
		utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "workout not found"})
		return
	}

	if err != nil {
		wh.logger.Printf("ERROR: deletingWorkout: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
