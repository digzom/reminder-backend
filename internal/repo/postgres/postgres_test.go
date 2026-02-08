package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"

	"reminder-backend/internal/domain"
	"reminder-backend/internal/repo"
)

func TestUserRepo(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	db := NewWithPool(mock)
	userRepo := NewUserRepo(db)

	user := domain.User{ID: "u1", Locale: "en", CreatedAt: time.Now().UTC()}
	mock.ExpectQuery("INSERT INTO users").WithArgs(user.ID, user.Locale, user.CreatedAt).
		WillReturnRows(pgxmock.NewRows([]string{"id", "locale", "created_at"}).AddRow(user.ID, user.Locale, user.CreatedAt))

	created, err := userRepo.CreateUser(context.Background(), user)
	require.NoError(t, err)
	require.Equal(t, user.ID, created.ID)

	mock.ExpectQuery("INSERT INTO users").WithArgs(user.ID, user.Locale, user.CreatedAt).
		WillReturnError(errors.New("insert error"))
	_, err = userRepo.CreateUser(context.Background(), user)
	require.Error(t, err)

	mock.ExpectQuery("SELECT id, locale, created_at FROM users").WithArgs(user.ID).
		WillReturnRows(pgxmock.NewRows([]string{"id", "locale", "created_at"}).AddRow(user.ID, user.Locale, user.CreatedAt))
	_, err = userRepo.GetUserByID(context.Background(), user.ID)
	require.NoError(t, err)

	mock.ExpectQuery("SELECT id, locale, created_at FROM users").WithArgs("missing").
		WillReturnError(pgx.ErrNoRows)
	_, err = userRepo.GetUserByID(context.Background(), "missing")
	require.Equal(t, repo.ErrNotFound, err)

	mock.ExpectQuery("SELECT id, locale, created_at FROM users").WithArgs("boom").
		WillReturnError(errors.New("select error"))
	_, err = userRepo.GetUserByID(context.Background(), "boom")
	require.Error(t, err)
}

