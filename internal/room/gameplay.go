package room

import (
	"dango_kuon/internal/game"
	"dango_kuon/internal/realtime"
	"errors"
	"net/http"
	"time"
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

func (m *Manager) move(
	code, id string,
	apply func(*game.Match) error,
) (*game.GameState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	match, err := m.matchFor(code, id)
	if err != nil {
		return nil, err
	}

	if match.TurnExpired() {
		return nil, errors.New("turn time expired")
	}
	if err := apply(match); err != nil {
		return nil, err
	}

	match.ResetTurnTimer()

	delete(match.AFKStrikes, id)
	m.rooms[code].LastActivity = time.Now()
	if match.Winner != "" {
		m.rooms[code].Status = StatusFinished
	}

	return match.GetState(id)
}

func (m *Manager) PlayCard(
	code, id, cardID string,
	color game.Color,
) (*game.GameState, error) {
	return m.move(code, id, func(match *game.Match) error {
		return match.PlayCard(id, cardID, color)
	})
}

func (h *Handler) PlayCard(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CardID string     `json:"card_id"`
		Color  game.Color `json:"color"`
	}

	s, ok := caller(w, r, &req)
	if !ok {
		return
	}

	if req.CardID == "" {
		http.Error(w, "card_id is required", http.StatusBadRequest)
		return
	}

	state, err := h.Manager.PlayCard(
		r.PathValue("code"),
		s.PlayerID,
		req.CardID,
		req.Color,
	)

	if err != nil {
		if errors.Is(err, errNotSeated) {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}

		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.syncGameState(r.PathValue("code"))
	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusOK, state)
}

func (m *Manager) DrawCard(code, id string) (*game.GameState, error) {
	return m.move(code, id, func(match *game.Match) error {
		_, err := match.DrawCard(id)
		return err
	})
}

func (h *Handler) DrawCard(w http.ResponseWriter, r *http.Request) {
	s, ok := caller(w, r, nil)
	if !ok {
		return
	}

	state, err := h.Manager.DrawCard(
		r.PathValue("code"),
		s.PlayerID,
	)

	if err != nil {
		if errors.Is(err, errNotSeated) {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}

		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.syncGameState(r.PathValue("code"))
	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusOK, state)
}

func (m *Manager) ResolvePenalty(
	code, id string,
) (*game.GameState, error) {
	return m.move(code, id, func(match *game.Match) error {
		return match.ResolvePenalty(id)
	})
}

func (h *Handler) ResolvePenalty(w http.ResponseWriter, r *http.Request) {
	s, ok := caller(w, r, nil)
	if !ok {
		return
	}

	state, err := h.Manager.ResolvePenalty(
		r.PathValue("code"),
		s.PlayerID,
	)

	if err != nil {
		if errors.Is(err, errNotSeated) {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}

		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.syncGameState(r.PathValue("code"))
	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusOK, state)
}

func (h *Handler) syncGameState(code string) {
	room, err := h.Manager.GetRoom(code)
	if err != nil {
		return
	}

	for _, player := range room.Players {
		state, err := h.Manager.GetGameState(code, player.ID)
		if err != nil {
			continue
		}

		h.Hub.SendToPlayer(
			code,
			player.ID,
			realtime.Event{
				Type: "game_state",
				Data: state,
			},
		)
	}
}
