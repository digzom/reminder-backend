package memory

import (
	"context"
	"sync"
	"time"

	"reminder-backend/internal/domain"
	"reminder-backend/internal/repo"
)

type Store struct {
	mu        sync.Mutex
	users     map[string]domain.User
	reminders map[string]domain.Reminder
	places    map[string]domain.Place
}

func NewStore() *Store {
	return &Store{
		users:     make(map[string]domain.User),
		reminders: make(map[string]domain.Reminder),
		places:    make(map[string]domain.Place),
	}
}

func (s *Store) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	user.CreatedAt = time.Now().UTC()
	s.users[user.ID] = user
	return user, nil
}

func (s *Store) GetUserByID(ctx context.Context, id string) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	user, ok := s.users[id]
	if !ok {
		return domain.User{}, repo.ErrNotFound
	}
	return user, nil
}

func (s *Store) CreateReminder(ctx context.Context, reminder domain.Reminder) (domain.Reminder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	reminder.CreatedAt = now
	reminder.UpdatedAt = now
	s.reminders[reminder.ID] = reminder
	return reminder, nil
}

func (s *Store) GetReminderByID(ctx context.Context, id string, userID string) (domain.Reminder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	reminder, ok := s.reminders[id]
	if !ok || reminder.UserID != userID {
		return domain.Reminder{}, repo.ErrNotFound
	}
	return reminder, nil
}

func (s *Store) ListRemindersByUser(ctx context.Context, userID string) ([]domain.Reminder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := []domain.Reminder{}
	for _, reminder := range s.reminders {
		if reminder.UserID == userID {
			items = append(items, reminder)
		}
	}
	return items, nil
}

func (s *Store) UpdateReminder(ctx context.Context, reminder domain.Reminder) (domain.Reminder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.reminders[reminder.ID]
	if !ok || existing.UserID != reminder.UserID {
		return domain.Reminder{}, repo.ErrNotFound
	}
	reminder.CreatedAt = existing.CreatedAt
	reminder.UpdatedAt = time.Now().UTC()
	s.reminders[reminder.ID] = reminder
	return reminder, nil
}

func (s *Store) DeleteReminder(ctx context.Context, id string, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	reminder, ok := s.reminders[id]
	if !ok || reminder.UserID != userID {
		return repo.ErrNotFound
	}
	delete(s.reminders, id)
	return nil
}

func (s *Store) UpsertPlace(ctx context.Context, place domain.Place) (domain.Place, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := place.Provider + ":" + place.ProviderPlaceID
	place.UpdatedAt = time.Now().UTC()
	if place.ID == "" {
		if existing, ok := s.places[key]; ok {
			place.ID = existing.ID
		}
	}
	s.places[key] = place
	return place, nil
}

func (s *Store) GetPlaceByProviderID(ctx context.Context, provider string, providerPlaceID string) (domain.Place, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := provider + ":" + providerPlaceID
	place, ok := s.places[key]
	if !ok {
		return domain.Place{}, repo.ErrNotFound
	}
	return place, nil
}

func (s *Store) CreateReminderEvent(ctx context.Context, event domain.ReminderEvent) (domain.ReminderEvent, error) {
	event.TriggeredAt = time.Now().UTC()
	return event, nil
}

var _ repo.UserRepository = (*Store)(nil)
var _ repo.ReminderRepository = (*Store)(nil)
var _ repo.PlaceRepository = (*Store)(nil)
var _ repo.ReminderEventRepository = (*Store)(nil)
