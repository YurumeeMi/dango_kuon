package realtime

import (
	"context"
	"time"

	"github.com/coder/websocket"
)

type Client struct {
	PlayerID string
	RoomCode string

	conn *websocket.Conn
	send chan []byte
}

func NewClient(
	playerID string,
	roomCode string,

	conn *websocket.Conn,
) *Client {
	return &Client{
		PlayerID: playerID,
		RoomCode: roomCode,
		conn:     conn,
		send:     make(chan []byte, 64),
	}
}

func (c *Client) WritePump(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case message, ok := <-c.send:
			if !ok {
				return nil
			}

			writeCtx, cancel := context.WithTimeout(
				ctx,
				5*time.Second,
			)

			err := c.conn.Write(
				writeCtx,
				websocket.MessageText,
				message,
			)

			cancel()

			if err != nil {
				return err
			}
		}
	}
}
