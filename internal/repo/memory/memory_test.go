package memory

import (
	"context"
	"testing"

	"reminder-backend/internal/domain"
	"reminder-backend/internal/repo"
)

func TestUserRepo(t *testing.T) {
	store := NewStore()
	user := domain.User{ID: "u1", Locale: "en"}
	_, err := store.CreateUser(context.Background(), user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, err = store.GetUserByID(context.Background(), "u1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, err = store.GetUserByID(context.Background(), "missing")
	if err != repo.ErrNotFound {
		t.Fatalf("expected not found")
	}
}

func TestReminderRepo(t *testing.T) {
	store := NewStore()
	reminder := domain.Reminder{ID: "r1", UserID: "u1", Title: "Buy", Type: "place", Latitude: 1, Longitude: 2, RadiusM: 10, Status: "active"}
	_, err := store.CreateReminder(context.Background(), reminder)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	items, err := store.ListRemindersByUser(context.Background(), "u1")
	if err != nil || len(items) != 1 {
		t.Fatalf("expected list")
	}
	_, err = store.GetReminderByID(context.Background(), "r1", "u1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	reminder.Status = "done"
	_, err = store.UpdateReminder(context.Background(), reminder)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := store.DeleteReminder(context.Background(), "r1", "u1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := store.DeleteReminder(context.Background(), "r1", "u1"); err != repo.ErrNotFound {
		t.Fatalf("expected not found")
	}
}

func TestPlaceRepo(t *testing.T) {
	store := NewStore()
	place := domain.Place{ID: "p1", Provider: "test", ProviderPlaceID: "x", Name: "Shop", Address: "Addr", Latitude: 1, Longitude: 2, Types: []string{"store"}}
	_, err := store.UpsertPlace(context.Background(), place)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, err = store.GetPlaceByProviderID(context.Background(), "test", "x")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
