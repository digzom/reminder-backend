package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"reminder-backend/internal/auth"
	"reminder-backend/internal/config"
	"reminder-backend/internal/repo/memory"
)

func TestAuthAnonymous(t *testing.T) {
	store := memory.NewStore()
	tokenManager := auth.NewTokenManager("test-secret")
	handler := NewAuthHandler(store, tokenManager, config.Config{DefaultLocale: "en"})

	req := httptest.NewRequest(http.MethodPost, "/v1/auth/anonymous", nil)
	rec := httptest.NewRecorder()
	handler.Anonymous(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)
	var payload map[string]string
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
	require.NotEmpty(t, payload["user_id"])
	require.NotEmpty(t, payload["token"])
	userID, err := tokenManager.Verify(payload["token"])
	require.NoError(t, err)
	require.Equal(t, payload["user_id"], userID)
}
