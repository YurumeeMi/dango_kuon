package room

import (
	"context"
	"log"
	"time"
)

const (
	LobbyTimeout    = 15 * time.Second
	MatchTimeout    = 10 * time.Second
	FinishedTimeout = 5 * time.Second
	CleanupInterval = 2 * time.Second
)

func (h *Handler) CleanupRooms() {
	h.Manager.mu.Lock()
	defer h.Manager.mu.Unlock()

	now := time.Now()

	for code, room := range h.Manager.rooms {
		if h.Hub.ClientCount(code) > 0 {
			continue
		}

		LastActivity := room.LastActivity

		if since, ok := h.Hub.DisconnectedSince(code); ok {
			if since.After(LastActivity) {
				LastActivity = since
			}
		}

		var timeout time.Duration

		switch room.Status {
		case StatusWaiting:
			timeout = LobbyTimeout

		case StatusInProgress:
			timeout = MatchTimeout

		case StatusFinished:
			timeout = FinishedTimeout

		default:
			continue
		}

		if now.Sub(LastActivity) >= timeout {
			delete(h.Manager.rooms, code)
			h.Hub.ForgetRoom(code)

			log.Printf("Removed inactive room: %s", code)
		}
	}
}

func (h *Handler) RunRoomCleanup(ctx context.Context) {
	ticker := time.NewTicker(CleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			h.CleanupRooms()
		}
	}
}
