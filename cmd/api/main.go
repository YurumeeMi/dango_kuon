package main

import (
	"context"
	"dango_kuon/internal/room"
	"dango_kuon/internal/session"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	router := chi.NewRouter()

	roomManager := room.NewManager()
	sessionManager := session.NewManager()
	sessionHandler := session.NewHandler(sessionManager, false)
	roomHandler := room.NewHandler(roomManager)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go roomHandler.RunTurnTimers(ctx)
	go roomHandler.RunRoomCleanup(ctx)
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Dango uno server is up!"))
	})

	router.Route("/api", func(r chi.Router) {
		r.Post("/session/guest", sessionHandler.CreateGuest)
		r.Get("/session/me", sessionHandler.Me)
		r.Post("/session/logout", sessionHandler.Logout)

		r.Group(func(r chi.Router) {
			r.Use(sessionHandler.RequireAuth)

			r.Post("/rooms", roomHandler.CreateRoom)
			r.Get("/rooms/{code}", roomHandler.GetRoom)
			r.Post("/rooms/{code}/join", roomHandler.JoinRoom)
			r.Post("/rooms/{code}/leave", roomHandler.LeaveRoom)
			r.Patch("/rooms/{code}/ready", roomHandler.SetPlayerReady)
			r.Patch("/rooms/{code}/settings", roomHandler.UpdateRoomSettings)
			r.Delete("/rooms/{code}/players", roomHandler.KickPlayer)
			r.Post("/rooms/{code}/start", roomHandler.StartGame)
			r.Get("/rooms/{code}/state", roomHandler.GetGameState)
			r.Post("/rooms/{code}/play", roomHandler.PlayCard)
			r.Post("/rooms/{code}/draw", roomHandler.DrawCard)
			r.Post("/rooms/{code}/penalty", roomHandler.ResolvePenalty)
			r.Get("/rooms/{code}/ws", roomHandler.WebSocket)

		})
	})
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal((err))
	}
}
