package queries

import (
	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"
	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
)

// GetUserDataByID создаёт запрос для получения
// данных по идентификатору и идентификатору владельца.
func GetUserDataByID(
	userID int64,
	dataID uuid.UUID,
) postgres.SelectStatement {
	return postgres.SELECT(
		table.UserData.ID,
		table.UserData.UserID,
		table.UserData.Type,
		table.UserData.EncryptedData,
		table.UserData.Nonce,
		table.UserData.FilePath,
		table.UserData.Version,
		table.UserData.CreatedAt,
		table.UserData.UpdatedAt,
	).
		FROM(table.UserData).
		WHERE(
			table.UserData.ID.EQ(postgres.UUID(dataID)).
				AND(table.UserData.UserID.EQ(postgres.Int64(userID))),
		)
}
