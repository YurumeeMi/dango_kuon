package realtime

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type Hub struct {
	mu                sync.RWMutex
	rooms             map[string]map[*Client]struct{}
	disconnectedSince map[string]time.Time
	connections       map[string]int
	shuttingDown      bool
}

type Event struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

func NewHub() *Hub {
	return &Hub{
		rooms:             make(map[string]map[*Client]struct{}),
		disconnectedSince: make(map[string]time.Time),
		connections:       make(map[string]int),
	}
}

func (h *Hub) Register(c *Client) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.shuttingDown {
		return false
	}
	if h.rooms[c.RoomCode] == nil {
		h.rooms[c.RoomCode] = make(map[*Client]struct{})
	}

	h.rooms[c.RoomCode][c] = struct{}{}
	delete(h.disconnectedSince, c.RoomCode)

	return true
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
		h.disconnectedSince[c.RoomCode] = time.Now()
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
		h.disconnectedSince[roomCode] = time.Now()
	}

	h.mu.Unlock()

	for _, client := range disconnected {
		client.conn.CloseNow()
	}
}

func (h *Hub) DisconnectedSince(roomCode string) (time.Time, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	since, exists := h.disconnectedSince[roomCode]
	return since, exists
}

func (h *Hub) ForgetRoom(code string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.disconnectedSince, code)
}

const MaxConnectionsPerPlayer = 3

func (h *Hub) ReserveConnection(playerID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.connections[playerID] >= MaxConnectionsPerPlayer {
		return false
	}

	h.connections[playerID]++
	return true
}

func (h *Hub) ReleaseConnection(playerID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.connections[playerID] <= 1 {
		delete(h.connections, playerID)
		return
	}
	h.connections[playerID]--
}

func (h *Hub) Shutdown() {
	h.mu.Lock()

	if h.shuttingDown {
		h.mu.Unlock()
		return
	}

	h.shuttingDown = true

	var clients []*Client

	for _, room := range h.rooms {
		for client := range room {
			clients = append(clients, client)
		}
	}

	h.mu.Unlock()

	var wg sync.WaitGroup

	for _, client := range clients {
		wg.Go(func() {
			client.conn.Close(
				websocket.StatusGoingAway,
				"Server shutting down",
			)
		})
	}

	wg.Wait()
}
