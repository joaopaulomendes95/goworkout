package api

import (
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/joaopaulomendes95/goworkout/internal/store"
	"github.com/joaopaulomendes95/goworkout/internal/tokens"
)

type fakeUserStore struct {
	user      *store.User
	err       error
	updateErr error
}

func (f fakeUserStore) CreateUser(*store.User) error                          { return f.err }
func (f fakeUserStore) GetUserByUsername(string) (*store.User, error)         { return f.user, f.err }
func (f fakeUserStore) GetUserToken(scope, token string) (*store.User, error) { return f.user, f.err }
func (f fakeUserStore) UpdateUser(*store.User) error                          { return f.updateErr }

type fakeTokenStore struct {
	err     error
	deleted bool
}

func (f *fakeTokenStore) Insert(*tokens.Token) error { return f.err }

func (f *fakeTokenStore) CreateNewToken(userID int, ttl time.Duration, scope string) (*tokens.Token, error) {
	if f.err != nil {
		return nil, f.err
	}
	return tokens.GenerateToken(userID, ttl, scope)
}

func (f *fakeTokenStore) DeleteAllTokensForUser(int, string) error {
	f.deleted = true
	return f.err
}

func testUser(t *testing.T) *store.User {
	t.Helper()
	user := &store.User{ID: 1, Username: "joao", Email: "joao@example.com"}
	if err := user.PasswordHash.Set("password123"); err != nil {
		t.Fatal(err)
	}
	return user
}

func TestCreateToken(t *testing.T) {
	const rightPassword = `{"username":"joao","password":"password123"}`
	const wrongPassword = `{"username":"joao","password":"nope"}`

	tests := []struct {
		name       string
		user       *store.User
		tokenErr   error
		body       string
		wantStatus int
	}{
		{"unknown user", nil, nil, rightPassword, http.StatusUnauthorized},
		{"wrong password", testUser(t), nil, wrongPassword, http.StatusUnauthorized},
		{"right password", testUser(t), nil, rightPassword, http.StatusCreated},
		{"token could not be saved", testUser(t), errors.New("db down"), rightPassword, http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tokenStore := &fakeTokenStore{err: tc.tokenErr}
			h := NewTokenAPI(tokenStore, fakeUserStore{user: tc.user}, log.New(io.Discard, "", 0))

			req := httptest.NewRequest(http.MethodPost, "/tokens/authentication", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			h.HandleCreateToken(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("got status %d, want %d (body %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
			// A failed save must never look like a successful login.
			if tc.wantStatus == http.StatusInternalServerError && strings.Contains(rec.Body.String(), "auth_token") {
				t.Fatalf("failed token save returned a token: %s", rec.Body.String())
			}
		})
	}
}
