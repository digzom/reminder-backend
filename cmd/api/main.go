package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"reminder-backend/internal/app"
	"reminder-backend/internal/config"
)

func main() {
	cfg := config.Load()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	if err := run(context.Background(), cfg, appBuilder, stop); err != nil {
		log.Fatal(err)
	}
}

func validateConfig(cfg config.Config) error {
	if cfg.DatabaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	return nil
}

var appBuilder = app.New

func run(ctx context.Context, cfg config.Config, builder func(context.Context, config.Config) (*app.App, error), stop <-chan os.Signal) error {
	if err := validateConfig(cfg); err != nil {
		return err
	}
	application, err := builder(ctx, cfg)
	if err != nil {
		return err
	}
	defer application.DB.Close()

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           application.Router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErr <- err
			return
		}
		serverErr <- nil
	}()

	select {
	case <-stop:
	case <-ctx.Done():
	case err := <-serverErr:
		if err != nil {
			return err
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	return nil
}
