package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"reminder-backend/internal/domain"
	apphttp "reminder-backend/internal/http"
	"reminder-backend/internal/repo"
	"reminder-backend/internal/validation"
)

type ReminderHandler struct {
	reminders repo.ReminderRepository
	places    repo.PlaceRepository
}

func NewReminderHandler(reminders repo.ReminderRepository, places repo.PlaceRepository) *ReminderHandler {
	return &ReminderHandler{reminders: reminders, places: places}
}

type PlaceInput struct {
	Provider        string   `json:"provider"`
	ProviderPlaceID string   `json:"provider_place_id"`
	Name            string   `json:"name"`
	Address         string   `json:"address"`
	Latitude        float64  `json:"latitude"`
	Longitude       float64  `json:"longitude"`
	Types           []string `json:"types"`
}

type ReminderInput struct {
	Title     string      `json:"title"`
	Notes     string      `json:"notes"`
	Type      string      `json:"type"`
	Category  string      `json:"category"`
	Status    string      `json:"status"`
	PlaceID   *string     `json:"place_id"`
	Place     *PlaceInput `json:"place"`
	Latitude  float64     `json:"latitude"`
	Longitude float64     `json:"longitude"`
	RadiusM   int         `json:"radius_m"`
}

func (h *ReminderHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := apphttp.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input ReminderInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	if input.Place != nil {
		place := domain.Place{
			ID:              uuid.NewString(),
			Provider:        input.Place.Provider,
			ProviderPlaceID: input.Place.ProviderPlaceID,
			Name:            input.Place.Name,
			Address:         input.Place.Address,
			Latitude:        input.Place.Latitude,
			Longitude:       input.Place.Longitude,
			Types:           input.Place.Types,
			UpdatedAt:       time.Now().UTC(),
		}
		saved, err := h.places.UpsertPlace(r.Context(), place)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to save place")
			return
		}
		input.PlaceID = &saved.ID
		if input.Latitude == 0 && input.Longitude == 0 {
			input.Latitude = saved.Latitude
			input.Longitude = saved.Longitude
		}
	}

	if err := validation.ValidateReminder(input.Title, input.Type, input.Category, input.Latitude, input.Longitude, input.RadiusM); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validation.ValidateStatus(input.Status); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	status := input.Status
	if status == "" {
		status = validation.StatusActive
	}

	now := time.Now().UTC()
	reminder := domain.Reminder{
		ID:        uuid.NewString(),
		UserID:    userID,
		Title:     input.Title,
		Notes:     input.Notes,
		Type:      input.Type,
		Category:  input.Category,
		Status:    status,
		PlaceID:   input.PlaceID,
		Latitude:  input.Latitude,
		Longitude: input.Longitude,
		RadiusM:   input.RadiusM,
		CreatedAt: now,
		UpdatedAt: now,
	}
	created, err := h.reminders.CreateReminder(r.Context(), reminder)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create reminder")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *ReminderHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := apphttp.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	items, err := h.reminders.ListRemindersByUser(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list reminders")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *ReminderHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := apphttp.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id := chi.URLParam(r, "id")
	existing, err := h.reminders.GetReminderByID(r.Context(), id, userID)
	if err != nil {
		if err == repo.ErrNotFound {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to fetch reminder")
		return
	}

	var input ReminderInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	if input.Place != nil {
		place := domain.Place{
			ID:              uuid.NewString(),
			Provider:        input.Place.Provider,
			ProviderPlaceID: input.Place.ProviderPlaceID,
			Name:            input.Place.Name,
			Address:         input.Place.Address,
			Latitude:        input.Place.Latitude,
			Longitude:       input.Place.Longitude,
			Types:           input.Place.Types,
			UpdatedAt:       time.Now().UTC(),
		}
		saved, err := h.places.UpsertPlace(r.Context(), place)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to save place")
			return
		}
		input.PlaceID = &saved.ID
		if input.Latitude == 0 && input.Longitude == 0 {
			input.Latitude = saved.Latitude
			input.Longitude = saved.Longitude
		}
	}

	title := input.Title
	if title == "" {
		title = existing.Title
	}
	reminderType := input.Type
	if reminderType == "" {
		reminderType = existing.Type
	}
	category := input.Category
	if category == "" {
		category = existing.Category
	}
	status := input.Status
	if status == "" {
		status = existing.Status
	}
	latitude := input.Latitude
	longitude := input.Longitude
	radius := input.RadiusM
	if latitude == 0 && longitude == 0 {
		latitude = existing.Latitude
		longitude = existing.Longitude
	}
	if radius == 0 {
		radius = existing.RadiusM
	}

	if err := validation.ValidateReminder(title, reminderType, category, latitude, longitude, radius); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validation.ValidateStatus(status); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	existing.Title = title
	existing.Notes = input.Notes
	existing.Type = reminderType
	existing.Category = category
	existing.Status = status
	existing.PlaceID = input.PlaceID
	existing.Latitude = latitude
	existing.Longitude = longitude
	existing.RadiusM = radius
	existing.UpdatedAt = time.Now().UTC()

	updated, err := h.reminders.UpdateReminder(r.Context(), existing)
	if err != nil {
		if err == repo.ErrNotFound {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update reminder")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *ReminderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := apphttp.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id := chi.URLParam(r, "id")
	err := h.reminders.DeleteReminder(r.Context(), id, userID)
	if err != nil {
		if err == repo.ErrNotFound {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete reminder")
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}
