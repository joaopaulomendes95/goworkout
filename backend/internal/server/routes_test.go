package server

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/joaopaulomendes95/goworkout/internal/api"
)

func testRoutesHandler() http.Handler {
	logger := log.New(io.Discard, "", 0)
	s := &Server{
		UserAPI:    api.NewUserAPI(nil, logger),
		TokenAPI:   api.NewTokenAPI(nil, nil, logger),
		TaskAPI:    api.NewTaskAPI(nil, logger),
		ProjectAPI: api.NewProjectAPI(nil, logger),
		LabelAPI:   api.NewLabelAPI(nil, logger),
	}
	return s.RegisterRoutes()
}

func TestGlobalAuthRateLimits(t *testing.T) {
	handler := testRoutesHandler()

	post := func(path string) int {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader("{"))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	for i := 0; i < 20; i++ {
		if got := post("/users"); got != http.StatusBadRequest {
			t.Fatalf("registration %d: got %d, want 400", i+1, got)
		}
	}
	if got := post("/users"); got != http.StatusTooManyRequests {
		t.Fatalf("registration 21: got %d, want 429", got)
	}

	for i := 0; i < 60; i++ {
		if got := post("/tokens/authentication"); got != http.StatusBadRequest {
			t.Fatalf("login %d: got %d, want 400", i+1, got)
		}
	}
	if got := post("/tokens/authentication"); got != http.StatusTooManyRequests {
		t.Fatalf("login 61: got %d, want 429", got)
	}
}

func TestAuthRateLimitsFollowClientIP(t *testing.T) {
	post := func(handler http.Handler, path, remote, clientIP string) int {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader("{"))
		req.RemoteAddr = remote
		if clientIP != "" {
			req.Header.Set("X-Tasknest-Client-IP", clientIP)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	// A trusted frontend proxy can give each browser address its own bucket.
	handler := testRoutesHandler()
	for i := 0; i < 20; i++ {
		if got := post(handler, "/users", "127.0.0.1:4000", "198.51.100.1"); got != http.StatusBadRequest {
			t.Fatalf("trusted proxy registration %d: got %d, want 400", i+1, got)
		}
	}
	if got := post(handler, "/users", "127.0.0.1:4000", "198.51.100.1"); got != http.StatusTooManyRequests {
		t.Fatalf("trusted proxy registration 21: got %d, want 429", got)
	}
	if got := post(handler, "/users", "127.0.0.1:4000", "198.51.100.2"); got != http.StatusBadRequest {
		t.Fatalf("other client behind proxy: got %d, want 400", got)
	}

	// An untrusted caller cannot rotate the header to escape its own bucket.
	direct := testRoutesHandler()
	for i := 0; i < 20; i++ {
		clientIP := "198.51.100.1"
		if i%2 == 0 {
			clientIP = "198.51.100.2"
		}
		if got := post(direct, "/users", "203.0.113.9:4000", clientIP); got != http.StatusBadRequest {
			t.Fatalf("direct registration %d: got %d, want 400", i+1, got)
		}
	}
	if got := post(direct, "/users", "203.0.113.9:4000", "198.51.100.3"); got != http.StatusTooManyRequests {
		t.Fatalf("direct registration 21: got %d, want 429", got)
	}
}
