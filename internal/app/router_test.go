package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"reminder-backend/internal/auth"
	"reminder-backend/internal/config"
	"reminder-backend/internal/domain"
	"reminder-backend/internal/handlers"
	"reminder-backend/internal/repo/memory"
	"reminder-backend/internal/service"
)

type routerProvider struct{}

func (p routerProvider) Search(ctx context.Context, query string, lat float64, lng float64) ([]domain.Place, error) {
	return []domain.Place{}, nil
}

func (p routerProvider) Nearby(ctx context.Context, category string, lat float64, lng float64, radius int) ([]domain.Place, error) {
	return []domain.Place{}, nil
}

func TestBuildRouter(t *testing.T) {
	store := memory.NewStore()
	provider := routerProvider{}
	placeService := service.NewPlaceService(store, provider)
	config := config.Config{DefaultLocale: "en"}
	tokenManager := auth.NewTokenManager("test-secret")

	authHandler := handlers.NewAuthHandler(store, tokenManager, config)
	reminderHandler := handlers.NewReminderHandler(store, store)
	placeHandler := handlers.NewPlaceHandler(placeService)

	router := buildRouter(tokenManager, authHandler, reminderHandler, placeHandler)

	healthReq := httptest.NewRequest(http.MethodGet, "/health", nil)
	healthRec := httptest.NewRecorder()
	router.ServeHTTP(healthRec, healthReq)
	require.Equal(t, http.StatusOK, healthRec.Code)

	authReq := httptest.NewRequest(http.MethodPost, "/v1/auth/anonymous", nil)
	authRec := httptest.NewRecorder()
	router.ServeHTTP(authRec, authReq)
	require.Equal(t, http.StatusCreated, authRec.Code)

	remindersReq := httptest.NewRequest(http.MethodGet, "/v1/reminders", nil)
	remindersRec := httptest.NewRecorder()
	router.ServeHTTP(remindersRec, remindersReq)
	require.Equal(t, http.StatusUnauthorized, remindersRec.Code)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	listReq := httptest.NewRequest(http.MethodGet, "/v1/reminders/", nil)
	listReq.Header.Set("Authorization", "Bearer "+token)
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)
	require.Equal(t, http.StatusOK, listRec.Code)

	placesReq := httptest.NewRequest(http.MethodGet, "/v1/places/search?query=test&lat=1&lng=2", nil)
	placesReq.Header.Set("Authorization", "Bearer "+token)
	placesRec := httptest.NewRecorder()
	router.ServeHTTP(placesRec, placesReq)
	require.Equal(t, http.StatusOK, placesRec.Code)
}
