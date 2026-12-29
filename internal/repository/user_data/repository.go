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
