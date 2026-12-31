package room

import (
	"crypto/rand"
	"dango_kuon/internal/game"
	"errors"
	"math/big"
	"sync"
	"time"
)

const (
	MinPlayers = 2
	MaxPlayers = 16
)

const roomCharacters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ23456789"

type Manager struct {
	mu    sync.RWMutex
	rooms map[string]*Room
}

func NewManager() *Manager {
	return &Manager{
		rooms: make(map[string]*Room),
	}
}

func generateRoomCode() (string, error) {
	code := make([]byte, 6)

	for i := range code {
		n, err := rand.Int(rand.Reader,
			big.NewInt(int64(len(roomCharacters))))
		if err != nil {
			return "", err
		}

		code[i] = roomCharacters[n.Int64()]
	}
	return string(code), nil
}

func (m *Manager) CreateRoom(host Player) (*Room, error) {
	if host.ID == "" || host.Username == "" {
		return nil, errors.New("Invalid host")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	var code string

	for {
		generated, err := generateRoomCode()
		if err != nil {
			return nil, err
		}

		if _, exists := m.rooms[generated]; !exists {
			code = generated
			break
		}
	}
	room := &Room{
		Code:         code,
		HostID:       host.ID,
		Players:      []Player{host},
		Status:       StatusWaiting,
		CreatedAt:    time.Now(),
		LastActivity: time.Now(),
		Settings:     DefaultRoomSettings(),
	}

	m.rooms[code] = room

	return cloneRoom(room), nil
}

func cloneRoom(r *Room) *Room {
	copied := *r
	copied.match = nil // why did i add this tho?
	copied.Players = append([]Player(nil), r.Players...)
	return &copied
}

func (m *Manager) GetRoom(code string) (*Room, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	r, exists := m.rooms[code]
	if !exists {
		return nil, errors.New("room not found")
	}
	return cloneRoom(r), nil

} // Basically Handels the room function i.e get code

func (m *Manager) JoinRoom(code string, player Player) (*Room, error) {
	if player.ID == "" || player.Username == "" {
		return nil,
			errors.New("invalid player")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	r, exists := m.rooms[code]
	if !exists {
		return nil, errors.New("room not found")
	}

	if r.Status != StatusWaiting {
		return nil, errors.New("game has already started")
	}

	if len(r.Players) >= r.Settings.MaxPlayers {
		return nil, errors.New("room is full")
	}

	for _, existing := range r.Players {
		if existing.ID == player.ID {
			return nil,
				errors.New("player already in room")
		}
	}

	player.Ready = false
	r.Players = append(r.Players, player)

	return cloneRoom(r), nil
}

func (m *Manager) LeaveRoom(code string, playerID string) (*Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	r, exists := m.rooms[code]
	if !exists {
		return nil, errors.New("room not found")
	}

	if r.Status == StatusInProgress {
		return nil, errors.New("cannot leave an active match")
	} // Checks if the player is in game and want's to leave. Makes sure the player cannot leave. temp workaround"

	playerIndex := -1

	for i, player := range r.Players {
		if player.ID == playerID {
			playerIndex = i
			break
		}
	}

	if playerIndex == -1 {
		return nil, errors.New("players not found in the room")
	}

	wasHost := r.HostID == playerID

	r.Players = append(r.Players[:playerIndex],
		r.Players[playerIndex+1:]...)

	// Delete the room when the players leave

	if len(r.Players) == 0 {
		delete(m.rooms, code)
		return nil, nil
	}

	if wasHost {
		r.HostID = r.Players[0].ID
	}

	return cloneRoom(r), nil
}

func (m *Manager) SetPlayerReady(code string, playerID string, ready bool) (*Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	r, exists := m.rooms[code]
	if !exists {
		return nil, errors.New("room not found")
	}

	if r.Status != StatusWaiting {
		return nil, errors.New("game has already started")
	}

	for i := range r.Players {
		if r.Players[i].ID == playerID {
			r.Players[i].Ready = ready
			return cloneRoom(r), nil
		}
	}

	return nil, errors.New("player not found in room")
}

func (m *Manager) KickPlayer(code string, hostID string, targetID string) (*Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	r, exists := m.rooms[code]
	if !exists {
		return nil, errors.New("room not found")
	}

	if r.HostID != hostID {
		return nil, errors.New("only the host can kick")
	}

	if r.Status != StatusWaiting {
		return nil, errors.New("Players can only be kickedin the lobby")
	}

	if hostID == targetID {
		return nil, errors.New("Host cannot kick themselves ok??? YOU OK?")
	}

	playerIndex := -1

	for i, player := range r.Players {
		if player.ID == targetID {
			playerIndex = i
			break
		}
	}

	if playerIndex == -1 {
		return nil, errors.New("player not found in room")
	}

	r.Players = append(r.Players[:playerIndex],
		r.Players[playerIndex+1:]...,
	)

	return cloneRoom(r), nil
}

func (m *Manager) UpdateRoomSettings(code, playerID string, settings RoomSettings) error {
	if err := ValidateRoomSettings(settings); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	r, exists := m.rooms[code]
	if !exists {
		return errors.New("room not found")
	}

	if r.HostID != playerID {
		return errors.New("only the host can update room settings")
	}

	if r.Status != StatusWaiting {
		return errors.New("room settings can only be changed while waiting")
	}

	if settings.MaxPlayers < len(r.Players) {
		return errors.New("mac player cannot be less than current player count")
	}
	r.Settings = settings
	return nil

}
func (m *Manager) StartGame(code, playerID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	r, exists := m.rooms[code]
	if !exists {
		return errors.New("room not found")
	}

	if r.HostID != playerID {
		return errors.New("only the host can start the game")
	}

	if r.Status != StatusWaiting {
		return errors.New("room is not waiting")
	}

	if len(r.Players) < MinPlayers {
		return errors.New("not enough players")
	}

	playerIDs := make([]string, 0, len(r.Players))

	for _, player := range r.Players {
		if player.ID != r.HostID && !player.Ready {
			return errors.New("not all players are ready")
		}

		playerIDs = append(playerIDs, player.ID)
	}

	match, err := game.NewMatch(
		playerIDs,
		r.Settings.StartingHandSize,
	)
	if err != nil {
		return err
	}

	match.Rules.StackingEnabled = r.Settings.StackingEnabled
	match.TurnDuration = time.Duration(
		r.Settings.TurnTimerSeconds,
	) * time.Second

	match.ResetTurnTimer()
	r.match = match
	r.Status = StatusInProgress

	return nil
}
