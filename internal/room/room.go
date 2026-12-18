package room

import "time"

type Player struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Ready    string `json:"ready"`
}

type Room struct {
	Code      string    `json:"code"`
	HostID    string    `json:"host_id"`
	Players   []Player  `json:"players"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
