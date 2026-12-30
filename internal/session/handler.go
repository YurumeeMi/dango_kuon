package session

import (
	"encoding/json"
	"net/http"
	"time"
)

const CookieName = "dango_session"

type Handler struct {
	Manager *Manager
	Secure  bool
}

func NewHandler(manager *Manager, secure bool) *Handler {
	return &Handler{
		Manager: manager,
		Secure:  secure,
	}
}

// This function basically handles all the backend function
func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store") // Again A typo it was
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *Handler) CreateGuest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if cookie, err := r.Cookie(CookieName); err == nil {
		if existing, err := h.Manager.Get(cookie.Value); err == nil {
			respondJSON(w, http.StatusOK, existing)
			return
		}
	}

	s, token, err := h.Manager.CreateGuest(req.Username)
	if err != nil {
		http.Error(w, "could not create guest session",
			http.StatusBadRequest)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.Secure,
		SameSite: http.SameSiteLaxMode,
		Expires:  s.ExpiresAt,
		MaxAge:   int(SessionDuration.Seconds()),
	})

	respondJSON(w, http.StatusCreated, s)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(CookieName)
	if err != nil {
		http.Error(w, "session required", http.StatusUnauthorized)
		return
	}

	s, err := h.Manager.Get(cookie.Value)
	if err != nil {
		http.Error(w, "invalid or expired session",
			http.StatusUnauthorized)
		return
	}

	respondJSON(w, http.StatusOK, s)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(CookieName)
	if err == nil {
		h.Manager.Delete(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.Secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
	})

	respondJSON(w, http.StatusOK, map[string]string{
		"message": "logged out successfully",
	})
}
