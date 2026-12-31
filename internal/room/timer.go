package room

import (
	"context"
	"log"
	"time"
)

func (m *Manager) ProcessTimeouts() []string {
	m.mu.Lock()
	defer m.mu.Unlock()

	var updated []string

	for code, room := range m.rooms {
		if room.Status != StatusInProgress || room.match == nil {
			continue
		}

		if !room.match.TurnExpired() {
			continue
		}

		if err := room.match.HandleTimeout(); err != nil {
			log.Printf("Room %s timeout error: %v", code, err)
			continue
		}

		updated = append(updated, code)
	}

	return updated
}

func (h *Handler) RunTurnTimers(ctx context.Context) {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			updated := h.Manager.ProcessTimeouts()

			for _, code := range updated {
				h.syncGameState(code)
			}
		}
	}
}
