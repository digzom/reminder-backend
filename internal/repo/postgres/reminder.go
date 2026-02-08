package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"reminder-backend/internal/domain"
	"reminder-backend/internal/repo"
)

type ReminderRepo struct {
	db *DB
}

func NewReminderRepo(db *DB) *ReminderRepo {
	return &ReminderRepo{db: db}
}

func (r *ReminderRepo) CreateReminder(ctx context.Context, reminder domain.Reminder) (domain.Reminder, error) {
	query := `
INSERT INTO reminders (id, user_id, title, notes, type, category, status, place_id, latitude, longitude, radius_m, created_at, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
RETURNING id, user_id, title, notes, type, category, status, place_id, latitude, longitude, radius_m, created_at, updated_at`
	row := r.db.pool.QueryRow(ctx, query,
		reminder.ID, reminder.UserID, reminder.Title, reminder.Notes, reminder.Type, reminder.Category,
		reminder.Status, reminder.PlaceID, reminder.Latitude, reminder.Longitude, reminder.RadiusM,
		reminder.CreatedAt, reminder.UpdatedAt,
	)
	var result domain.Reminder
	err := row.Scan(&result.ID, &result.UserID, &result.Title, &result.Notes, &result.Type, &result.Category, &result.Status,
		&result.PlaceID, &result.Latitude, &result.Longitude, &result.RadiusM, &result.CreatedAt, &result.UpdatedAt)
	return result, err
}

func (r *ReminderRepo) GetReminderByID(ctx context.Context, id string, userID string) (domain.Reminder, error) {
	query := `
SELECT id, user_id, title, notes, type, category, status, place_id, latitude, longitude, radius_m, created_at, updated_at
FROM reminders WHERE id = $1 AND user_id = $2`
	row := r.db.pool.QueryRow(ctx, query, id, userID)
	var reminder domain.Reminder
	err := row.Scan(&reminder.ID, &reminder.UserID, &reminder.Title, &reminder.Notes, &reminder.Type, &reminder.Category,
		&reminder.Status, &reminder.PlaceID, &reminder.Latitude, &reminder.Longitude, &reminder.RadiusM,
		&reminder.CreatedAt, &reminder.UpdatedAt)
	if err == pgx.ErrNoRows {
		return domain.Reminder{}, repo.ErrNotFound
	}
	return reminder, err
}

func (r *ReminderRepo) ListRemindersByUser(ctx context.Context, userID string) ([]domain.Reminder, error) {
	query := `
SELECT id, user_id, title, notes, type, category, status, place_id, latitude, longitude, radius_m, created_at, updated_at
FROM reminders WHERE user_id = $1 ORDER BY updated_at DESC`
	rows, err := r.db.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.Reminder{}
	for rows.Next() {
		var reminder domain.Reminder
		err = rows.Scan(&reminder.ID, &reminder.UserID, &reminder.Title, &reminder.Notes, &reminder.Type, &reminder.Category,
			&reminder.Status, &reminder.PlaceID, &reminder.Latitude, &reminder.Longitude, &reminder.RadiusM,
			&reminder.CreatedAt, &reminder.UpdatedAt)
		if err != nil {
			return nil, err
		}
		items = append(items, reminder)
	}
	return items, rows.Err()
}

func (r *ReminderRepo) UpdateReminder(ctx context.Context, reminder domain.Reminder) (domain.Reminder, error) {
	query := `
UPDATE reminders
SET title = $1, notes = $2, type = $3, category = $4, status = $5, place_id = $6, latitude = $7, longitude = $8, radius_m = $9, updated_at = $10
WHERE id = $11 AND user_id = $12
RETURNING id, user_id, title, notes, type, category, status, place_id, latitude, longitude, radius_m, created_at, updated_at`
	row := r.db.pool.QueryRow(ctx, query, reminder.Title, reminder.Notes, reminder.Type, reminder.Category, reminder.Status,
		reminder.PlaceID, reminder.Latitude, reminder.Longitude, reminder.RadiusM, reminder.UpdatedAt, reminder.ID, reminder.UserID)
	var result domain.Reminder
	err := row.Scan(&result.ID, &result.UserID, &result.Title, &result.Notes, &result.Type, &result.Category, &result.Status,
		&result.PlaceID, &result.Latitude, &result.Longitude, &result.RadiusM, &result.CreatedAt, &result.UpdatedAt)
	if err == pgx.ErrNoRows {
		return domain.Reminder{}, repo.ErrNotFound
	}
	return result, err
}

func (r *ReminderRepo) DeleteReminder(ctx context.Context, id string, userID string) error {
	commandTag, err := r.db.pool.Exec(ctx, `DELETE FROM reminders WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return repo.ErrNotFound
	}
	return nil
}

var _ repo.ReminderRepository = (*ReminderRepo)(nil)
