package room

import (
	"dango_kuon/internal/game"
	"errors"
	"net/http"
)

var errNotSeated = errors.New("player not in match")

func (m *Manager) matchFor(code, id string) (*game.Match, error) {
	r := m.rooms[code]

	if r == nil || r.match == nil {
		return nil, errors.New("no match in this room")
	}

	if _, ok := r.match.Hands[id]; !ok {
		return nil, errNotSeated
	}

	return r.match, nil
}

func (m *Manager) GetGameState(code, id string) (*game.GameState, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	match, err := m.matchFor(code, id)
	if err != nil {
		return nil, err
	}

	return match.GetState(id)
}

func (h *Handler) GetGameState(w http.ResponseWriter, r *http.Request) {
	s, ok := caller(w, r, nil)
	if !ok {
		return
	}

	code := r.PathValue("code")

	state, err := h.Manager.GetGameState(code, s.PlayerID)
	if err != nil {
		if errors.Is(err, errNotSeated) {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}

		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusOK, state)
}
