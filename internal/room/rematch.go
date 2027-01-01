package room

import (
	"dango_kuon/internal/realtime"
	"errors"
	"net/http"
	"time"
)

func (m *Manager) ReturnToLobby(
	code string,
	playerID string,
) (*Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	r, exists := m.rooms[code]
	if !exists {
		return nil, errors.New("room not found")
	}

	if r.HostID != playerID {
		return nil, errors.New("only the host can return to lobby")
	}

	if r.Status != StatusFinished {
		return nil, errors.New("match has not finished")
	}

	r.match = nil
	r.Status = StatusWaiting
	r.LastActivity = time.Now()

	for i := range r.Players {
		r.Players[i].Ready = false
	}

	return cloneRoom(r), nil
}

func (h *Handler) ReturnToLobby(
	w http.ResponseWriter,
	r *http.Request,
) {
	s, ok := caller(w, r, nil)
	if !ok {
		return
	}

	code := r.PathValue("code")

	room, err := h.Manager.ReturnToLobby(
		code,
		s.PlayerID,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.Hub.Broadcast(code, realtime.Event{
		Type: "returned_to_lobby",
		Data: room,
	})

	respondJSON(w, http.StatusOK, room)
}
