package app

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"reminder-backend/internal/auth"
	"reminder-backend/internal/handlers"
	apphttp "reminder-backend/internal/http"
)

func buildRouter(tokenManager *auth.TokenManager, authHandler *handlers.AuthHandler, reminderHandler *handlers.ReminderHandler, placeHandler *handlers.PlaceHandler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(10 * time.Second))

	r.Get("/health", handlers.Health)
	r.Post("/v1/auth/anonymous", authHandler.Anonymous)

	r.Group(func(protected chi.Router) {
		protected.Use(apphttp.AuthMiddleware(tokenManager))
		protected.Route("/v1/reminders", func(r chi.Router) {
			r.Post("/", reminderHandler.Create)
			r.Get("/", reminderHandler.List)
			r.Patch("/{id}", reminderHandler.Update)
			r.Delete("/{id}", reminderHandler.Delete)
		})

		protected.Route("/v1/places", func(r chi.Router) {
			r.Get("/search", placeHandler.Search)
			r.Get("/nearby", placeHandler.Nearby)
		})
	})

	return r
}
