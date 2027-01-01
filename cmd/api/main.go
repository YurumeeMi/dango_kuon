package main

import (
	"context"
	"dango_kuon/internal/ratelimit"
	"dango_kuon/internal/room"
	"dango_kuon/internal/session"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"golang.org/x/time/rate"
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
	guestLimit := ratelimit.New(rate.Every(2*time.Second), 30)
	createLimit := ratelimit.New(rate.Every(12*time.Second), 5)
	joinLimit := ratelimit.New(rate.Every(4*time.Second), 15)
	gameLimit := ratelimit.New(10, 20)
	wsLimit := ratelimit.New(rate.Every(6*time.Second), 10)
	apiLimit := ratelimit.New(60, 100)

	go guestLimit.RunCleanup(ctx)
	go createLimit.RunCleanup(ctx)
	go joinLimit.RunCleanup(ctx)
	go gameLimit.RunCleanup(ctx)
	go wsLimit.RunCleanup(ctx)
	go apiLimit.RunCleanup(ctx)

	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return

			case <-ticker.C:
				sessionManager.CleanupExpired()
			}
		}
	}()
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Dango uno server is up!"))
	})
	router.Route("/api", func(r chi.Router) {
		r.With(guestLimit.ByIP).Post(
			"/session/guest",
			sessionHandler.CreateGuest,
		)

		r.Get("/session/me", sessionHandler.Me)
		r.Post("/session/logout", sessionHandler.Logout)

		r.Group(func(r chi.Router) {
			r.Use(sessionHandler.RequireAuth)
			r.Use(apiLimit.ByPlayer)

			r.With(createLimit.ByPlayer).Post(
				"/rooms", roomHandler.CreateRoom,
			)

			r.With(joinLimit.ByPlayer).Post(
				"/rooms/{code}/join", roomHandler.JoinRoom,
			)

			r.Get("/rooms/{code}", roomHandler.GetRoom)
			r.Post("/rooms/{code}/leave", roomHandler.LeaveRoom)
			r.Patch("/rooms/{code}/ready", roomHandler.SetPlayerReady)
			r.Patch("/rooms/{code}/settings", roomHandler.UpdateRoomSettings)
			r.Delete("/rooms/{code}/players", roomHandler.KickPlayer)
			r.Post("/rooms/{code}/start", roomHandler.StartGame)
			r.Post("/rooms/{code}/rematch", roomHandler.ReturnToLobby)
			r.Get("/rooms/{code}/state", roomHandler.GetGameState)

			r.With(wsLimit.ByPlayer).Get(
				"/rooms/{code}/ws", roomHandler.WebSocket,
			)

			r.Group(func(r chi.Router) {
				r.Use(gameLimit.ByPlayer)

				r.Post("/rooms/{code}/play", roomHandler.PlayCard)
				r.Post("/rooms/{code}/draw", roomHandler.DrawCard)
				r.Post("/rooms/{code}/penalty", roomHandler.ResolvePenalty)
			})
		})
	})
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal((err))
	}
}
