package service

import (
	"context"
	"errors"
	"testing"

	"reminder-backend/internal/domain"
)

type errorProvider struct{}

func (p errorProvider) Search(ctx context.Context, query string, lat float64, lng float64) ([]domain.Place, error) {
	return nil, errors.New("provider error")
}

func (p errorProvider) Nearby(ctx context.Context, category string, lat float64, lng float64, radius int) ([]domain.Place, error) {
	return nil, errors.New("provider error")
}

type errorPlaceRepo struct{}

func (r errorPlaceRepo) UpsertPlace(ctx context.Context, place domain.Place) (domain.Place, error) {
	return domain.Place{}, errors.New("repo error")
}

func (r errorPlaceRepo) GetPlaceByProviderID(ctx context.Context, provider string, providerPlaceID string) (domain.Place, error) {
	return domain.Place{}, errors.New("repo error")
}

func TestPlaceServiceErrors(t *testing.T) {
	service := NewPlaceService(errorPlaceRepo{}, errorProvider{})
	if _, err := service.Search(context.Background(), "q", 1, 2); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := service.Nearby(context.Background(), "c", 1, 2, 10); err == nil {
		t.Fatalf("expected error")
	}

	service = NewPlaceService(errorPlaceRepo{}, testProvider{})
	if _, err := service.Search(context.Background(), "q", 1, 2); err == nil {
		t.Fatalf("expected error")
	}
}
