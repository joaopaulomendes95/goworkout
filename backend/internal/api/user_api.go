package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/httprate"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/joaopaulomendes95/goworkout/internal/middleware"
	"github.com/joaopaulomendes95/goworkout/internal/store"
	"github.com/joaopaulomendes95/goworkout/internal/utils"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

type registerUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Bio      string `json:"bio"`
}

type updateUserRequest struct {
	Username *string `json:"username"`
	Email    *string `json:"email"`
	Bio      *string `json:"bio"`
}

type UserAPI struct {
	userStore       store.UserStore
	logger          *log.Logger
	registerLimiter *httprate.RateLimiter
}

func NewUserAPI(userStore store.UserStore, logger *log.Logger) *UserAPI {
	return &UserAPI{
		userStore:       userStore,
		logger:          logger,
		registerLimiter: httprate.NewRateLimiter(5, time.Minute),
	}
}

func validateUsername(value string) (string, error) {
	username := strings.TrimSpace(value)
	if username == "" {
		return "", errors.New("username is required")
	}
	// Count characters, not bytes, so a non-ASCII name is not rejected for its byte length.
	if utf8.RuneCountInString(username) < 3 {
		return "", errors.New("username must be at least 3 characters long")
	}
	if utf8.RuneCountInString(username) > 20 {
		return "", errors.New("username must be at most 20 characters long")
	}
	return username, nil
}

func validateEmail(value string) (string, error) {
	email := strings.TrimSpace(value)
	if email == "" {
		return "", errors.New("email is required")
	}
	if len(email) < 5 {
		return "", errors.New("email must be at least 5 characters long")
	}
	if len(email) > 50 {
		return "", errors.New("email must be at most 50 characters long")
	}
	if !emailRegex.MatchString(email) {
		return "", errors.New("invalid email format")
	}
	return email, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (h *UserAPI) ValidateRegisterRequest(req *registerUserRequest) error {
	username, err := validateUsername(req.Username)
	if err != nil {
		return err
	}
	email, err := validateEmail(req.Email)
	if err != nil {
		return err
	}
	req.Username = username
	req.Email = email
	if req.Password == "" {
		return errors.New("password is required")
	}
	if utf8.RuneCountInString(req.Password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}
	if len(req.Password) > 72 {
		return errors.New("password must be at most 72 bytes long")
	}
	return nil
}

func (h *UserAPI) HandleRegisterUser(w http.ResponseWriter, r *http.Request) {
	var req registerUserRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.logger.Printf("ERROR: decoding register request: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request payload"})
		return
	}

	key := strings.ToLower(strings.TrimSpace(req.Username)) + "|" + strings.ToLower(strings.TrimSpace(req.Email))
	if h.registerLimiter.OnLimit(w, r, key) {
		utils.WriteJSON(w, http.StatusTooManyRequests, utils.Envelope{"error": "too many registration attempts; try again in a minute"})
		return
	}

	err = h.ValidateRegisterRequest(&req)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
		return
	}

	user := &store.User{
		Username: req.Username,
		Email:    req.Email,
		Bio:      req.Bio,
	}

	err = user.PasswordHash.Set(req.Password)
	if err != nil {
		h.logger.Printf("ERROR: hashing password: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}

	err = h.userStore.CreateUser(user)
	if err != nil {
		if isUniqueViolation(err) {
			utils.WriteJSON(w, http.StatusConflict, utils.Envelope{"error": "username or email already taken"})
			return
		}
		h.logger.Printf("ERROR: registering user: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}

	utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"user": user})
}

// HandleGetCurrentUser returns the user behind the request token.
func (h *UserAPI) HandleGetCurrentUser(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"user": middleware.GetUser(r)})
}

// HandleUpdateCurrentUser edits the profile of the user behind the request token.
func (h *UserAPI) HandleUpdateCurrentUser(w http.ResponseWriter, r *http.Request) {
	var req updateUserRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.logger.Printf("ERROR: decoding update request: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request payload"})
		return
	}

	user := middleware.GetUser(r)

	if req.Username != nil {
		username, err := validateUsername(*req.Username)
		if err != nil {
			utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
			return
		}
		user.Username = username
	}
	if req.Email != nil {
		email, err := validateEmail(*req.Email)
		if err != nil {
			utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
			return
		}
		user.Email = email
	}
	if req.Bio != nil {
		user.Bio = *req.Bio
	}

	err = h.userStore.UpdateUser(user)
	if err != nil {
		if isUniqueViolation(err) {
			utils.WriteJSON(w, http.StatusConflict, utils.Envelope{"error": "username or email already taken"})
			return
		}
		h.logger.Printf("ERROR: updating user: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}

	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"user": user})
}
