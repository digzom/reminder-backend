package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	"reminder-backend/internal/auth"
	"reminder-backend/internal/domain"
	apphttp "reminder-backend/internal/http"
	"reminder-backend/internal/repo/memory"
	"reminder-backend/internal/service"
)

type fakeProvider struct{}

func (f fakeProvider) Search(ctx context.Context, query string, lat float64, lng float64) ([]domain.Place, error) {
	return []domain.Place{{Provider: "fake", ProviderPlaceID: "1", Name: "Shop", Address: "A", Latitude: lat, Longitude: lng, Types: []string{"store"}}}, nil
}

func (f fakeProvider) Nearby(ctx context.Context, category string, lat float64, lng float64, radius int) ([]domain.Place, error) {
	return []domain.Place{{Provider: "fake", ProviderPlaceID: "2", Name: "Market", Address: "B", Latitude: lat, Longitude: lng, Types: []string{category}}}, nil
}

func TestPlacesHandlers(t *testing.T) {
	store := memory.NewStore()
	provider := fakeProvider{}
	placeService := service.NewPlaceService(store, provider)
	placeHandler := NewPlaceHandler(placeService)
	tokenManager := auth.NewTokenManager("test-secret")

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Get("/v1/places/search", placeHandler.Search)
	r.Get("/v1/places/nearby", placeHandler.Nearby)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	searchReq := httptest.NewRequest(http.MethodGet, "/v1/places/search?query=foo&lat=1.1&lng=2.2", nil)
	searchReq.Header.Set("Authorization", "Bearer "+token)
	searchRec := httptest.NewRecorder()
	r.ServeHTTP(searchRec, searchReq)
	require.Equal(t, http.StatusOK, searchRec.Code)

	nearbyReq := httptest.NewRequest(http.MethodGet, "/v1/places/nearby?category=supermarket&lat=1.1&lng=2.2&radius=500", nil)
	nearbyReq.Header.Set("Authorization", "Bearer "+token)
	nearbyRec := httptest.NewRecorder()
	r.ServeHTTP(nearbyRec, nearbyReq)
	require.Equal(t, http.StatusOK, nearbyRec.Code)

	defaultRadiusReq := httptest.NewRequest(http.MethodGet, "/v1/places/nearby?category=supermarket&lat=1.1&lng=2.2", nil)
	defaultRadiusReq.Header.Set("Authorization", "Bearer "+token)
	defaultRadiusRec := httptest.NewRecorder()
	r.ServeHTTP(defaultRadiusRec, defaultRadiusReq)
	require.Equal(t, http.StatusOK, defaultRadiusRec.Code)
}

func TestPlacesValidationErrors(t *testing.T) {
	store := memory.NewStore()
	provider := fakeProvider{}
	placeService := service.NewPlaceService(store, provider)
	placeHandler := NewPlaceHandler(placeService)
	tokenManager := auth.NewTokenManager("test-secret")

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Get("/v1/places/search", placeHandler.Search)
	r.Get("/v1/places/nearby", placeHandler.Nearby)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	badReq := httptest.NewRequest(http.MethodGet, "/v1/places/search?query=foo&lat=x&lng=2.2", nil)
	badReq.Header.Set("Authorization", "Bearer "+token)
	badRec := httptest.NewRecorder()
	r.ServeHTTP(badRec, badReq)
	require.Equal(t, http.StatusBadRequest, badRec.Code)

	missingCategory := httptest.NewRequest(http.MethodGet, "/v1/places/nearby?lat=1&lng=2", nil)
	missingCategory.Header.Set("Authorization", "Bearer "+token)
	missingRec := httptest.NewRecorder()
	r.ServeHTTP(missingRec, missingCategory)
	require.Equal(t, http.StatusBadRequest, missingRec.Code)

	missingQuery := httptest.NewRequest(http.MethodGet, "/v1/places/search?lat=1&lng=2", nil)
	missingQuery.Header.Set("Authorization", "Bearer "+token)
	missingQueryRec := httptest.NewRecorder()
	r.ServeHTTP(missingQueryRec, missingQuery)
	require.Equal(t, http.StatusBadRequest, missingQueryRec.Code)

	badRadius := httptest.NewRequest(http.MethodGet, "/v1/places/nearby?category=store&lat=1&lng=2&radius=bad", nil)
	badRadius.Header.Set("Authorization", "Bearer "+token)
	badRadiusRec := httptest.NewRecorder()
	r.ServeHTTP(badRadiusRec, badRadius)
	require.Equal(t, http.StatusBadRequest, badRadiusRec.Code)

	badNearbyLat := httptest.NewRequest(http.MethodGet, "/v1/places/nearby?category=store&lat=bad&lng=2", nil)
	badNearbyLat.Header.Set("Authorization", "Bearer "+token)
	badNearbyRec := httptest.NewRecorder()
	r.ServeHTTP(badNearbyRec, badNearbyLat)
	require.Equal(t, http.StatusBadRequest, badNearbyRec.Code)
}
