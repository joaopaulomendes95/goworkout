package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/joaopaulomendes95/goworkout/internal/middleware"
	"github.com/joaopaulomendes95/goworkout/internal/store"
	"github.com/joaopaulomendes95/goworkout/internal/utils"
)

var hexColorRegex = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type nameColorRequest struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

func validateNameColor(req nameColorRequest, defaultColor string) (string, string, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return "", "", errors.New("name is required")
	}
	if utf8.RuneCountInString(name) > 100 {
		return "", "", errors.New("name must be at most 100 characters")
	}
	color := strings.TrimSpace(req.Color)
	if color == "" {
		color = defaultColor
	}
	if !hexColorRegex.MatchString(color) {
		return "", "", errors.New("color must be a hex color like #6366F1")
	}
	return name, color, nil
}

type ProjectAPI struct {
	projectStore store.ProjectStore
	logger       *log.Logger
}

func NewProjectAPI(projectStore store.ProjectStore, logger *log.Logger) *ProjectAPI {
	return &ProjectAPI{projectStore: projectStore, logger: logger}
}

func (h *ProjectAPI) HandleGetProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := h.projectStore.GetProjectsForUser(middleware.GetUser(r).ID)
	if err != nil {
		h.logger.Printf("ERROR: get projects: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}
	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"projects": projects})
}

func (h *ProjectAPI) HandleCreateProject(w http.ResponseWriter, r *http.Request) {
	var req nameColorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request payload"})
		return
	}
	name, color, err := validateNameColor(req, "#6366F1")
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
		return
	}
	project := &store.Project{UserID: middleware.GetUser(r).ID, Name: name, Color: color}
	if err := h.projectStore.CreateProject(project); err != nil {
		h.logger.Printf("ERROR: create project: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}
	utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"project": project})
}

func (h *ProjectAPI) HandleUpdateProject(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ReadIDParam(r)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid project ID"})
		return
	}
	var req nameColorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request payload"})
		return
	}
	name, color, err := validateNameColor(req, "#6366F1")
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
		return
	}
	project := &store.Project{ID: id, UserID: middleware.GetUser(r).ID, Name: name, Color: color}
	if err := h.projectStore.UpdateProject(project); errors.Is(err, sql.ErrNoRows) {
		utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "project not found"})
		return
	} else if err != nil {
		h.logger.Printf("ERROR: update project: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}
	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"project": project})
}

func (h *ProjectAPI) HandleDeleteProject(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ReadIDParam(r)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid project ID"})
		return
	}
	err = h.projectStore.DeleteProject(id, middleware.GetUser(r).ID)
	if errors.Is(err, sql.ErrNoRows) {
		utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "project not found"})
		return
	}
	if err != nil {
		h.logger.Printf("ERROR: delete project: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
