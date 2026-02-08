package postgres

import (
	"context"

	"reminder-backend/internal/domain"
	"reminder-backend/internal/repo"
)

type EventRepo struct {
	db *DB
}

func NewEventRepo(db *DB) *EventRepo {
	return &EventRepo{db: db}
}

func (r *EventRepo) CreateReminderEvent(ctx context.Context, event domain.ReminderEvent) (domain.ReminderEvent, error) {
	query := `
INSERT INTO reminder_events (id, reminder_id, event_type, triggered_at)
VALUES ($1,$2,$3,$4)
RETURNING id, reminder_id, event_type, triggered_at`
	row := r.db.pool.QueryRow(ctx, query, event.ID, event.ReminderID, event.EventType, event.TriggeredAt)
	var result domain.ReminderEvent
	err := row.Scan(&result.ID, &result.ReminderID, &result.EventType, &result.TriggeredAt)
	return result, err
}

var _ repo.ReminderEventRepository = (*EventRepo)(nil)
