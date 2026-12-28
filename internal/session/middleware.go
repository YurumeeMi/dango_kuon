package session

import (
	"context"
	"net/http"
)

type contextKey struct{}

func (h *Handler) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(CookieName)

		if err != nil || cookie == nil {
			http.Error(w, "session required", http.StatusUnauthorized)
			return
		}

		s, err := h.Manager.Get(cookie.Value)
		if err != nil {
			http.Error(w, "invalid or expired session",
				http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), contextKey{}, s)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func FromContext(ctx context.Context) (Session, bool) {
	s, ok := ctx.Value(contextKey{}).(Session)
	return s, ok
}
