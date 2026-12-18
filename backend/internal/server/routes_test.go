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

func TestGlobalAuthRateLimits(t *testing.T) {
	logger := log.New(io.Discard, "", 0)
	s := &Server{
		UserAPI:    api.NewUserAPI(nil, logger),
		TokenAPI:   api.NewTokenAPI(nil, nil, logger),
		TaskAPI:    api.NewTaskAPI(nil, logger),
		ProjectAPI: api.NewProjectAPI(nil, logger),
		LabelAPI:   api.NewLabelAPI(nil, logger),
	}
	handler := s.RegisterRoutes()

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
