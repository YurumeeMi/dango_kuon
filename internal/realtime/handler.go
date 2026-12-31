package realtime

import (
	"net/http"

	"github.com/coder/websocket"
)

func (h *Hub) ServeClient(
	w http.ResponseWriter,
	r *http.Request,
	playerID string,
	rooomCode string,
	onConnect func(),
) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}

	defer conn.CloseNow()

	client := NewClient(playerID, rooomCode, conn)

	h.Register(client)
	defer h.Unregister(client)

	if onConnect != nil {
		onConnect()
	}

	ctx := conn.CloseRead(r.Context())

	if err := client.WritePump(ctx); err != nil {
		return
	}
}
