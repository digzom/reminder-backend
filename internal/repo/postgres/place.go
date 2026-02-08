package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"reminder-backend/internal/domain"
	"reminder-backend/internal/repo"
)

type PlaceRepo struct {
	db *DB
}

func NewPlaceRepo(db *DB) *PlaceRepo {
	return &PlaceRepo{db: db}
}

func (r *PlaceRepo) UpsertPlace(ctx context.Context, place domain.Place) (domain.Place, error) {
	query := `
INSERT INTO places (id, provider, provider_place_id, name, address, latitude, longitude, types, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
ON CONFLICT (provider, provider_place_id)
DO UPDATE SET name = EXCLUDED.name, address = EXCLUDED.address, latitude = EXCLUDED.latitude, longitude = EXCLUDED.longitude, types = EXCLUDED.types, updated_at = EXCLUDED.updated_at
RETURNING id, provider, provider_place_id, name, address, latitude, longitude, types, updated_at`
	row := r.db.pool.QueryRow(ctx, query, place.ID, place.Provider, place.ProviderPlaceID, place.Name, place.Address,
		place.Latitude, place.Longitude, place.Types, place.UpdatedAt)
	var result domain.Place
	err := row.Scan(&result.ID, &result.Provider, &result.ProviderPlaceID, &result.Name, &result.Address,
		&result.Latitude, &result.Longitude, &result.Types, &result.UpdatedAt)
	return result, err
}

func (r *PlaceRepo) GetPlaceByProviderID(ctx context.Context, provider string, providerPlaceID string) (domain.Place, error) {
	query := `
SELECT id, provider, provider_place_id, name, address, latitude, longitude, types, updated_at
FROM places WHERE provider = $1 AND provider_place_id = $2`
	row := r.db.pool.QueryRow(ctx, query, provider, providerPlaceID)
	var place domain.Place
	err := row.Scan(&place.ID, &place.Provider, &place.ProviderPlaceID, &place.Name, &place.Address, &place.Latitude, &place.Longitude, &place.Types, &place.UpdatedAt)
	if err == pgx.ErrNoRows {
		return domain.Place{}, repo.ErrNotFound
	}
	return place, err
}

var _ repo.PlaceRepository = (*PlaceRepo)(nil)
