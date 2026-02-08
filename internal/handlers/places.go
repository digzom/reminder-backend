package handlers

import (
	"net/http"
	"strconv"

	"reminder-backend/internal/service"
)

type PlaceHandler struct {
	service *service.PlaceService
}

func NewPlaceHandler(service *service.PlaceService) *PlaceHandler {
	return &PlaceHandler{service: service}
}

func (h *PlaceHandler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	lat, err := parseFloat(r.URL.Query().Get("lat"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid lat")
		return
	}
	lng, err := parseFloat(r.URL.Query().Get("lng"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid lng")
		return
	}
	if query == "" {
		writeError(w, http.StatusBadRequest, "query is required")
		return
	}
	places, err := h.service.Search(r.Context(), query, lat, lng)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to search places")
		return
	}
	writeJSON(w, http.StatusOK, places)
}

func (h *PlaceHandler) Nearby(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	lat, err := parseFloat(r.URL.Query().Get("lat"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid lat")
		return
	}
	lng, err := parseFloat(r.URL.Query().Get("lng"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid lng")
		return
	}
	radius, err := parseInt(r.URL.Query().Get("radius"), 1000)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid radius")
		return
	}
	if category == "" {
		writeError(w, http.StatusBadRequest, "category is required")
		return
	}
	places, err := h.service.Nearby(r.Context(), category, lat, lng, radius)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to search places")
		return
	}
	writeJSON(w, http.StatusOK, places)
}

func parseFloat(value string) (float64, error) {
	return strconv.ParseFloat(value, 64)
}

func parseInt(value string, fallback int) (int, error) {
	if value == "" {
		return fallback, nil
	}
	return strconv.Atoi(value)
}
