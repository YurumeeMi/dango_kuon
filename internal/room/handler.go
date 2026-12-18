package room

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	Manager *Manager
}

type CreateRoomRequest struct {
	PlayerID string `json:"player_id"`
	Username string `json:"username"`
}

func (h *Handler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var req CreateRoomRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	player := Player{
		ID:       req.PlayerID,
		Username: req.Username,
	}

	room, err := h.Manager.CreateRoom(player)
	if err != nil {
		http.Error(w, err.Error(),
			http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(room)
}
