package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/joaopaulomendes95/goworkout/internal/store"
)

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
