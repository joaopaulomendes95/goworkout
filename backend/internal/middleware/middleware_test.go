package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/joaopaulomendes95/goworkout/internal/store"
)

type fakeUserStore struct {
	user *store.User
	err  error
}

func (f fakeUserStore) CreateUser(*store.User) error                          { return nil }
func (f fakeUserStore) GetUserByUsername(string) (*store.User, error)         { return f.user, f.err }
func (f fakeUserStore) GetUserToken(scope, token string) (*store.User, error) { return f.user, f.err }
func (f fakeUserStore) UpdateUser(*store.User) error                          { return nil }

func TestRequireUser(t *testing.T) {
	um := &UserMiddleware{}
	handler := um.RequireUser(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name       string
		user       *store.User
		wantStatus int
	}{
		{"anonymous", store.AnonymousUser, http.StatusUnauthorized},
		{"logged in", &store.User{ID: 1, Username: "joao"}, http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := SetUser(httptest.NewRequest(http.MethodGet, "/workouts", nil), tc.user)
			rec := httptest.NewRecorder()
			handler(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("got status %d, want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestAuthenticate(t *testing.T) {
	owner := &store.User{ID: 1, Username: "joao"}

	tests := []struct {
		name       string
		header     string
		store      fakeUserStore
		wantStatus int
		wantNext   bool
	}{
		{"no header is anonymous", "", fakeUserStore{}, http.StatusOK, true},
		{"malformed header", "Token abc", fakeUserStore{}, http.StatusUnauthorized, false},
		{"invalid token", "Bearer bad", fakeUserStore{}, http.StatusUnauthorized, false},
		{"valid token", "Bearer good", fakeUserStore{user: owner}, http.StatusOK, true},
		{"database error is a server error", "Bearer good", fakeUserStore{err: errors.New("db down")}, http.StatusInternalServerError, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			um := &UserMiddleware{UserStore: tc.store}
			nextCalled := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
				w.WriteHeader(http.StatusOK)
			})
			handler := um.Authenticate(next)

			req := httptest.NewRequest(http.MethodGet, "/workouts", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("got status %d, want %d", rec.Code, tc.wantStatus)
			}
			if nextCalled != tc.wantNext {
				t.Fatalf("next called = %v, want %v", nextCalled, tc.wantNext)
			}
		})
	}
}
