package room

import (
	"dango_kuon/internal/realtime"
	"dango_kuon/internal/session"
	"encoding/json"
	"io"
	"net/http"
)

type Handler struct {
	Manager *Manager
	Hub     *realtime.Hub
}

func NewHandler(manager *Manager) *Handler {
	return &Handler{
		Manager: manager,
		Hub:     realtime.NewHub(),
	}
}

func caller(
	w http.ResponseWriter,
	r *http.Request,
	body any,
) (session.Session, bool) {
	s, ok := session.FromContext(r.Context())
	if !ok {
		http.Error(w, "session required", http.StatusUnauthorized)
		return s, false
	}

	if body == nil && r.ContentLength == 0 {
		return s, true
	}

	if body == nil {
		body = &struct{}{}
	}

	dec := json.NewDecoder(
		http.MaxBytesReader(w, r.Body, 4096),
	)

	dec.DisallowUnknownFields()

	if dec.Decode(body) != nil || dec.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return s, false
	}

	return s, true
} // Helps in retrieving the guest sessions

func (h *Handler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	s, ok := caller(w, r, nil)
	if !ok {
		return
	}

	room, err := h.Manager.CreateRoom(Player{
		ID:       s.PlayerID,
		Username: s.Username,
	})

	result(w, http.StatusCreated, room, err)
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func result(w http.ResponseWriter,
	status int,
	data any,
	err error) {
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, status, data)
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
	s, ok := caller(w, r, nil)
	if !ok {
		return
	}

	player := Player{
		ID:       s.PlayerID,
		Username: s.Username,
	}

	room, err := h.Manager.JoinRoom(
		r.PathValue("code"),
		player,
	)

	if err == nil {
		h.Hub.Broadcast(room.Code, realtime.Event{
			Type: "player_joined",
			Data: map[string]any{
				"player_id": s.PlayerID,
				"username":  s.Username,
			},
		})
	}
	result(w, http.StatusOK, room, err)
}

func (h *Handler) LeaveRoom(w http.ResponseWriter, r *http.Request) {
	s, ok := caller(w, r, nil)
	if !ok {
		return
	}

	room, err := h.Manager.LeaveRoom(
		r.PathValue("code"),
		s.PlayerID,
	)

	if err == nil {
		h.Hub.DisconnectPlayer(r.PathValue("code"), s.PlayerID)
	}

	if err == nil && room != nil {
		h.Hub.Broadcast(room.Code, realtime.Event{
			Type: "player_left",
			Data: map[string]any{
				"player_id": s.PlayerID,
				"host_id":   room.HostID,
			},
		})
	}
	result(w, http.StatusOK, map[string]any{
		"message": "Player left the room",
		"room":    room,
	}, err)
}

func (h *Handler) SetPlayerReady(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Ready *bool `json:"ready"`
	}

	s, ok := caller(w, r, &req)
	if !ok {
		return
	}

	if req.Ready == nil {
		http.Error(w, "ready is required", http.StatusBadRequest)
		return
	}

	room, err := h.Manager.SetPlayerReady(
		r.PathValue("code"),
		s.PlayerID,
		*req.Ready,
	)

	if err == nil {
		h.Hub.Broadcast(room.Code, realtime.Event{
			Type: "player_ready",
			Data: map[string]any{
				"player_id": s.PlayerID,
				"ready":     *req.Ready,
			},
		})
	}
	result(w, http.StatusOK, room, err)
}

func (h *Handler) KickPlayer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TargetID string `json:"target_id"`
	}

	s, ok := caller(w, r, &req)
	if !ok {
		return
	}

	if req.TargetID == "" {

		http.Error(w, "target_id is required", http.StatusBadRequest)
		return
	}

	room, err := h.Manager.KickPlayer(
		r.PathValue("code"),
		s.PlayerID,
		req.TargetID,
	)

	if err == nil {
		h.Hub.DisconnectPlayer(room.Code, req.TargetID)

		h.Hub.Broadcast(room.Code, realtime.Event{
			Type: "player_kicked",
			Data: map[string]any{
				"player_id": req.TargetID,
			},
		})
	}

	result(w, http.StatusOK, room, err)

}

func (h *Handler) UpdateRoomSettings(w http.ResponseWriter, r *http.Request) {

	var req struct {
		Settings RoomSettings `json:"settings"`
	}

	s, ok := caller(w, r, &req)
	if !ok {
		return
	}

	code := r.PathValue("code")

	if err := h.Manager.UpdateRoomSettings(
		code,
		s.PlayerID,
		req.Settings,
	); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.Hub.Broadcast(code, realtime.Event{
		Type: "settings_updated",
		Data: req.Settings,
	})
	h.GetRoom(w, r)
}

func (h *Handler) StartGame(w http.ResponseWriter, r *http.Request) {
	s, ok := caller(w, r, nil)
	if !ok {
		return
	}

	code := r.PathValue("code")

	if err := h.Manager.StartGame(code, s.PlayerID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.Hub.Broadcast(code, realtime.Event{
		Type: "game_started",
		Data: map[string]any{
			"room_code": code,
		},
	})

	h.syncGameState(code)
	h.GetRoom(w, r)
}
