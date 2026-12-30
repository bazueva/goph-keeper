// Package user предоставляет методы работы
// с пользователями в базе данных PostgreSQL.
package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/infrastructure/postgres"
	"github.com/bazueva/goph-keeper/internal/repository/user/queries"
)

type repository struct {
	db *sql.DB
}

// NewRepository создаёт репозиторий пользователей.
func NewRepository(db *sql.DB) *repository {
	return &repository{
		db: db,
	}
}

// CreateUser создаёт нового пользователя в базе данных
func (r *repository) CreateUser(
	ctx context.Context,
	login, passwordHash string,
) (int64, error) {
	query, args := queries.NewCreateUser(login, passwordHash).Sql()

	var userID int64

	err := r.db.QueryRowContext(ctx, query, args...).Scan(&userID)
	if err != nil {
		if postgres.IsUniqueViolation(err, "users_login_key") {
			return 0, entities.ErrUserAlreadyExists
		}

		return 0, fmt.Errorf("create user: %w", err)
	}

	return userID, nil
}

// GetUserByLogin возвращает пользователя по логину.
func (r *repository) GetUserByLogin(
	ctx context.Context,
	login string,
) (entities.User, error) {
	query, args := queries.GetUserByLogin(login).Sql()

	var user entities.User

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&user.ID,
		&user.Login,
		&user.PasswordHash,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return entities.User{}, entities.ErrUserNotFound
	}
	if err != nil {
		return entities.User{}, fmt.Errorf("get user by login: %w", err)
	}

	return user, nil
}

// UpdateLastLoginAt обновляет время последнего входа пользователя.
func (r *repository) UpdateLastLoginAt(
	ctx context.Context,
	userID int64,
) error {
	query, args := queries.UpdateLastLoginAt(userID).Sql()

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update last login at: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return entities.ErrUserNotFound
	}

	return nil
}
