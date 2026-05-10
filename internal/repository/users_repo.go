package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"

	"bank-service/internal/models"
)

func (r *PostgresRepository) CreateUser(ctx context.Context, u models.User) (models.User, error) {
	q := `
		INSERT INTO users (email, username, password_hash) 
		VALUES ($1,$2,$3) RETURNING id, created_at`
	err := r.db.QueryRowContext(ctx, q, u.Email, u.Username, u.PasswordHash).Scan(&u.ID, &u.CreatedAt)
	if pgErr, ok := err.(*pq.Error); ok && pgErr.Code == "23505" {
		return models.User{}, ErrConflict
	}
	return u, err
}

func (r *PostgresRepository) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	var u models.User
	q := `
		SELECT id, email, username, password_hash, created_at 
		FROM users 
		WHERE email=$1`
	err := r.db.QueryRowContext(ctx, q, email).Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	return u, err
}

func (r *PostgresRepository) GetUserByUsername(ctx context.Context, username string) (models.User, error) {
	var u models.User
	q := `
		SELECT id, email, username, password_hash, created_at 
		FROM users 
		WHERE username=$1`
	err := r.db.QueryRowContext(ctx, q, username).Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	return u, err
}

func (r *PostgresRepository) GetUserByID(ctx context.Context, userID int64) (models.User, error) {
	var u models.User
	err := r.db.QueryRowContext(ctx, `
		SELECT id, email, username, password_hash, created_at 
		FROM users 
		WHERE id=$1`, userID).
		Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	return u, err
}
