package repo

import (
	"context"

	"reminder-backend/internal/domain"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user domain.User) (domain.User, error)
	GetUserByID(ctx context.Context, id string) (domain.User, error)
}

type ReminderRepository interface {
	CreateReminder(ctx context.Context, reminder domain.Reminder) (domain.Reminder, error)
	GetReminderByID(ctx context.Context, id string, userID string) (domain.Reminder, error)
	ListRemindersByUser(ctx context.Context, userID string) ([]domain.Reminder, error)
	UpdateReminder(ctx context.Context, reminder domain.Reminder) (domain.Reminder, error)
	DeleteReminder(ctx context.Context, id string, userID string) error
}

type PlaceRepository interface {
	UpsertPlace(ctx context.Context, place domain.Place) (domain.Place, error)
	GetPlaceByProviderID(ctx context.Context, provider string, providerPlaceID string) (domain.Place, error)
}

type ReminderEventRepository interface {
	CreateReminderEvent(ctx context.Context, event domain.ReminderEvent) (domain.ReminderEvent, error)
}
