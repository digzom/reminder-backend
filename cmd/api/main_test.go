package main

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/pashagolub/pgxmock/v4"

	"reminder-backend/internal/app"
	"reminder-backend/internal/config"
	"reminder-backend/internal/repo/postgres"
)

func TestValidateConfig(t *testing.T) {
	if err := validateConfig(config.Config{}); err == nil {
		t.Fatalf("expected error")
	}
	if err := validateConfig(config.Config{DatabaseURL: "postgres://"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRun(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer mock.Close()

	builder := func(ctx context.Context, cfg config.Config) (*app.App, error) {
		return &app.App{
			Router: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
			DB: postgres.NewWithPool(mock),
		}, nil
	}

	stop := make(chan os.Signal, 1)
	go func() {
		time.Sleep(20 * time.Millisecond)
		stop <- os.Interrupt
	}()

	if err := run(context.Background(), config.Config{DatabaseURL: "mock", Port: "0"}, builder, stop); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunBuilderError(t *testing.T) {
	stop := make(chan os.Signal, 1)
	builder := func(ctx context.Context, cfg config.Config) (*app.App, error) {
		return nil, os.ErrInvalid
	}
	if err := run(context.Background(), config.Config{DatabaseURL: "mock", Port: "0"}, builder, stop); err == nil {
		t.Fatalf("expected error")
	}
}

func TestRunContextCancel(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer mock.Close()

	builder := func(ctx context.Context, cfg config.Config) (*app.App, error) {
		return &app.App{
			Router: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
			DB: postgres.NewWithPool(mock),
		}, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()

	if err := run(ctx, config.Config{DatabaseURL: "mock", Port: "0"}, builder, make(chan os.Signal, 1)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunServerError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer mock.Close()

	builder := func(ctx context.Context, cfg config.Config) (*app.App, error) {
		return &app.App{
			Router: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
			DB: postgres.NewWithPool(mock),
		}, nil
	}

	if err := run(context.Background(), config.Config{DatabaseURL: "mock", Port: "bad"}, builder, make(chan os.Signal, 1)); err == nil {
		t.Fatalf("expected error")
	}
}

func TestRunInvalidConfig(t *testing.T) {
	if err := run(context.Background(), config.Config{}, nil, make(chan os.Signal, 1)); err == nil {
		t.Fatalf("expected error")
	}
}

func TestMainFunction(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer mock.Close()

	prev := appBuilder
	appBuilder = func(ctx context.Context, cfg config.Config) (*app.App, error) {
		return &app.App{
			Router: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
			DB: postgres.NewWithPool(mock),
		}, nil
	}
	defer func() { appBuilder = prev }()

	t.Setenv("DATABASE_URL", "mock")
	t.Setenv("PORT", "0")

	done := make(chan struct{})
	go func() {
		main()
		close(done)
	}()

	time.Sleep(20 * time.Millisecond)
	proc, _ := os.FindProcess(os.Getpid())
	_ = proc.Signal(os.Interrupt)

	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("main did not exit")
	}
}
