package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/httprate"
	"github.com/joaopaulomendes95/goworkout/internal/middleware"
	"github.com/joaopaulomendes95/goworkout/internal/store"
	"github.com/joaopaulomendes95/goworkout/internal/tokens"
	"github.com/joaopaulomendes95/goworkout/internal/utils"
	"golang.org/x/crypto/bcrypt"
)

// Compare against this for unknown usernames so they take roughly the same time as a
// wrong password for a real account.
var dummyPasswordHash = []byte("$2a$12$IQYREMD5N9nqMhaXi8PsoOfHAhzosQF41qf6FnJZeFeY09RCiMsie")

type TokenAPI struct {
	tokenStore   store.TokenStore
	userStore    store.UserStore
	logger       *log.Logger
	loginLimiter *httprate.RateLimiter
}

type createTokenRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewTokenAPI(tokenStore store.TokenStore, userStore store.UserStore, logger *log.Logger) *TokenAPI {
	return &TokenAPI{
		tokenStore:   tokenStore,
		userStore:    userStore,
		logger:       logger,
		loginLimiter: httprate.NewRateLimiter(20, time.Minute),
	}
}

func (h *TokenAPI) HandleCreateToken(w http.ResponseWriter, r *http.Request) {
	var req createTokenRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.logger.Printf("ERROR: createTokenRequest: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid request payload"})
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	if h.loginLimiter.OnLimit(w, r, strings.ToLower(req.Username)) {
		utils.WriteJSON(w, http.StatusTooManyRequests, utils.Envelope{"error": "too many login attempts; try again in a minute"})
		return
	}

	// lets get the user
	user, err := h.userStore.GetUserByUsername(req.Username)
	if err != nil {
		h.logger.Printf("ERROR: getUserByUsername: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}

	// An unknown username and a wrong password get the same answer and take similar time,
	// so the endpoint cannot be used to find out which usernames exist.
	if user == nil {
		_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(req.Password))
		utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "invalid credentials"})
		return
	}

	passwordsDoMatch, err := user.PasswordHash.Matches(req.Password)
	if err != nil {
		h.logger.Printf("ERROR: PasswordHash.Matches %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}

	if !passwordsDoMatch {
		utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "invalid credentials"})
		return
	}

	token, err := h.tokenStore.CreateNewToken(user.ID, 24*time.Hour, tokens.ScopeAuth)
	if err != nil {
		h.logger.Printf("ERROR: Creating Token %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}

	utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"auth_token": token})
}

// HandleDeleteTokens revokes every auth token of the current user (logout).
func (h *TokenAPI) HandleDeleteTokens(w http.ResponseWriter, r *http.Request) {
	currentUser := middleware.GetUser(r)

	err := h.tokenStore.DeleteAllTokensForUser(currentUser.ID, tokens.ScopeAuth)
	if err != nil {
		h.logger.Printf("ERROR: DeleteAllTokensForUser: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
