package vault

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/infrastructure/postgres"
	"github.com/bazueva/goph-keeper/internal/repository/vault/queries"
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

func (r *repository) Create(
	ctx context.Context,
	vault entities.Vault,
) (entities.Vault, error) {
	query, args := queries.NewCreateVault(vault).Sql()

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&vault.ID,
		&vault.CreatedAt,
		&vault.UpdatedAt,
	)
	if err != nil {
		if postgres.IsUniqueViolation(err, "vaults_user_id_key") {
			return entities.Vault{}, entities.ErrVaultAlreadyExists
		}

		return entities.Vault{}, fmt.Errorf("create vault: %w", err)
	}

	return vault, nil
}

// GetByUserID возвращает хранилище по идентификатору пользователя.
func (r *repository) GetByUserID(
	ctx context.Context,
	userID int64,
) (entities.Vault, error) {
	query, args := queries.GetVaultByUserID(userID).Sql()

	var vault entities.Vault

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&vault.ID,
		&vault.UserID,
		&vault.EncryptedKey,
		&vault.Salt,
		&vault.ArgonTime,
		&vault.ArgonMemory,
		&vault.ArgonThreads,
		&vault.ArgonKeyLen,
		&vault.CreatedAt,
		&vault.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return entities.Vault{}, entities.ErrVaultNotFound
	}
	if err != nil {
		return entities.Vault{}, fmt.Errorf("get vault by user id: %w", err)
	}

	return vault, nil
}
