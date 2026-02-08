package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	"reminder-backend/internal/auth"
	"reminder-backend/internal/config"
	"reminder-backend/internal/domain"
	apphttp "reminder-backend/internal/http"
	"reminder-backend/internal/repo"
	"reminder-backend/internal/repo/memory"
	"reminder-backend/internal/service"
)

type errorUserRepo struct{}

func (r errorUserRepo) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	return domain.User{}, errors.New("user error")
}

func (r errorUserRepo) GetUserByID(ctx context.Context, id string) (domain.User, error) {
	return domain.User{}, repo.ErrNotFound
}

type errorReminderRepo struct{}

func (r errorReminderRepo) CreateReminder(ctx context.Context, reminder domain.Reminder) (domain.Reminder, error) {
	return domain.Reminder{}, errors.New("create error")
}

func (r errorReminderRepo) GetReminderByID(ctx context.Context, id string, userID string) (domain.Reminder, error) {
	return domain.Reminder{ID: id, UserID: userID, Title: "x", Type: "place", Latitude: 1, Longitude: 1, RadiusM: 10, Status: "active", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}, nil
}

func (r errorReminderRepo) ListRemindersByUser(ctx context.Context, userID string) ([]domain.Reminder, error) {
	return nil, errors.New("list error")
}

func (r errorReminderRepo) UpdateReminder(ctx context.Context, reminder domain.Reminder) (domain.Reminder, error) {
	return domain.Reminder{}, errors.New("update error")
}

func (r errorReminderRepo) DeleteReminder(ctx context.Context, id string, userID string) error {
	return errors.New("delete error")
}

type updateNotFoundRepo struct{}

func (r updateNotFoundRepo) CreateReminder(ctx context.Context, reminder domain.Reminder) (domain.Reminder, error) {
	return reminder, nil
}

func (r updateNotFoundRepo) GetReminderByID(ctx context.Context, id string, userID string) (domain.Reminder, error) {
	return domain.Reminder{ID: id, UserID: userID, Title: "x", Type: "place", Latitude: 1, Longitude: 1, RadiusM: 10, Status: "active", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}, nil
}

func (r updateNotFoundRepo) ListRemindersByUser(ctx context.Context, userID string) ([]domain.Reminder, error) {
	return []domain.Reminder{}, nil
}

func (r updateNotFoundRepo) UpdateReminder(ctx context.Context, reminder domain.Reminder) (domain.Reminder, error) {
	return domain.Reminder{}, repo.ErrNotFound
}

func (r updateNotFoundRepo) DeleteReminder(ctx context.Context, id string, userID string) error {
	return nil
}

type notFoundReminderRepo struct{}

func (r notFoundReminderRepo) CreateReminder(ctx context.Context, reminder domain.Reminder) (domain.Reminder, error) {
	return domain.Reminder{}, errors.New("create error")
}

func (r notFoundReminderRepo) GetReminderByID(ctx context.Context, id string, userID string) (domain.Reminder, error) {
	return domain.Reminder{}, repo.ErrNotFound
}

func (r notFoundReminderRepo) ListRemindersByUser(ctx context.Context, userID string) ([]domain.Reminder, error) {
	return nil, errors.New("list error")
}

func (r notFoundReminderRepo) UpdateReminder(ctx context.Context, reminder domain.Reminder) (domain.Reminder, error) {
	return domain.Reminder{}, errors.New("update error")
}

func (r notFoundReminderRepo) DeleteReminder(ctx context.Context, id string, userID string) error {
	return repo.ErrNotFound
}

type errorProvider struct{}

func (p errorProvider) Search(ctx context.Context, query string, lat float64, lng float64) ([]domain.Place, error) {
	return nil, errors.New("provider error")
}

func (p errorProvider) Nearby(ctx context.Context, category string, lat float64, lng float64, radius int) ([]domain.Place, error) {
	return nil, errors.New("provider error")
}

type errorPlaceRepo struct{}

func (r errorPlaceRepo) UpsertPlace(ctx context.Context, place domain.Place) (domain.Place, error) {
	return domain.Place{}, errors.New("place error")
}

func (r errorPlaceRepo) GetPlaceByProviderID(ctx context.Context, provider string, providerPlaceID string) (domain.Place, error) {
	return domain.Place{}, repo.ErrNotFound
}

