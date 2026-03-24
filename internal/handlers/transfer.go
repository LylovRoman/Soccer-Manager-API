package handlers

import (
	"encoding/json"
	"net/http"
	"soccer-manager/internal/db"
	"soccer-manager/internal/services"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type TransferHandler struct {
	transferService *services.TransferService
	queries         db.Querier
}

func NewTransferHandler(ts *services.TransferService, queries db.Querier) *TransferHandler {
	return &TransferHandler{transferService: ts, queries: queries}
}

func (h *TransferHandler) ListActive(w http.ResponseWriter, r *http.Request) {
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	limit := 20
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
		limit = l
	}

	offset := (page - 1) * limit
	transfers, err := h.transferService.ListActiveTransfers(r.Context(), int32(limit), int32(offset))
	if err != nil {
		http.Error(w, "failed to list transfers", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transfers)
}

type CreateTransferReq struct {
	PlayerID    int64 `json:"player_id"`
	AskingPrice int64 `json:"asking_price"`
}

func (h *TransferHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r.Context())
	team, err := h.queries.GetTeamByUserID(r.Context(), userID)
	if err != nil {
		http.Error(w, "team not found", http.StatusNotFound)
		return
	}

	var req CreateTransferReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	transfer, err := h.transferService.CreateTransfer(r.Context(), team.ID, req.PlayerID, req.AskingPrice)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transfer)
}

func (h *TransferHandler) Buy(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r.Context())
	team, err := h.queries.GetTeamByUserID(r.Context(), userID)
	if err != nil {
		http.Error(w, "team not found", http.StatusNotFound)
		return
	}

	idStr := chi.URLParam(r, "id")
	transferID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid transfer id", http.StatusBadRequest)
		return
	}

	err = h.transferService.BuyPlayer(r.Context(), transferID, team.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "purchase successful"})
}

func (h *TransferHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r.Context())
	team, err := h.queries.GetTeamByUserID(r.Context(), userID)
	if err != nil {
		http.Error(w, "team not found", http.StatusNotFound)
		return
	}

	idStr := chi.URLParam(r, "id")
	transferID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid transfer id", http.StatusBadRequest)
		return
	}

	err = h.transferService.CancelTransfer(r.Context(), transferID, team.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "transfer cancelled"})
}

