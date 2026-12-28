package session

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"
)

type Manager struct {
	mu       sync.RWMutex
	sessions map[string]Session
}

func NewManager() *Manager {
	return &Manager{
		sessions: make(map[string]Session),
	}
}

func generateToken(size int) (string, error) {
	data := make([]byte, size)

	if _, err := rand.Read(data); err != nil {
		return "", err
	}

	return hex.EncodeToString(data), nil
}

func (m *Manager) CreateGuest(username string) (Session, string, error) {
	username = strings.TrimSpace(username)

	if username == "" || len([]rune(username)) > 24 {
		return Session{}, "", errors.New("invalid username")
	}

	playerID, err := generateToken(16)
	if err != nil {
		return Session{}, "", err
	}

	token, err := generateToken(32)
	if err != nil {
		return Session{}, "", err
	}

	now := time.Now()

	s := Session{
		PlayerID:  playerID,
		Username:  username,
		CreatedAt: now,
		ExpiresAt: now.Add(SessionDuration),
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.sessions[token] = s

	return s, token, nil
}

func (m *Manager) Get(token string) (Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	s, exists := m.sessions[token]
	if !exists {
		return Session{}, errors.New("invalid Session")
	}

	if s.IsExpired() {
		return Session{}, errors.New("session expited")
	}

	return s, nil
}

func (m *Manager) Delete(token string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.sessions, token)
}

func (m *Manager) CleanupExpired() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for token, s := range m.sessions {
		if s.IsExpired() {
			delete(m.sessions, token)
		}
	}
}
