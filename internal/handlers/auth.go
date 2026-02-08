package handlers

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"reminder-backend/internal/auth"
	"reminder-backend/internal/config"
	"reminder-backend/internal/domain"
	"reminder-backend/internal/repo"
)

type AuthHandler struct {
	users  repo.UserRepository
	tokens *auth.TokenManager
	config config.Config
}

func NewAuthHandler(users repo.UserRepository, tokens *auth.TokenManager, cfg config.Config) *AuthHandler {
	return &AuthHandler{users: users, tokens: tokens, config: cfg}
}

func (h *AuthHandler) Anonymous(w http.ResponseWriter, r *http.Request) {
	user := domain.User{
		ID:        uuid.NewString(),
		Locale:    h.config.DefaultLocale,
		CreatedAt: time.Now().UTC(),
	}
	created, err := h.users.CreateUser(r.Context(), user)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create user")
		return
	}
	token, err := h.tokens.SignUser(created.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to sign token")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{
		"user_id": created.ID,
		"token":   token,
	})
}
