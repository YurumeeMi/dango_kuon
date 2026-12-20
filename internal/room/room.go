package room

import "time"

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
	Code      string     `json:"code"`
	HostID    string     `json:"host_id"`
	Players   []Player   `json:"players"`
	Status    RoomStatus `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
}
