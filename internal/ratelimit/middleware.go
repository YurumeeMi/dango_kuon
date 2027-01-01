package ratelimit

import (
	"dango_kuon/internal/session"
	"net"
	"net/http"
)

func (l *Limiter) ByIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, "invalid client address", http.StatusBadRequest)
			return
		}

		if !l.Allow(ip) {
			http.Error(
				w,
				"too many requests",
				http.StatusTooManyRequests,
			)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (l *Limiter) ByPlayer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, ok := session.FromContext(r.Context())
		if !ok {
			http.Error(w, "session required", http.StatusUnauthorized)
			return
		}

		if !l.Allow(s.PlayerID) {
			http.Error(
				w,
				"too many requests",
				http.StatusTooManyRequests,
			)

			return
		}
		next.ServeHTTP(w, r)
	})
}
