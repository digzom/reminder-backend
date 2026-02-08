package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	"reminder-backend/internal/auth"
	apphttp "reminder-backend/internal/http"
	"reminder-backend/internal/repo/memory"
)

func TestRemindersCRUD(t *testing.T) {
	store := memory.NewStore()
	tokenManager := auth.NewTokenManager("test-secret")
	reminderHandler := NewReminderHandler(store, store)

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Route("/v1/reminders", func(r chi.Router) {
		r.Post("/", reminderHandler.Create)
		r.Get("/", reminderHandler.List)
		r.Patch("/{id}", reminderHandler.Update)
		r.Delete("/{id}", reminderHandler.Delete)
	})

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	createPayload := map[string]interface{}{
		"title":     "Buy carrots",
		"type":      "place",
		"category":  "supermarket",
		"latitude":  10.1,
		"longitude": 11.2,
		"radius_m":  120,
	}
	body, _ := json.Marshal(createPayload)
	req := httptest.NewRequest(http.MethodPost, "/v1/reminders/", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)

	var created map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	id, ok := created["id"].(string)
	require.True(t, ok)

	listReq := httptest.NewRequest(http.MethodGet, "/v1/reminders/", nil)
	listReq.Header.Set("Authorization", "Bearer "+token)
	listRec := httptest.NewRecorder()
	r.ServeHTTP(listRec, listReq)
	require.Equal(t, http.StatusOK, listRec.Code)

	updatePayload := map[string]interface{}{"status": "done"}
	updateBody, _ := json.Marshal(updatePayload)
	updateReq := httptest.NewRequest(http.MethodPatch, "/v1/reminders/"+id, bytes.NewReader(updateBody))
	updateReq.Header.Set("Authorization", "Bearer "+token)
	updateRec := httptest.NewRecorder()
	r.ServeHTTP(updateRec, updateReq)
	require.Equal(t, http.StatusOK, updateRec.Code)

	deleteReq := httptest.NewRequest(http.MethodDelete, "/v1/reminders/"+id, nil)
	deleteReq.Header.Set("Authorization", "Bearer "+token)
	deleteRec := httptest.NewRecorder()
	r.ServeHTTP(deleteRec, deleteReq)
	require.Equal(t, http.StatusNoContent, deleteRec.Code)
}

func TestReminderUpdateNotFound(t *testing.T) {
	store := memory.NewStore()
	tokenManager := auth.NewTokenManager("test-secret")
	reminderHandler := NewReminderHandler(store, store)

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Patch("/v1/reminders/{id}", reminderHandler.Update)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	updateReq := httptest.NewRequest(http.MethodPatch, "/v1/reminders/missing", bytes.NewReader([]byte(`{"status":"done"}`)))
	updateReq.Header.Set("Authorization", "Bearer "+token)
	updateRec := httptest.NewRecorder()
	r.ServeHTTP(updateRec, updateReq)
	require.Equal(t, http.StatusNotFound, updateRec.Code)
}

