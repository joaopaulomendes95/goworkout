package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/joaopaulomendes95/goworkout/internal/middleware"
	"github.com/joaopaulomendes95/goworkout/internal/store"
	"github.com/joaopaulomendes95/goworkout/internal/utils"
)

type LabelAPI struct {
	labelStore store.LabelStore
	logger     *log.Logger
}

func NewLabelAPI(labelStore store.LabelStore, logger *log.Logger) *LabelAPI {
	return &LabelAPI{labelStore: labelStore, logger: logger}
}

func (h *LabelAPI) HandleGetLabels(w http.ResponseWriter, r *http.Request) {
	labels, err := h.labelStore.GetLabelsForUser(middleware.GetUser(r).ID)
	if err != nil {
		h.logger.Printf("ERROR: get labels: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}
	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"labels": labels})
}

func (h *LabelAPI) HandleCreateLabel(w http.ResponseWriter, r *http.Request) {
	var req nameColorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request payload"})
		return
	}
	name, color, err := validateNameColor(req, "#10B981")
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
		return
	}
	label := &store.Label{UserID: middleware.GetUser(r).ID, Name: name, Color: color}
	if err := h.labelStore.CreateLabel(label); err != nil {
		h.logger.Printf("ERROR: create label: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}
	utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"label": label})
}

func (h *LabelAPI) HandleUpdateLabel(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ReadIDParam(r)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid label ID"})
		return
	}
	var req nameColorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request payload"})
		return
	}
	name, color, err := validateNameColor(req, "#10B981")
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
		return
	}
	label := &store.Label{ID: id, UserID: middleware.GetUser(r).ID, Name: name, Color: color}
	if err := h.labelStore.UpdateLabel(label); errors.Is(err, sql.ErrNoRows) {
		utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "label not found"})
		return
	} else if err != nil {
		h.logger.Printf("ERROR: update label: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}
	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"label": label})
}

func (h *LabelAPI) HandleDeleteLabel(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ReadIDParam(r)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid label ID"})
		return
	}
	err = h.labelStore.DeleteLabel(id, middleware.GetUser(r).ID)
	if errors.Is(err, sql.ErrNoRows) {
		utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "label not found"})
		return
	}
	if err != nil {
		h.logger.Printf("ERROR: delete label: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
