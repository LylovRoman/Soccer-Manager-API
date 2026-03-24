package handlers

import (
	"encoding/json"
	"net/http"
	"soccer-manager/internal/db"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type PlayerHandler struct {
	queries db.Querier
}

func NewPlayerHandler(queries db.Querier) *PlayerHandler {
	return &PlayerHandler{queries: queries}
}

func (h *PlayerHandler) ListMine(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r.Context())
	team, err := h.queries.GetTeamByUserID(r.Context(), userID)
	if err != nil {
		http.Error(w, "team not found", http.StatusNotFound)
		return
	}

	players, err := h.queries.GetPlayersByTeamID(r.Context(), team.ID)
	if err != nil {
		http.Error(w, "failed to get players", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(players)
}

func (h *PlayerHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	player, err := h.queries.GetPlayerByID(r.Context(), id)
	if err != nil {
		http.Error(w, "player not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(player)
}

type UpdatePlayerRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Country   string `json:"country"`
}

func (h *PlayerHandler) UpdateMine(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r.Context())
	team, err := h.queries.GetTeamByUserID(r.Context(), userID)
	if err != nil {
		http.Error(w, "team not found", http.StatusNotFound)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var req UpdatePlayerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	updatedPlayer, err := h.queries.UpdatePlayerInfo(r.Context(), db.UpdatePlayerInfoParams{
		ID:        id,
		TeamID:    team.ID, // ensures player belongs to team
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Country:   req.Country,
	})
	if err != nil {
		http.Error(w, "failed to update player or unauthorized", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedPlayer)
}
