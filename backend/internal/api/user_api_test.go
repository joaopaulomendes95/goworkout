package api

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/httprate"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/joaopaulomendes95/goworkout/internal/middleware"
)

func TestValidateRegisterRequest(t *testing.T) {
	tests := []struct {
		name    string
		req     registerUserRequest
		wantErr bool
	}{
		{"valid", registerUserRequest{Username: "joao", Email: "joao@example.com", Password: "password123"}, false},
		{"short username", registerUserRequest{Username: "jo", Email: "joao@example.com", Password: "password123"}, true},
		{"long username", registerUserRequest{Username: "aaaaaaaaaaaaaaaaaaaaa", Email: "joao@example.com", Password: "password123"}, true},
		{"non-ascii username counts characters", registerUserRequest{Username: "joãozinho", Email: "joao@example.com", Password: "password123"}, false},
		{"bad email", registerUserRequest{Username: "joao", Email: "not-an-email", Password: "password123"}, true},
		{"short password", registerUserRequest{Username: "joao", Email: "joao@example.com", Password: "short"}, true},
		{"long password", registerUserRequest{Username: "joao", Email: "joao@example.com", Password: strings.Repeat("a", 73)}, true},
		{"short multibyte password counts characters", registerUserRequest{Username: "joao", Email: "joao@example.com", Password: "ééééééé"}, true},
		{"long multibyte password counts bytes", registerUserRequest{Username: "joao", Email: "joao@example.com", Password: strings.Repeat("é", 37)}, true},
		{"whitespace username", registerUserRequest{Username: "   ", Email: "joao@example.com", Password: "password123"}, true},
	}

	h := NewUserAPI(nil, nil)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := h.ValidateRegisterRequest(&tc.req)
			if (err != nil) != tc.wantErr {
				t.Fatalf("got error %v, want error %v", err, tc.wantErr)
			}
		})
	}
}

func TestRegisterValidationTrimsIdentity(t *testing.T) {
	h := NewUserAPI(nil, nil)
	req := &registerUserRequest{
		Username: "  joao  ",
		Email:    "  joao@example.com  ",
		Password: "password123",
	}
	if err := h.ValidateRegisterRequest(req); err != nil {
		t.Fatal(err)
	}
	if req.Username != "joao" || req.Email != "joao@example.com" {
		t.Fatalf("got username %q email %q, want trimmed values", req.Username, req.Email)
	}
}

func TestUpdateCurrentUser(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		updateErr  error
		wantStatus int
		wantBio    string
	}{
		{"valid", `{"username":"joana","email":"joana@example.com","bio":"hi"}`, nil, http.StatusOK, "hi"},
		{"trims identity", `{"username":"  joana  ","email":"  joana@example.com  ","bio":"hi"}`, nil, http.StatusOK, "hi"},
		{"bad username", `{"username":"jo"}`, nil, http.StatusBadRequest, ""},
		{"bad email", `{"email":"nope"}`, nil, http.StatusBadRequest, ""},
		{"taken username", `{"username":"joana"}`, &pgconn.PgError{Code: "23505"}, http.StatusConflict, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			saved := testUser(t)
			originalBio := saved.Bio
			h := NewUserAPI(fakeUserStore{user: saved, updateErr: tc.updateErr}, log.New(io.Discard, "", 0))

			req := httptest.NewRequest(http.MethodPut, "/users/me", strings.NewReader(tc.body))
			req = middleware.SetUser(req, saved)
			rec := httptest.NewRecorder()
			h.HandleUpdateCurrentUser(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("got status %d, want %d (body %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if tc.wantStatus == http.StatusOK && saved.Bio != tc.wantBio {
				t.Fatalf("bio is %q, want %q", saved.Bio, tc.wantBio)
			}
			if tc.wantStatus == http.StatusOK && (saved.Username != "joana" || saved.Email != "joana@example.com") {
				t.Fatalf("identity is %q / %q, want trimmed values", saved.Username, saved.Email)
			}
			if tc.wantStatus != http.StatusOK && saved.Bio != originalBio {
				t.Fatal("a rejected update changed the user anyway")
			}
		})
	}
}

func TestRegisterUserHandler(t *testing.T) {
	logger := log.New(io.Discard, "", 0)

	tests := []struct {
		name       string
		body       string
		storeErr   error
		wantStatus int
	}{
		{"success", `{"username":"joao","email":"joao@example.com","password":"password123"}`, nil, http.StatusCreated},
		{"bad json", `{`, nil, http.StatusBadRequest},
		{"long password", `{"username":"joao","email":"joao@example.com","password":"` + strings.Repeat("a", 73) + `"}`, nil, http.StatusBadRequest},
		{"taken account", `{"username":"joao","email":"joao@example.com","password":"password123"}`, &pgconn.PgError{Code: "23505"}, http.StatusConflict},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := NewUserAPI(fakeUserStore{err: tc.storeErr}, logger)
			req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			h.HandleRegisterUser(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("got status %d, want %d (body %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestRegistrationIsRateLimitedPerAccount(t *testing.T) {
	h := NewUserAPI(fakeUserStore{}, log.New(io.Discard, "", 0))
	h.registerLimiter = httprate.NewRateLimiter(1, time.Minute)
	body := `{"username":"joao","email":"joao@example.com","password":"password123"}`

	post := func() int {
		req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
		rec := httptest.NewRecorder()
		h.HandleRegisterUser(rec, req)
		return rec.Code
	}

	if got := post(); got != http.StatusCreated {
		t.Fatalf("first attempt: got %d, want 201", got)
	}
	if got := post(); got != http.StatusTooManyRequests {
		t.Fatalf("second attempt: got %d, want 429", got)
	}
}
