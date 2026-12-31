package room

import (
	"dango_kuon/internal/game"
	"errors"
	"time"
)

type RoomStatus string

const (
	StatusWaiting    RoomStatus = "waiting"
	StatusStarting   RoomStatus = "starting"
	StatusInProgress RoomStatus = "in_progress"
	StatusFinished   RoomStatus = "finished"
)

type Player struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Ready    bool   `json:"ready"`
}

type Room struct {
	Code         string       `json:"code"`
	HostID       string       `json:"host_id"`
	Players      []Player     `json:"players"`
	Settings     RoomSettings `json:"settings"`
	Status       RoomStatus   `json:"status"`
	CreatedAt    time.Time    `json:"created_at"`
	match        *game.Match
	LastActivity time.Time `json:"last_activity"`
}

type RoomSettings struct {
	MaxPlayers       int  `json:"max_players"`
	StartingHandSize int  `json:"starting_hand_size"`
	TurnTimerSeconds int  `json:"turn_timer_seconds"`
	StackingEnabled  bool `json:"stacking_enabled"`
}

func DefaultRoomSettings() RoomSettings {
	return RoomSettings{
		MaxPlayers:       MaxPlayers,
		StartingHandSize: 7,
		TurnTimerSeconds: 0,
		StackingEnabled:  false,
	}
}

func ValidateRoomSettings(s RoomSettings) error {

	if s.MaxPlayers < MinPlayers || s.MaxPlayers > MaxPlayers {
		return errors.New("max players must be between 2 and 16")
	}

	if s.StartingHandSize < 1 || s.StartingHandSize > 20 {
		return errors.New("starting hand size must be b/w 1 and 20")
	}

	if s.TurnTimerSeconds != 0 && (s.TurnTimerSeconds < 15 || s.TurnTimerSeconds > 300) {
		return errors.New("turn timer must be disabled or b/w 15 and 300 seconds")
	}

	return nil
}
