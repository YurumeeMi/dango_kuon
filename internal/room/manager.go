package room

import (
	"crypto/rand"
	"errors"
	"math/big"
	"sync"
	"time"
)

const (
	MinPlayers = 2
	MacPlayers = 16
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
		Code:      code,
		HostID:    host.ID,
		Players:   []Player{host},
		Status:    "waiting",
		CreatedAt: time.Now(),
	}

	m.rooms[code] = room

	return room, nil
}
