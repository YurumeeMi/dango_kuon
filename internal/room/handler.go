package room

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	Manager *Manager
}

func NewHandler(manager *Manager) *Handler {
	return &Handler{
		Manager: manager,
	}
}

type CreateRoomRequest struct {
	PlayerID string `json:"player_id"`
	Username string `json:"username"`
}

type JoinRoomRequest struct {
	PlayerID string `json:"player_id"`
	Username string `json:"username"`
}

type LeaveRoomRequest struct {
	PlayerID string `json:"player_id"`
}

type ReadyRequest struct {
	PlayerID string `json:"player_id"`
	Ready    bool   `json:"ready"`
}

type KickPlayerRequest struct {
	HostID   string `json:"host_id"`
	TargetID string `json:"target_id"`
}

type StartGameRequest struct {
	PlayerID string `json:"player_id"`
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

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *Handler) GetRoom(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	room, err := h.Manager.GetRoom(code)
	if err != nil {
		http.Error(w, err.Error(),
			http.StatusNotFound)
		return
	}

	respondJSON(w, http.StatusOK, room)
}

func (h *Handler) JoinRoom(w http.ResponseWriter, r *http.Request) {
	var req JoinRoomRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request bohdih", http.StatusBadRequest)
		return
	}

	player := Player{
		ID:       req.PlayerID,
		Username: req.Username,
	}

	room, err := h.Manager.JoinRoom(r.PathValue("code"), player)
	if err != nil {
		http.Error(w, err.Error(),
			http.StatusBadRequest)
		return
	}

	respondJSON(w, http.StatusOK, room)
}

func (h *Handler) LeaveRoom(w http.ResponseWriter, r *http.Request) {
	var req LeaveRoomRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Inbalid requhest bohdih sar",
			http.StatusBadRequest)
		return
	}

	room, err := h.Manager.LeaveRoom(r.PathValue("code"), req.PlayerID)
	if err != nil {
		http.Error(w, err.Error(),
			http.StatusBadRequest)
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"message": "Player left the room",
		"room":    room,
	})

}

func (h *Handler) SetPlayerReady(w http.ResponseWriter, r *http.Request) {
	var req ReadyRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "INlahkfbasichp request", http.StatusBadRequest)
		return
	}

	room, err := h.Manager.SetPlayerReady(
		r.PathValue("code"),
		req.PlayerID,
		req.Ready,
	)

	if err != nil {
		http.Error(w, err.Error(),
			http.StatusBadRequest)
		return
	}

	respondJSON(w, http.StatusOK, room)
}

func (h *Handler) KickPlayer(w http.ResponseWriter, r *http.Request) {
	var req KickPlayerRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Are you fucking serious?", http.StatusBadRequest)
		return
	}

	room, err := h.Manager.KickPlayer(r.PathValue("code"),
		req.HostID,
		req.TargetID,
	)

	if err != nil {
		http.Error(w, err.Error(),
			http.StatusBadRequest)
		return
	}

	respondJSON(w, http.StatusOK, room)

}

func (h *Handler) UpdateRoomSettings(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	var req struct {
		PlayerID string       `json:"player_id"`
		Settings RoomSettings `json:"settings"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		http.Error(w, "invalid request bodi", http.StatusBadRequest)
		return
	}

	if req.PlayerID == "" {
		http.Error(w, "player_id is required", http.StatusBadRequest)
		return
	}

	if err := h.Manager.UpdateRoomSettings(code, req.PlayerID, req.Settings); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	room, err := h.Manager.GetRoom(code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(room)
}

func (h *Handler) StartGame(w http.ResponseWriter, r *http.Request) {
	var req StartGameRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	code := r.PathValue("code")

	if err := h.Manager.StartGame(code, req.PlayerID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	room, err := h.Manager.GetRoom(code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	respondJSON(w, http.StatusOK, room)
}
