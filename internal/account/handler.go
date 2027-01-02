package account

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type Handler struct {
	Service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		Service: service,
	}
}

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Register(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	var req RegisterRequest

	dec := json.NewDecoder(
		http.MaxBytesReader(w, r.Body, 4096),
	)

	dec.DisallowUnknownFields()

	if dec.Decode(&req) != nil || dec.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	account, err := h.Service.Register(
		r.Context(),
		req.Username,
		req.Email,
		req.Password,
	)

	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidRegistration):
			http.Error(w, err.Error(), http.StatusBadRequest)

		case errors.Is(err, ErrUsernameTaken),
			errors.Is(err, ErrEmailTaken):
			http.Error(w,
				"username or email already registered",
				http.StatusConflict,
			)

		case errors.Is(err, ErrHashBusy):
			w.Header().Set("Retry-After", "2")
			http.Error(w,
				"authentication service busy",
				http.StatusServiceUnavailable,
			)

		default:
			http.Error(w,
				"internal server error",
				http.StatusInternalServerError,
			)
		}

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(account)
}