func TestReminderCreateWithPlace(t *testing.T) {
	store := memory.NewStore()
	tokenManager := auth.NewTokenManager("test-secret")
	reminderHandler := NewReminderHandler(store, store)

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Post("/v1/reminders", reminderHandler.Create)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	payload := map[string]interface{}{
		"title":    "Buy carrots",
		"type":     "place",
		"category": "supermarket",
		"radius_m": 120,
		"place": map[string]interface{}{
			"provider":          "google_places",
			"provider_place_id": "abc",
			"name":              "Supermarket",
			"address":           "Street",
			"latitude":          10.1,
			"longitude":         11.2,
			"types":             []string{"grocery"},
		},
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/v1/reminders", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)
}

func TestReminderUpdateInvalidStatus(t *testing.T) {
	store := memory.NewStore()
	tokenManager := auth.NewTokenManager("test-secret")
	reminderHandler := NewReminderHandler(store, store)

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Post("/v1/reminders", reminderHandler.Create)
	r.Patch("/v1/reminders/{id}", reminderHandler.Update)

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

	updateBody := []byte(`{"status":"invalid"}`)
	updateReq := httptest.NewRequest(http.MethodPatch, "/v1/reminders/"+reminderID, bytes.NewReader(updateBody))
	updateReq.Header.Set("Authorization", "Bearer "+token)
	updateRec := httptest.NewRecorder()
	r.ServeHTTP(updateRec, updateReq)
	require.Equal(t, http.StatusBadRequest, updateRec.Code)
}

func TestReminderUpdateUsesExistingFields(t *testing.T) {
	store := memory.NewStore()
	tokenManager := auth.NewTokenManager("test-secret")
	reminderHandler := NewReminderHandler(store, store)

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Post("/v1/reminders", reminderHandler.Create)
	r.Patch("/v1/reminders/{id}", reminderHandler.Update)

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

	updateReq := httptest.NewRequest(http.MethodPatch, "/v1/reminders/"+reminderID, bytes.NewReader([]byte(`{}`)))
	updateReq.Header.Set("Authorization", "Bearer "+token)
	updateRec := httptest.NewRecorder()
	r.ServeHTTP(updateRec, updateReq)
	require.Equal(t, http.StatusOK, updateRec.Code)
}

func TestReminderCreateInvalidStatus(t *testing.T) {
	store := memory.NewStore()
	tokenManager := auth.NewTokenManager("test-secret")
	reminderHandler := NewReminderHandler(store, store)

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Post("/v1/reminders", reminderHandler.Create)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	createBody := []byte(`{"title":"Task","type":"place","category":"shop","latitude":1,"longitude":2,"radius_m":10,"status":"bad"}`)
	createReq := httptest.NewRequest(http.MethodPost, "/v1/reminders", bytes.NewReader(createBody))
	createReq.Header.Set("Authorization", "Bearer "+token)
	createRec := httptest.NewRecorder()
	r.ServeHTTP(createRec, createReq)
	require.Equal(t, http.StatusBadRequest, createRec.Code)
}

func TestRemindersUnauthorized(t *testing.T) {
	store := memory.NewStore()
	tokenManager := auth.NewTokenManager("test-secret")
	reminderHandler := NewReminderHandler(store, store)

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Post("/v1/reminders", reminderHandler.Create)

	req := httptest.NewRequest(http.MethodPost, "/v1/reminders", bytes.NewReader([]byte(`{"title":"x"}`)))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestRemindersValidation(t *testing.T) {
	store := memory.NewStore()
	tokenManager := auth.NewTokenManager("test-secret")
	reminderHandler := NewReminderHandler(store, store)

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Post("/v1/reminders", reminderHandler.Create)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/v1/reminders", bytes.NewReader([]byte(`{"type":"place"}`)))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestRemindersInvalidJSON(t *testing.T) {
	store := memory.NewStore()
	tokenManager := auth.NewTokenManager("test-secret")
	reminderHandler := NewReminderHandler(store, store)

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Post("/v1/reminders", reminderHandler.Create)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/v1/reminders", bytes.NewReader([]byte("{invalid")))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestRemindersDeleteNotFound(t *testing.T) {
	store := memory.NewStore()
	tokenManager := auth.NewTokenManager("test-secret")
	reminderHandler := NewReminderHandler(store, store)

	r := chi.NewRouter()
	r.Use(apphttp.AuthMiddleware(tokenManager))
	r.Delete("/v1/reminders/{id}", reminderHandler.Delete)

	token, err := tokenManager.SignUser("user-1")
	require.NoError(t, err)

	deleteReq := httptest.NewRequest(http.MethodDelete, "/v1/reminders/missing", nil)
	deleteReq.Header.Set("Authorization", "Bearer "+token)
	deleteRec := httptest.NewRecorder()
	r.ServeHTTP(deleteRec, deleteReq)
	require.Equal(t, http.StatusNotFound, deleteRec.Code)
}
