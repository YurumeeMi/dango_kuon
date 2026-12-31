package room

import (
	"dango_kuon/internal/realtime"
	"net/http"
)

func (h *Handler) WebSocket(w http.ResponseWriter, r *http.Request) {
	s, ok := caller(w, r, nil)
	if !ok {
		return
	}

	code := r.PathValue("code")

	room, err := h.Manager.GetRoom(code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	member := false

	for _, player := range room.Players {
		if player.ID == s.PlayerID {
			member = true
			break
		}
	}

	if !member {
		http.Error(
			w,
			"you are not a member of this room",
			http.StatusForbidden,
		)
		return
	}

	h.Hub.ServeClient(w, r, s.PlayerID, code, func() {
		state, err := h.Manager.GetGameState(code, s.PlayerID)
		if err != nil {
			return
		}

		h.Hub.SendToPlayer(code, s.PlayerID, realtime.Event{
			Type: "game_state",
			Data: state,
		})
	})
}
