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
	})

	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal((err))
	}
}
