package app

import (
	"context"
	"net/http"

	"reminder-backend/internal/auth"
	"reminder-backend/internal/config"
	"reminder-backend/internal/handlers"
	"reminder-backend/internal/repo/postgres"
	"reminder-backend/internal/service"
)

type App struct {
	Router http.Handler
	DB     *postgres.DB
}

var newDB = postgres.New

func New(ctx context.Context, cfg config.Config) (*App, error) {
	db, err := newDB(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	userRepo := postgres.NewUserRepo(db)
	reminderRepo := postgres.NewReminderRepo(db)
	placeRepo := postgres.NewPlaceRepo(db)

	tokenManager := auth.NewTokenManager(cfg.JWTSecret)
	placeProvider := service.NewGooglePlacesProvider(cfg.GooglePlacesKey)
	placeService := service.NewPlaceService(placeRepo, placeProvider)

	authHandler := handlers.NewAuthHandler(userRepo, tokenManager, cfg)
	reminderHandler := handlers.NewReminderHandler(reminderRepo, placeRepo)
	placeHandler := handlers.NewPlaceHandler(placeService)

	r := buildRouter(tokenManager, authHandler, reminderHandler, placeHandler)

	return &App{Router: r, DB: db}, nil
}
