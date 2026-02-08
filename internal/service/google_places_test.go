package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGooglePlacesProviderSearch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"OK","results":[{"place_id":"p1","name":"Store","formatted_address":"Addr","types":["store"],"geometry":{"location":{"lat":1.1,"lng":2.2}}}]}`))
	}))
	defer server.Close()

	provider := NewGooglePlacesProviderWithClient("key", server.URL, server.Client())
	places, err := provider.Search(context.Background(), "q", 1.1, 2.2)
	require.NoError(t, err)
	require.Len(t, places, 1)
	require.Equal(t, "p1", places[0].ProviderPlaceID)
}

func TestGooglePlacesProviderNearbyErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"REQUEST_DENIED","results":[]}`))
	}))
	defer server.Close()

	provider := NewGooglePlacesProviderWithClient("key", server.URL, server.Client())
	_, err := provider.Nearby(context.Background(), "supermarket", 1.1, 2.2, 500)
	require.Error(t, err)
}

func TestGooglePlacesProviderNoKey(t *testing.T) {
	provider := NewGooglePlacesProviderWithClient("", "https://example.com", http.DefaultClient)
	places, err := provider.Search(context.Background(), "q", 1.1, 2.2)
	require.NoError(t, err)
	require.Empty(t, places)
}