func TestReminderRepo(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	db := NewWithPool(mock)
	reminderRepo := NewReminderRepo(db)

	reminder := domain.Reminder{
		ID:        "r1",
		UserID:    "u1",
		Title:     "Buy",
		Notes:     "",
		Type:      "place",
		Category:  "",
		Status:    "active",
		PlaceID:   nil,
		Latitude:  1,
		Longitude: 2,
		RadiusM:   100,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	mock.ExpectQuery("INSERT INTO reminders").WithArgs(
		reminder.ID, reminder.UserID, reminder.Title, reminder.Notes, reminder.Type, reminder.Category,
		reminder.Status, reminder.PlaceID, reminder.Latitude, reminder.Longitude, reminder.RadiusM,
		reminder.CreatedAt, reminder.UpdatedAt,
	).WillReturnRows(pgxmock.NewRows([]string{"id", "user_id", "title", "notes", "type", "category", "status", "place_id", "latitude", "longitude", "radius_m", "created_at", "updated_at"}).
		AddRow(reminder.ID, reminder.UserID, reminder.Title, reminder.Notes, reminder.Type, reminder.Category, reminder.Status, reminder.PlaceID, reminder.Latitude, reminder.Longitude, reminder.RadiusM, reminder.CreatedAt, reminder.UpdatedAt))

	_, err = reminderRepo.CreateReminder(context.Background(), reminder)
	require.NoError(t, err)

	mock.ExpectQuery("INSERT INTO reminders").WithArgs(
		reminder.ID, reminder.UserID, reminder.Title, reminder.Notes, reminder.Type, reminder.Category,
		reminder.Status, reminder.PlaceID, reminder.Latitude, reminder.Longitude, reminder.RadiusM,
		reminder.CreatedAt, reminder.UpdatedAt,
	).WillReturnError(errors.New("insert error"))
	_, err = reminderRepo.CreateReminder(context.Background(), reminder)
	require.Error(t, err)

	mock.ExpectQuery("SELECT id, user_id, title, notes").WithArgs(reminder.ID, reminder.UserID).
		WillReturnRows(pgxmock.NewRows([]string{"id", "user_id", "title", "notes", "type", "category", "status", "place_id", "latitude", "longitude", "radius_m", "created_at", "updated_at"}).
			AddRow(reminder.ID, reminder.UserID, reminder.Title, reminder.Notes, reminder.Type, reminder.Category, reminder.Status, reminder.PlaceID, reminder.Latitude, reminder.Longitude, reminder.RadiusM, reminder.CreatedAt, reminder.UpdatedAt))
	_, err = reminderRepo.GetReminderByID(context.Background(), reminder.ID, reminder.UserID)
	require.NoError(t, err)

	mock.ExpectQuery("SELECT id, user_id, title, notes").WithArgs("missing", reminder.UserID).
		WillReturnError(pgx.ErrNoRows)
	_, err = reminderRepo.GetReminderByID(context.Background(), "missing", reminder.UserID)
	require.Equal(t, repo.ErrNotFound, err)

	mock.ExpectQuery("SELECT id, user_id, title, notes").WithArgs(reminder.UserID).
		WillReturnRows(pgxmock.NewRows([]string{"id", "user_id", "title", "notes", "type", "category", "status", "place_id", "latitude", "longitude", "radius_m", "created_at", "updated_at"}).
			AddRow(reminder.ID, reminder.UserID, reminder.Title, reminder.Notes, reminder.Type, reminder.Category, reminder.Status, reminder.PlaceID, reminder.Latitude, reminder.Longitude, reminder.RadiusM, reminder.CreatedAt, reminder.UpdatedAt))
	items, err := reminderRepo.ListRemindersByUser(context.Background(), reminder.UserID)
	require.NoError(t, err)
	require.Len(t, items, 1)

	mock.ExpectQuery("SELECT id, user_id, title, notes").WithArgs("err").
		WillReturnError(errors.New("list error"))
	_, err = reminderRepo.ListRemindersByUser(context.Background(), "err")
	require.Error(t, err)

	reminder.Status = "done"
	reminder.UpdatedAt = time.Now().UTC()
	mock.ExpectQuery("UPDATE reminders").WithArgs(
		reminder.Title, reminder.Notes, reminder.Type, reminder.Category, reminder.Status,
		reminder.PlaceID, reminder.Latitude, reminder.Longitude, reminder.RadiusM, reminder.UpdatedAt, reminder.ID, reminder.UserID,
	).WillReturnRows(pgxmock.NewRows([]string{"id", "user_id", "title", "notes", "type", "category", "status", "place_id", "latitude", "longitude", "radius_m", "created_at", "updated_at"}).
		AddRow(reminder.ID, reminder.UserID, reminder.Title, reminder.Notes, reminder.Type, reminder.Category, reminder.Status, reminder.PlaceID, reminder.Latitude, reminder.Longitude, reminder.RadiusM, reminder.CreatedAt, reminder.UpdatedAt))
	_, err = reminderRepo.UpdateReminder(context.Background(), reminder)
	require.NoError(t, err)

	mock.ExpectQuery("UPDATE reminders").WithArgs(
		reminder.Title, reminder.Notes, reminder.Type, reminder.Category, reminder.Status,
		reminder.PlaceID, reminder.Latitude, reminder.Longitude, reminder.RadiusM, reminder.UpdatedAt, "missing", reminder.UserID,
	).WillReturnError(pgx.ErrNoRows)
	_, err = reminderRepo.UpdateReminder(context.Background(), domain.Reminder{ID: "missing", UserID: reminder.UserID, Title: reminder.Title, Notes: reminder.Notes, Type: reminder.Type, Category: reminder.Category, Status: reminder.Status, PlaceID: reminder.PlaceID, Latitude: reminder.Latitude, Longitude: reminder.Longitude, RadiusM: reminder.RadiusM, UpdatedAt: reminder.UpdatedAt})
	require.Equal(t, repo.ErrNotFound, err)

	mock.ExpectQuery("UPDATE reminders").WithArgs(
		reminder.Title, reminder.Notes, reminder.Type, reminder.Category, reminder.Status,
		reminder.PlaceID, reminder.Latitude, reminder.Longitude, reminder.RadiusM, reminder.UpdatedAt, reminder.ID, reminder.UserID,
	).WillReturnError(errors.New("update error"))
	_, err = reminderRepo.UpdateReminder(context.Background(), reminder)
	require.Error(t, err)

	mock.ExpectExec("DELETE FROM reminders").WithArgs(reminder.ID, reminder.UserID).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))
	require.NoError(t, reminderRepo.DeleteReminder(context.Background(), reminder.ID, reminder.UserID))

	mock.ExpectExec("DELETE FROM reminders").WithArgs("missing", reminder.UserID).
		WillReturnResult(pgxmock.NewResult("DELETE", 0))
	require.Equal(t, repo.ErrNotFound, reminderRepo.DeleteReminder(context.Background(), "missing", reminder.UserID))

	mock.ExpectExec("DELETE FROM reminders").WithArgs("error", reminder.UserID).
		WillReturnError(errors.New("delete error"))
	require.Error(t, reminderRepo.DeleteReminder(context.Background(), "error", reminder.UserID))
}

