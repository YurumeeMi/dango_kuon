package main

import (
	"context"
	"dango_kuon/internal/account"
	"dango_kuon/internal/database"
	"dango_kuon/internal/ratelimit"
	"dango_kuon/internal/room"
	"dango_kuon/internal/session"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"golang.org/x/time/rate"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatal("Failed to load .env file")
	}
	router := chi.NewRouter()

	roomManager := room.NewManager()
	sessionManager := session.NewManager()
	sessionHandler := session.NewHandler(sessionManager, false)
	roomHandler := room.NewHandler(roomManager)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	databaseURL := os.Getenv("DB_URL")

	if databaseURL == "" {
		log.Fatalf("DB_URL is required")
	}

	db, err := database.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatalf("Database connection failed:  %v", err)
	}

	defer func() {
		db.Close()
		log.Println("Database connection pool closed")
	}()

	log.Println("Postgres connected successfukky")

	migrationCtx, migrationCancel := context.WithTimeout(
		ctx,
		30*time.Second,
	)

	err = database.Migrate(migrationCtx, db)
	migrationCancel()

	if err != nil {
		log.Printf("Database migration failed: %v", err)
		return
	}

	log.Println("Database migrations completed")

	accountRepo := account.NewRepository(db)
	accountService := account.NewService(accountRepo)
	accountHandler := account.NewHandler(accountService)
	var workers sync.WaitGroup

	workers.Go(func() {
		roomHandler.RunTurnTimers(ctx)
	})
	workers.Go(func() {
		roomHandler.RunRoomCleanup(ctx)
	})
	guestLimit := ratelimit.New(rate.Every(2*time.Second), 30)
	createLimit := ratelimit.New(rate.Every(12*time.Second), 5)
	joinLimit := ratelimit.New(rate.Every(4*time.Second), 15)
	gameLimit := ratelimit.New(10, 20)
	wsLimit := ratelimit.New(rate.Every(6*time.Second), 10)
	apiLimit := ratelimit.New(60, 100)
	registerLimit := ratelimit.New(
		rate.Every(60*time.Second),
		5,
	)

	workers.Go(func() { guestLimit.RunCleanup(ctx) })
	workers.Go(func() { createLimit.RunCleanup(ctx) })
	workers.Go(func() { joinLimit.RunCleanup(ctx) })
	workers.Go(func() { gameLimit.RunCleanup(ctx) })
	workers.Go(func() { wsLimit.RunCleanup(ctx) })
	workers.Go(func() { apiLimit.RunCleanup(ctx) })
	workers.Go(func() { registerLimit.RunCleanup(ctx) })

	workers.Go(func() {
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
	})
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Dango uno server is up!"))
	})
	router.Route("/api", func(r chi.Router) {
		r.With(guestLimit.ByIP).Post(
			"/session/guest",
			sessionHandler.CreateGuest,
		)
		r.With(registerLimit.ByIP).Post(
			"/account/register", accountHandler.Register,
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
	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)

	go func() {
		log.Println("Dango Kuon listening on :8080")
		serverErr <- server.ListenAndServe()

	}()

	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received")

	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Server error: %v", err)
		}
		return
	}
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer shutdownCancel()

	log.Println("Shutting down HTTP server...")
	log.Println("Closing WebSocket connections...")

	roomHandler.Hub.Shutdown()

	log.Println("WebSocket connections closed")
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed %v", err)
		server.Close()
	}

	log.Println("HTTP server stopped")
	log.Println("Waiting for background workers...")
	workers.Wait()
	log.Println("All background workers stopped")
}
