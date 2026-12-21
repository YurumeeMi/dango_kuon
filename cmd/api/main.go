package main

import (
	"dango_kuon/internal/room"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	router := chi.NewRouter()

	roomManager := room.NewManager()
	roomHandler := &room.Handler{
		Manager: roomManager,
	}

	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Dango uno server is up!"))
	})

	router.Route("/api", func(r chi.Router) {
		r.Post("/rooms", roomHandler.CreateRoom)
		r.Get("/rooms/{code}", roomHandler.GetRoom)
		r.Post("/rooms/{code}/join", roomHandler.JoinRoom)
		r.Post("/rooms/{code}/leave", roomHandler.LeaveRoom)
		r.Patch("/rooms/{code}/ready", roomHandler.SetPlayerReady)
		r.Patch("/rooms/{code}/settings", roomHandler.UpdateRoomSettings)
		r.Delete("/rooms/{code}/players", roomHandler.KickPlayer)
		r.Post("/rooms/{code}/start", roomHandler.StartGame)
	})

	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal((err))
	}
}
