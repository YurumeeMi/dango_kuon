package realtime

import (
	"encoding/json"
	"sync"
)

type Hub struct {
	mu    sync.RWMutex
	rooms map[string]map[*Client]struct{}
}

type Event struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

func NewHub() *Hub {
	return &Hub{
		rooms: make(map[string]map[*Client]struct{}),
	}
}

func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.rooms[c.RoomCode] == nil {
		h.rooms[c.RoomCode] = make(map[*Client]struct{})
	}

	h.rooms[c.RoomCode][c] = struct{}{}
}

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	clients := h.rooms[c.RoomCode]

	if _, exists := clients[c]; !exists {
		return
	}

	delete(clients, c)
	close(c.send)

	if len(clients) == 0 {
		delete(h.rooms, c.RoomCode)
	}
}

func (h *Hub) ClientCount(roomCode string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return len(h.rooms[roomCode])
}

func (h *Hub) Broadcast(roomCode string, event Event) error {
	message, err := json.Marshal(event)
	if err != nil {
		return err
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.rooms[roomCode] {
		select {
		case client.send <- message:
		default:
			// nuke clients with full message queues
		}
	}

	return nil
}

func (h *Hub) SendToPlayer(
	roomCode string,
	playerID string,
	event Event,
) error {
	message, err := json.Marshal(event)
	if err != nil {
		return err
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.rooms[roomCode] {
		if client.PlayerID != playerID {
			continue
		}

		select {
		case client.send <- message:
		default:
			// Skip clients with full queues.
		}
	}

	return nil
}

func (h *Hub) DisconnectPlayer(roomCode, playerID string) {
	h.mu.Lock()

	clients := h.rooms[roomCode]
	var disconnected []*Client

	for client := range clients {
		if client.PlayerID == playerID {
			delete(clients, client)
			close(client.send)
			disconnected = append(disconnected, client)
		}
	}

	if len(clients) == 0 {
		delete(h.rooms, roomCode)
	}

	h.mu.Unlock()

	for _, client := range disconnected {
		client.conn.CloseNow()
	}
}
