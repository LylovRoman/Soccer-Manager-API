package handlers

import (
	"encoding/json"
	"net/http"
	"soccer-manager/internal/db"
)

type TeamHandler struct {
	queries db.Querier
}

func NewTeamHandler(queries db.Querier) *TeamHandler {
	return &TeamHandler{queries: queries}
}

func (h *TeamHandler) GetMine(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r.Context())
	team, err := h.queries.GetTeamByUserID(r.Context(), userID)
	if err != nil {
		http.Error(w, "team not found", http.StatusNotFound)
		return
	}

	// Calculate total value
	players, err := h.queries.GetPlayersByTeamID(r.Context(), team.ID)
	if err != nil {
		http.Error(w, "failed to get players", http.StatusInternalServerError)
		return
	}

	var totalValue int64
	for _, p := range players {
		totalValue += p.MarketValue
	}

	resp := map[string]interface{}{
		"team":        team,
		"total_value": totalValue,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

type UpdateTeamRequest struct {
	Name    string `json:"name"`
	Country string `json:"country"`
}

func (h *TeamHandler) UpdateMine(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r.Context())
	team, err := h.queries.GetTeamByUserID(r.Context(), userID)
	if err != nil {
		http.Error(w, "team not found", http.StatusNotFound)
		return
	}

	var req UpdateTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	updatedTeam, err := h.queries.UpdateTeam(r.Context(), db.UpdateTeamParams{
		ID:      team.ID,
		Name:    req.Name,
		Country: req.Country,
	})
	if err != nil {
		http.Error(w, "failed to update team", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedTeam)
}
