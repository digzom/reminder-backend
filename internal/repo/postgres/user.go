package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"reminder-backend/internal/domain"
	"reminder-backend/internal/repo"
)

type UserRepo struct {
	db *DB
}

func NewUserRepo(db *DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	query := `
INSERT INTO users (id, locale, created_at)
VALUES ($1, $2, $3)
RETURNING id, locale, created_at`
	row := r.db.pool.QueryRow(ctx, query, user.ID, user.Locale, user.CreatedAt)
	var result domain.User
	err := row.Scan(&result.ID, &result.Locale, &result.CreatedAt)
	return result, err
}

func (r *UserRepo) GetUserByID(ctx context.Context, id string) (domain.User, error) {
	query := `SELECT id, locale, created_at FROM users WHERE id = $1`
	row := r.db.pool.QueryRow(ctx, query, id)
	var user domain.User
	err := row.Scan(&user.ID, &user.Locale, &user.CreatedAt)
	if err == pgx.ErrNoRows {
		return domain.User{}, repo.ErrNotFound
	}
	return user, err
}

var _ repo.UserRepository = (*UserRepo)(nil)
