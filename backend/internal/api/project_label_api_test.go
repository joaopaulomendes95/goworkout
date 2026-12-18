package api

import (
	"database/sql"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/joaopaulomendes95/goworkout/internal/middleware"
	"github.com/joaopaulomendes95/goworkout/internal/store"
)

type fakeProjectStore struct {
	project *store.Project
	err     error
}

func (f *fakeProjectStore) GetProjectsForUser(int) ([]store.Project, error) {
	if f.err != nil {
		return nil, f.err
	}
	return []store.Project{{ID: 1, Name: "Home"}}, nil
}
func (f *fakeProjectStore) CreateProject(p *store.Project) error {
	p.ID = 1
	f.project = p
	return f.err
}
func (f *fakeProjectStore) UpdateProject(p *store.Project) error { f.project = p; return f.err }
func (f *fakeProjectStore) DeleteProject(int, int) error         { return f.err }

type fakeLabelStore struct {
	label *store.Label
	err   error
}

func (f *fakeLabelStore) GetLabelsForUser(int) ([]store.Label, error) {
	if f.err != nil {
		return nil, f.err
	}
	return []store.Label{{ID: 1, Name: "Errands"}}, nil
}
func (f *fakeLabelStore) CreateLabel(l *store.Label) error { l.ID = 1; f.label = l; return f.err }
func (f *fakeLabelStore) UpdateLabel(l *store.Label) error { f.label = l; return f.err }
func (f *fakeLabelStore) DeleteLabel(int, int) error       { return f.err }

func TestValidateNameColor(t *testing.T) {
	tests := []struct {
		req     nameColorRequest
		wantErr bool
	}{
		{nameColorRequest{Name: " Home "}, false},
		{nameColorRequest{Name: ""}, true},
		{nameColorRequest{Name: strings.Repeat("a", 101)}, true},
		{nameColorRequest{Name: "Home", Color: "red"}, true},
		{nameColorRequest{Name: "Home", Color: "#6366F1"}, false},
	}
	for _, tc := range tests {
		name, color, err := validateNameColor(tc.req, "#6366F1")
		if (err != nil) != tc.wantErr {
			t.Fatalf("%+v: got error %v, want error %v", tc.req, err, tc.wantErr)
		}
		if err == nil && (name == "" || color == "") {
			t.Fatalf("missing values: %q %q", name, color)
		}
	}
}

func TestProjectAndLabelHandlers(t *testing.T) {
	logger := log.New(io.Discard, "", 0)
	projectHandler := NewProjectAPI(&fakeProjectStore{}, logger)
	labelHandler := NewLabelAPI(&fakeLabelStore{}, logger)

	post := func(h http.HandlerFunc, path, body string) int {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req = middleware.SetUser(req, &store.User{ID: 1})
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec.Code
	}
	if got := post(projectHandler.HandleCreateProject, "/projects", `{"name":"Home"}`); got != http.StatusCreated {
		t.Fatalf("create project: got %d, want 201", got)
	}
	if got := post(projectHandler.HandleCreateProject, "/projects", `{"name":""}`); got != http.StatusBadRequest {
		t.Fatalf("invalid project: got %d, want 400", got)
	}
	if got := post(labelHandler.HandleCreateLabel, "/labels", `{"name":"Errands","color":"#10B981"}`); got != http.StatusCreated {
		t.Fatalf("create label: got %d, want 201", got)
	}

	listRec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/projects", nil)
	req = middleware.SetUser(req, &store.User{ID: 1})
	projectHandler.HandleGetProjects(listRec, req)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list projects: got %d", listRec.Code)
	}

	router := chi.NewRouter()
	router.Delete("/projects/{id}", projectHandler.HandleDeleteProject)
	router.Delete("/labels/{id}", labelHandler.HandleDeleteLabel)
	delReq := httptest.NewRequest(http.MethodDelete, "/projects/1", nil)
	delReq = middleware.SetUser(delReq, &store.User{ID: 1})
	delRec := httptest.NewRecorder()
	router.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("delete project: got %d", delRec.Code)
	}
	missingStore := &fakeProjectStore{err: sql.ErrNoRows}
	missingHandler := NewProjectAPI(missingStore, logger)
	r2 := chi.NewRouter()
	r2.Delete("/projects/{id}", missingHandler.HandleDeleteProject)
	delRec = httptest.NewRecorder()
	r2.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusNotFound {
		t.Fatalf("missing project: got %d, want 404", delRec.Code)
	}
	errorStore := &fakeLabelStore{err: errors.New("db down")}
	errorHandler := NewLabelAPI(errorStore, logger)
	r3 := chi.NewRouter()
	r3.Delete("/labels/{id}", errorHandler.HandleDeleteLabel)
	labelReq := httptest.NewRequest(http.MethodDelete, "/labels/1", nil)
	labelReq = middleware.SetUser(labelReq, &store.User{ID: 1})
	rec3 := httptest.NewRecorder()
	r3.ServeHTTP(rec3, labelReq)
	if rec3.Code != http.StatusInternalServerError {
		t.Fatalf("label store error: got %d, want 500", rec3.Code)
	}
}
