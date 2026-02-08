package app

import (
	"context"
	"testing"

	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"

	"reminder-backend/internal/config"
	"reminder-backend/internal/repo/postgres"
)

func TestNewApp(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	prev := newDB
	newDB = func(ctx context.Context, databaseURL string) (*postgres.DB, error) {
		return postgres.NewWithPool(mock), nil
	}
	defer func() { newDB = prev }()

	app, err := New(context.Background(), config.Config{DatabaseURL: "mock"})
	require.NoError(t, err)
	require.NotNil(t, app.Router)
	app.DB.Close()
}
