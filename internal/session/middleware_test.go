package session

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireAuthValid(t *testing.T) {
	manager := NewManager()
	handler := NewHandler(manager, false)

	original, token, err := manager.CreateGuest("Yumee")
	if err != nil {
		t.Fatal(err)
	}

	protected := handler.RequireAuth(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s, ok := FromContext(r.Context())
			if !ok {
				t.Fatal("session missing from context")
			}

			if s.PlayerID != original.PlayerID {
				t.Error("incorrect player identity")
			}

			w.WriteHeader(http.StatusOK)
		}),
	)

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)

	req.AddCookie(&http.Cookie{
		Name:  CookieName,
		Value: token,
	})

	rec := httptest.NewRecorder()

	protected.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
}

func TestRequireAuthMissingCookie(t *testing.T) {
	handler := NewHandler(NewManager(), false)

	protected := handler.RequireAuth(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("unauthenticated request reached handler")
		}),
	)

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	rec := httptest.NewRecorder()

	protected.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

func TestRequireAuthInvalidCookie(t *testing.T) {
	handler := NewHandler(NewManager(), false)

	protected := handler.RequireAuth(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("invalid session reached handler")
		}),
	)

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)

	req.AddCookie(&http.Cookie{
		Name:  CookieName,
		Value: "invalid-token",
	})

	rec := httptest.NewRecorder()

	protected.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}
