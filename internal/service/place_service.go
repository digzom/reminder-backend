package service

import (
	"context"

	"github.com/google/uuid"

	"reminder-backend/internal/domain"
	"reminder-backend/internal/repo"
)

type PlaceProvider interface {
	Search(ctx context.Context, query string, lat float64, lng float64) ([]domain.Place, error)
	Nearby(ctx context.Context, category string, lat float64, lng float64, radius int) ([]domain.Place, error)
}

type PlaceService struct {
	repo     repo.PlaceRepository
	provider PlaceProvider
}

func NewPlaceService(repo repo.PlaceRepository, provider PlaceProvider) *PlaceService {
	return &PlaceService{repo: repo, provider: provider}
}

func (s *PlaceService) Search(ctx context.Context, query string, lat float64, lng float64) ([]domain.Place, error) {
	places, err := s.provider.Search(ctx, query, lat, lng)
	if err != nil {
		return nil, err
	}
	return s.upsertAll(ctx, places)
}

func (s *PlaceService) Nearby(ctx context.Context, category string, lat float64, lng float64, radius int) ([]domain.Place, error) {
	places, err := s.provider.Nearby(ctx, category, lat, lng, radius)
	if err != nil {
		return nil, err
	}
	return s.upsertAll(ctx, places)
}

func (s *PlaceService) upsertAll(ctx context.Context, places []domain.Place) ([]domain.Place, error) {
	stored := make([]domain.Place, 0, len(places))
	for _, place := range places {
		if place.ID == "" {
			place.ID = uuid.NewString()
		}
		saved, err := s.repo.UpsertPlace(ctx, place)
		if err != nil {
			return nil, err
		}
		stored = append(stored, saved)
	}
	return stored, nil
}
