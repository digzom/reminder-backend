package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"reminder-backend/internal/domain"
)

type GooglePlacesProvider struct {
	apiKey  string
	client  *http.Client
	baseURL string
}

func NewGooglePlacesProvider(apiKey string) *GooglePlacesProvider {
	return NewGooglePlacesProviderWithClient(apiKey, "https://maps.googleapis.com", &http.Client{Timeout: 8 * time.Second})
}

func NewGooglePlacesProviderWithClient(apiKey string, baseURL string, client *http.Client) *GooglePlacesProvider {
	return &GooglePlacesProvider{
		apiKey:  apiKey,
		client:  client,
		baseURL: baseURL,
	}
}

func (p *GooglePlacesProvider) Search(ctx context.Context, query string, lat float64, lng float64) ([]domain.Place, error) {
	if p.apiKey == "" {
		return []domain.Place{}, nil
	}
	endpoint := p.baseURL + "/maps/api/place/textsearch/json"
	values := url.Values{}
	values.Set("query", query)
	values.Set("location", fmt.Sprintf("%f,%f", lat, lng))
	values.Set("radius", "5000")
	values.Set("key", p.apiKey)
	return p.doRequest(ctx, endpoint, values)
}

func (p *GooglePlacesProvider) Nearby(ctx context.Context, category string, lat float64, lng float64, radius int) ([]domain.Place, error) {
	if p.apiKey == "" {
		return []domain.Place{}, nil
	}
	endpoint := p.baseURL + "/maps/api/place/nearbysearch/json"
	values := url.Values{}
	values.Set("location", fmt.Sprintf("%f,%f", lat, lng))
	values.Set("radius", fmt.Sprintf("%d", radius))
	values.Set("type", category)
	values.Set("key", p.apiKey)
	return p.doRequest(ctx, endpoint, values)
}

func (p *GooglePlacesProvider) doRequest(ctx context.Context, endpoint string, values url.Values) ([]domain.Place, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+values.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("google places status: %d", resp.StatusCode)
	}

	var payload googlePlacesResponse
	err = json.NewDecoder(resp.Body).Decode(&payload)
	if err != nil {
		return nil, err
	}
	if payload.Status != "OK" && payload.Status != "ZERO_RESULTS" {
		return nil, errors.New(payload.Status)
	}
	places := make([]domain.Place, 0, len(payload.Results))
	for _, result := range payload.Results {
		places = append(places, domain.Place{
			Provider:        "google_places",
			ProviderPlaceID: result.PlaceID,
			Name:            result.Name,
			Address:         result.FormattedAddress,
			Latitude:        result.Geometry.Location.Lat,
			Longitude:       result.Geometry.Location.Lng,
			Types:           result.Types,
		})
	}
	return places, nil
}

type googlePlacesResponse struct {
	Results []struct {
		PlaceID          string   `json:"place_id"`
		Name             string   `json:"name"`
		FormattedAddress string   `json:"formatted_address"`
		Types            []string `json:"types"`
		Geometry         struct {
			Location struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
		} `json:"geometry"`
	} `json:"results"`
	Status string `json:"status"`
}