func TestAuthHandlerError(t *testing.T) {
	tokenManager := auth.NewTokenManager("test-secret")
	handler := NewAuthHandler(errorUserRepo{}, tokenManager, config.Config{DefaultLocale: "en"})

	req := httptest.NewRequest(http.MethodPost, "/v1/auth/anonymous", nil)
	rec := httptest.NewRecorder()
	handler.Anonymous(rec, req)
	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestReminderHandlerErrors(t *testing.T) {
	tokenManager := auth.NewTokenManager("test-secret")
	handler := NewReminderHandler(errorReminderRepo{}, memory.NewStore())

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Post("/v1/reminders", handler.Create)
	r.Get("/v1/reminders", handler.List)
	r.Patch("/v1/reminders/{id}", handler.Update)
	r.Delete("/v1/reminders/{id}", handler.Delete)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	createBody := []byte(`{"title":"Task","type":"place","category":"shop","latitude":1,"longitude":2,"radius_m":10}`)
	createReq := httptest.NewRequest(http.MethodPost, "/v1/reminders", bytes.NewReader(createBody))
	createReq.Header.Set("Authorization", "Bearer "+token)
	createRec := httptest.NewRecorder()
	r.ServeHTTP(createRec, createReq)
	require.Equal(t, http.StatusInternalServerError, createRec.Code)

	listReq := httptest.NewRequest(http.MethodGet, "/v1/reminders", nil)
	listReq.Header.Set("Authorization", "Bearer "+token)
	listRec := httptest.NewRecorder()
	r.ServeHTTP(listRec, listReq)
	require.Equal(t, http.StatusInternalServerError, listRec.Code)

	updateReq := httptest.NewRequest(http.MethodPatch, "/v1/reminders/1", bytes.NewReader([]byte(`{"status":"done"}`)))
	updateReq.Header.Set("Authorization", "Bearer "+token)
	updateRec := httptest.NewRecorder()
	r.ServeHTTP(updateRec, updateReq)
	require.Equal(t, http.StatusInternalServerError, updateRec.Code)

	deleteReq := httptest.NewRequest(http.MethodDelete, "/v1/reminders/1", nil)
	deleteReq.Header.Set("Authorization", "Bearer "+token)
	deleteRec := httptest.NewRecorder()
	r.ServeHTTP(deleteRec, deleteReq)
	require.Equal(t, http.StatusInternalServerError, deleteRec.Code)
}

func TestReminderHandlerNotFound(t *testing.T) {
	tokenManager := auth.NewTokenManager("test-secret")
	handler := NewReminderHandler(notFoundReminderRepo{}, memory.NewStore())

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Post("/v1/reminders", handler.Create)
	r.Patch("/v1/reminders/{id}", handler.Update)
	r.Delete("/v1/reminders/{id}", handler.Delete)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	updateReq := httptest.NewRequest(http.MethodPatch, "/v1/reminders/1", bytes.NewReader([]byte(`{"status":"done"}`)))
	updateReq.Header.Set("Authorization", "Bearer "+token)
	updateRec := httptest.NewRecorder()
	r.ServeHTTP(updateRec, updateReq)
	require.Equal(t, http.StatusNotFound, updateRec.Code)

	deleteReq := httptest.NewRequest(http.MethodDelete, "/v1/reminders/1", nil)
	deleteReq.Header.Set("Authorization", "Bearer "+token)
	deleteRec := httptest.NewRecorder()
	r.ServeHTTP(deleteRec, deleteReq)
	require.Equal(t, http.StatusNotFound, deleteRec.Code)
}

func TestPlaceHandlerProviderError(t *testing.T) {
	store := memory.NewStore()
	placeService := service.NewPlaceService(store, errorProvider{})
	placeHandler := NewPlaceHandler(placeService)
	tokenManager := auth.NewTokenManager("test-secret")

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Get("/v1/places/search", placeHandler.Search)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/v1/places/search?query=test&lat=1&lng=2", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestReminderCreatePlaceRepoError(t *testing.T) {
	tokenManager := auth.NewTokenManager("test-secret")
	handler := NewReminderHandler(memory.NewStore(), errorPlaceRepo{})

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Post("/v1/reminders", handler.Create)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	createBody := []byte(`{"title":"Task","type":"place","category":"shop","radius_m":10,"place":{"provider":"x","provider_place_id":"y","name":"z","address":"a","latitude":1,"longitude":2}}`)
	createReq := httptest.NewRequest(http.MethodPost, "/v1/reminders", bytes.NewReader(createBody))
	createReq.Header.Set("Authorization", "Bearer "+token)
	createRec := httptest.NewRecorder()
	r.ServeHTTP(createRec, createReq)
	require.Equal(t, http.StatusInternalServerError, createRec.Code)
}

func TestReminderUpdateNotFoundAfterSave(t *testing.T) {
	tokenManager := auth.NewTokenManager("test-secret")
	handler := NewReminderHandler(updateNotFoundRepo{}, memory.NewStore())

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Post("/v1/reminders", handler.Create)
	r.Patch("/v1/reminders/{id}", handler.Update)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	updateReq := httptest.NewRequest(http.MethodPatch, "/v1/reminders/1", bytes.NewReader([]byte(`{"status":"done"}`)))
	updateReq.Header.Set("Authorization", "Bearer "+token)
	updateRec := httptest.NewRecorder()
	r.ServeHTTP(updateRec, updateReq)
	require.Equal(t, http.StatusNotFound, updateRec.Code)
}

func TestReminderUpdateInvalidJSON(t *testing.T) {
	store := memory.NewStore()
	tokenManager := auth.NewTokenManager("test-secret")
	handler := NewReminderHandler(store, store)

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Post("/v1/reminders", handler.Create)
	r.Patch("/v1/reminders/{id}", handler.Update)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	createBody := []byte(`{"title":"Task","type":"place","category":"shop","latitude":1,"longitude":2,"radius_m":10}`)
	createReq := httptest.NewRequest(http.MethodPost, "/v1/reminders", bytes.NewReader(createBody))
	createReq.Header.Set("Authorization", "Bearer "+token)
	createRec := httptest.NewRecorder()
	r.ServeHTTP(createRec, createReq)
	require.Equal(t, http.StatusCreated, createRec.Code)

	var created map[string]interface{}
	require.NoError(t, json.Unmarshal(createRec.Body.Bytes(), &created))
	reminderID := created["id"].(string)

	updateReq := httptest.NewRequest(http.MethodPatch, "/v1/reminders/"+reminderID, bytes.NewReader([]byte("{invalid")))
	updateReq.Header.Set("Authorization", "Bearer "+token)
	updateRec := httptest.NewRecorder()
	r.ServeHTTP(updateRec, updateReq)
	require.Equal(t, http.StatusBadRequest, updateRec.Code)
}

func TestReminderUpdatePlaceRepoError(t *testing.T) {
	store := memory.NewStore()
	tokenManager := auth.NewTokenManager("test-secret")
	handler := NewReminderHandler(store, errorPlaceRepo{})

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Post("/v1/reminders", handler.Create)
	r.Patch("/v1/reminders/{id}", handler.Update)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	createBody := []byte(`{"title":"Task","type":"place","category":"shop","latitude":1,"longitude":2,"radius_m":10}`)
	createReq := httptest.NewRequest(http.MethodPost, "/v1/reminders", bytes.NewReader(createBody))
	createReq.Header.Set("Authorization", "Bearer "+token)
	createRec := httptest.NewRecorder()
	r.ServeHTTP(createRec, createReq)
	require.Equal(t, http.StatusCreated, createRec.Code)

	var created map[string]interface{}
	require.NoError(t, json.Unmarshal(createRec.Body.Bytes(), &created))
	reminderID := created["id"].(string)

	updateBody := []byte(`{"place":{"provider":"x","provider_place_id":"y","name":"z","address":"a","latitude":1,"longitude":2}}`)
	updateReq := httptest.NewRequest(http.MethodPatch, "/v1/reminders/"+reminderID, bytes.NewReader(updateBody))
	updateReq.Header.Set("Authorization", "Bearer "+token)
	updateRec := httptest.NewRecorder()
	r.ServeHTTP(updateRec, updateReq)
	require.Equal(t, http.StatusInternalServerError, updateRec.Code)
}
