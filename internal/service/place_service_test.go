package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"reminder-backend/internal/domain"
	"reminder-backend/internal/repo/memory"
)

type testProvider struct{}

func (p testProvider) Search(ctx context.Context, query string, lat float64, lng float64) ([]domain.Place, error) {
	return []domain.Place{{Provider: "test", ProviderPlaceID: "1", Name: "Place 1", Address: "A", Latitude: lat, Longitude: lng, Types: []string{"store"}}}, nil
}

func (p testProvider) Nearby(ctx context.Context, category string, lat float64, lng float64, radius int) ([]domain.Place, error) {
	return []domain.Place{{Provider: "test", ProviderPlaceID: "2", Name: "Place 2", Address: "B", Latitude: lat, Longitude: lng, Types: []string{category}}}, nil
}

func TestPlaceService(t *testing.T) {
	store := memory.NewStore()
	service := NewPlaceService(store, testProvider{})

	places, err := service.Search(context.Background(), "shop", 1.1, 2.2)
	require.NoError(t, err)
	require.Len(t, places, 1)
	require.NotEmpty(t, places[0].ID)

	nearby, err := service.Nearby(context.Background(), "supermarket", 1.1, 2.2, 500)
	require.NoError(t, err)
	require.Len(t, nearby, 1)
}
