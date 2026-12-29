package queries

import (
	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"
	"github.com/go-jet/jet/v2/postgres"
)

// GetVaultByUserID создаёт запрос для получения
// хранилища по идентификатору пользователя.
func GetVaultByUserID(userID int64) postgres.SelectStatement {
	return postgres.SELECT(
		table.Vaults.ID,
		table.Vaults.UserID,
		table.Vaults.EncryptedKey,
		table.Vaults.Salt,
		table.Vaults.ArgonTime,
		table.Vaults.ArgonMemory,
		table.Vaults.ArgonThreads,
		table.Vaults.ArgonKeyLen,
		table.Vaults.CreatedAt,
		table.Vaults.UpdatedAt,
	).
		FROM(table.Vaults).
		WHERE(table.Vaults.UserID.EQ(postgres.Int64(userID)))
}
