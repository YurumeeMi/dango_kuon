package session

import (
	"time"
)

const SessionDuration = 24 * time.Hour

type Session struct {
	PlayerID  string    `json:"player_id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s Session) IsExpired() bool {
	return !time.Now().Before(s.ExpiresAt)
}
