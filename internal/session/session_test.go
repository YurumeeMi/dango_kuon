package session

import (
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCreateGuest(t *testing.T) {
	manager := NewManager()

	s, token, err := manager.CreateGuest("Yumee")
	if err != nil {
		t.Fatal(err)
	}

	if s.Username != "Yumee" {
		t.Error("incorrect username")
	}

	if len(s.PlayerID) != 32 {
		t.Error("invalid player ID length")
	}

	if len(token) != 64 {
		t.Error("invalid session token length")
	}

	if s.IsExpired() {
		t.Error("new session is already expired")
	}

	if s.ExpiresAt.Sub(s.CreatedAt) != SessionDuration {
		t.Error("incorrect session duration")
	}
}

func TestInvalidUsername(t *testing.T) {
	manager := NewManager()

	tests := []struct {
		name     string
		username string
	}{
		{"Empty username", ""},
		{"Whitespace", "     "},
		{"Too long", strings.Repeat("a", 25)},
		{"Long Unicode", strings.Repeat("桜", 25)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, token, err := manager.CreateGuest(tt.username)

			if err == nil {
				t.Error("invalid username accepted")
			}

			if token != "" {
				t.Error("token generated for invalid username")
			}
		})
	}
}
func TestUsernameNormalization(t *testing.T) {
	manager := NewManager()

	s, _, err := manager.CreateGuest("   Yumee   ")
	if err != nil {
		t.Fatal(err)
	}

	if s.Username != "Yumee" {
		t.Errorf("unexpected username: %q", s.Username)
	}
}

func TestGetSession(t *testing.T) {
	manager := NewManager()

	original, token, err := manager.CreateGuest("Yumee")
	if err != nil {
		t.Fatal(err)
	}

	restored, err := manager.Get(token)
	if err != nil {
		t.Fatal(err)
	}

	if restored != original {
		t.Error("restored session differs from original")
	}
}

func TestInvalidSessionToken(t *testing.T) {
	manager := NewManager()

	_, err := manager.Get("invalid-token")

	if err == nil {
		t.Error("invalid token accepted")
	}
}

func TestDeleteSession(t *testing.T) {
	manager := NewManager()

	_, token, err := manager.CreateGuest("Yumee")
	if err != nil {
		t.Fatal(err)
	}

	manager.Delete(token)

	_, err = manager.Get(token)
	if err == nil {
		t.Error("deleted session is still accessible")
	}
}

func TestExpiredSession(t *testing.T) {
	manager := NewManager()

	s, token, err := manager.CreateGuest("Yumee")
	if err != nil {
		t.Fatal(err)
	}

	s.ExpiresAt = time.Now().Add(-time.Hour)

	manager.mu.Lock()
	manager.sessions[token] = s
	manager.mu.Unlock()

	_, err = manager.Get(token)

	if err == nil {
		t.Error("expired session was accepted")
	}
}

func TestCleanupExpired(t *testing.T) {
	manager := NewManager()

	expired, expiredToken, err := manager.CreateGuest("Expired")
	if err != nil {
		t.Fatal(err)
	}

	_, activeToken, err := manager.CreateGuest("Active")
	if err != nil {
		t.Fatal(err)
	}

	expired.ExpiresAt = time.Now().Add(-time.Hour)

	manager.mu.Lock()
	manager.sessions[expiredToken] = expired
	manager.mu.Unlock()

	manager.CleanupExpired()

	manager.mu.RLock()
	defer manager.mu.RUnlock()

	if _, exists := manager.sessions[expiredToken]; exists {
		t.Error("expired session was not removed")
	}

	if _, exists := manager.sessions[activeToken]; !exists {
		t.Error("active session was incorrectly removed")
	}
}

func TestConcurrentSessionCreation(t *testing.T) {
	manager := NewManager()

	const count = 100

	var wg sync.WaitGroup

	for i := 0; i < count; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			s, token, err := manager.CreateGuest("Yumee")
			if err != nil {
				t.Error(err)
				return
			}

			restored, err := manager.Get(token)
			if err != nil {
				t.Error(err)
				return
			}

			if restored.PlayerID != s.PlayerID {
				t.Error("session identity mismatch")
			}
		}()
	}

	wg.Wait()

	manager.mu.RLock()
	defer manager.mu.RUnlock()

	if len(manager.sessions) != count {
		t.Errorf("expected %d sessions, got %d",
			count, len(manager.sessions))
	}
}
