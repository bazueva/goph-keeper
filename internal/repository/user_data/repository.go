package userdata

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/repository/user_data/queries"
	"github.com/google/uuid"
)

type repository struct {
	db *sql.DB
}

// NewRepository создаёт репозиторий для данных пользователей.
func NewRepository(db *sql.DB) *repository {
	return &repository{
		db: db,
	}
}

// Create создаёт новую запись.
func (r *repository) Create(
	ctx context.Context,
	data entities.UserData,
) (entities.UserData, error) {
	query, args := queries.NewCreateUserData(data).Sql()

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&data.ID,
		&data.Version,
		&data.CreatedAt,
		&data.UpdatedAt,
	)
	if err != nil {
		return entities.UserData{}, fmt.Errorf("create user data: %w", err)
	}

	return data, nil
}

// GetByID возвращает данные по идентификатору и идентификатору владельца.
func (r *repository) GetByID(
	ctx context.Context,
	userID int64,
	dataID uuid.UUID,
) (entities.UserData, error) {
	query, args := queries.GetUserDataByID(userID, dataID).Sql()

	var data entities.UserData

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&data.ID,
		&data.UserID,
		&data.Type,
		&data.EncryptedData,
		&data.Nonce,
		&data.FilePath,
		&data.Version,
		&data.CreatedAt,
		&data.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return entities.UserData{}, entities.ErrUserDataNotFound
	}
	if err != nil {
		return entities.UserData{}, fmt.Errorf("get user data by id: %w", err)
	}

	return data, nil
}

// CountUserData общее количество записей пользователя.
func (r *repository) CountUserData(
	ctx context.Context,
	userID int64,
) (uint64, error) {
	query, args := queries.CountUserData(userID).Sql()

	var count uint64

	err := r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count user data: %w", err)
	}

	return count, nil
}

// ListUserData получение списка записей пользователя
func (r *repository) ListUserData(
	ctx context.Context,
	userID int64,
	offset uint64,
	limit uint32,
) ([]entities.UserData, error) {
	query, args := queries.ListUserData(userID, offset, limit).Sql()

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list user data: %w", err)
	}
	defer rows.Close()

	result := make([]entities.UserData, 0)

	for rows.Next() {
		data := entities.UserData{
			UserID: userID,
		}

		err := rows.Scan(
			&data.ID,
			&data.Type,
			&data.EncryptedData,
			&data.Nonce,
			&data.Version,
			&data.CreatedAt,
			&data.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan user data: %w", err)
		}

		result = append(result, data)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user data: %w", err)
	}

	return result, nil
}

// Update обновляет данные пользователя
func (r *repository) Update(
	ctx context.Context,
	data entities.UserData,
) (entities.UserData, error) {
	query, args := queries.NewUpdateUserData(data).Sql()

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&data.Version,
		&data.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return entities.UserData{}, entities.ErrUserDataVersionConflict
	}
	if err != nil {
		return entities.UserData{}, fmt.Errorf("update user data: %w", err)
	}

	return data, nil
}

// Delete удаляет запись
func (r *repository) Delete(
	ctx context.Context,
	userID int64,
	dataID uuid.UUID,
	version uint32,
) error {
	query, args := queries.NewDeleteUserData(
		userID,
		dataID,
		version,
	).Sql()

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("delete user data: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return entities.ErrUserDataVersionConflict
	}

	return nil
}
