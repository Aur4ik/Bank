package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Aur4ik/Bank_system/internal/models"
	"github.com/jackc/pgx/v5"
)

func (r *UserRepo) Create(ctx context.Context, user *models.User) error {
	query := `
	INSERT INTO users(name, email, password_hash, role)
	VALUES ($1, $2, $3, $4)
	RETURNING id, role, created_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		user.Name,
		user.Email,
		user.PasswordHash,
		user.Role,
	).Scan(&user.ID, &user.Role, &user.CreatedAt)

	if err != nil {
		return fmt.Errorf("user not created: %w", err)
	}

	return nil
}

func (r *UserRepo) GetUserByID(ctx context.Context, id uint) (*models.User, error) {
	query := `
	SELECT id, name, email, password_hash, role, created_at
	FROM users
	WHERE id = $1
	`

	var user models.User
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepo) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
	SELECT id, name, email, password_hash, role, created_at
	FROM users
	WHERE email = $1
	`

	var user models.User
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepo) Me(ctx context.Context, id uint) (*models.User, error) {
	query := `
	SELECT id, name, email, role, created_at
	FROM users
	WHERE id = $1
	`

	var user models.User
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Role,
		&user.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}
