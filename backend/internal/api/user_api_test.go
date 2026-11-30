package api

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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

func TestUpdateCurrentUser(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		updateErr  error
		wantStatus int
		wantBio    string
	}{
		{"valid", `{"username":"joana","email":"joana@example.com","bio":"hi"}`, nil, http.StatusOK, "hi"},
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
			if tc.wantStatus != http.StatusOK && saved.Bio != originalBio {
				t.Fatal("a rejected update changed the user anyway")
			}
		})
	}
}
