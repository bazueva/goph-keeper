package queries

import (
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"
	"github.com/go-jet/jet/v2/postgres"
)

// NewCreateVault создаёт запрос для добавления хранилища.
func NewCreateVault(vault entities.Vault) postgres.InsertStatement {
	return table.Vaults.
		INSERT(
			table.Vaults.UserID,
			table.Vaults.EncryptedKey,
			table.Vaults.Salt,
			table.Vaults.ArgonTime,
			table.Vaults.ArgonMemory,
			table.Vaults.ArgonThreads,
			table.Vaults.ArgonKeyLen,
		).
		VALUES(
			vault.UserID,
			vault.EncryptedKey,
			vault.Salt,
			vault.ArgonTime,
			vault.ArgonMemory,
			vault.ArgonThreads,
			vault.ArgonKeyLen,
		).
		RETURNING(
			table.Vaults.ID,
			table.Vaults.CreatedAt,
			table.Vaults.UpdatedAt,
		)
}