func TestPlaceRepoAndEventRepo(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	db := NewWithPool(mock)
	placeRepo := NewPlaceRepo(db)
	eventRepo := NewEventRepo(db)

	place := domain.Place{ID: "p1", Provider: "google_places", ProviderPlaceID: "abc", Name: "Shop", Address: "Addr", Latitude: 1, Longitude: 2, Types: []string{"store"}, UpdatedAt: time.Now().UTC()}
	mock.ExpectQuery("INSERT INTO places").WithArgs(place.ID, place.Provider, place.ProviderPlaceID, place.Name, place.Address, place.Latitude, place.Longitude, place.Types, place.UpdatedAt).
		WillReturnRows(pgxmock.NewRows([]string{"id", "provider", "provider_place_id", "name", "address", "latitude", "longitude", "types", "updated_at"}).
			AddRow(place.ID, place.Provider, place.ProviderPlaceID, place.Name, place.Address, place.Latitude, place.Longitude, place.Types, place.UpdatedAt))
	_, err = placeRepo.UpsertPlace(context.Background(), place)
	require.NoError(t, err)

	mock.ExpectQuery("INSERT INTO places").WithArgs(place.ID, place.Provider, place.ProviderPlaceID, place.Name, place.Address, place.Latitude, place.Longitude, place.Types, place.UpdatedAt).
		WillReturnError(errors.New("upsert error"))
	_, err = placeRepo.UpsertPlace(context.Background(), place)
	require.Error(t, err)

	mock.ExpectQuery("SELECT id, provider, provider_place_id").WithArgs(place.Provider, place.ProviderPlaceID).
		WillReturnRows(pgxmock.NewRows([]string{"id", "provider", "provider_place_id", "name", "address", "latitude", "longitude", "types", "updated_at"}).
			AddRow(place.ID, place.Provider, place.ProviderPlaceID, place.Name, place.Address, place.Latitude, place.Longitude, place.Types, place.UpdatedAt))
	_, err = placeRepo.GetPlaceByProviderID(context.Background(), place.Provider, place.ProviderPlaceID)
	require.NoError(t, err)

	mock.ExpectQuery("SELECT id, provider, provider_place_id").WithArgs("missing", "missing").
		WillReturnError(pgx.ErrNoRows)
	_, err = placeRepo.GetPlaceByProviderID(context.Background(), "missing", "missing")
	require.Equal(t, repo.ErrNotFound, err)

	event := domain.ReminderEvent{ID: "e1", ReminderID: "r1", EventType: "enter", TriggeredAt: time.Now().UTC()}
	mock.ExpectQuery("INSERT INTO reminder_events").WithArgs(event.ID, event.ReminderID, event.EventType, event.TriggeredAt).
		WillReturnRows(pgxmock.NewRows([]string{"id", "reminder_id", "event_type", "triggered_at"}).AddRow(event.ID, event.ReminderID, event.EventType, event.TriggeredAt))
	_, err = eventRepo.CreateReminderEvent(context.Background(), event)
	require.NoError(t, err)

	mock.ExpectQuery("INSERT INTO reminder_events").WithArgs(event.ID, event.ReminderID, event.EventType, event.TriggeredAt).
		WillReturnError(errors.New("event error"))
	_, err = eventRepo.CreateReminderEvent(context.Background(), event)
	require.Error(t, err)
}

func TestDBHelpers(t *testing.T) {
	_, err := New(context.Background(), "://bad")
	require.Error(t, err)

	db := &DB{}
	db.Close()
}
