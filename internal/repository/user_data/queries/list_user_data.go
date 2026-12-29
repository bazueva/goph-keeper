package queries

import (
	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"
	"github.com/go-jet/jet/v2/postgres"
)

// ListUserData запрос для получения записей пользователя.
func ListUserData(
	userID int64,
	offset uint64,
	limit uint32,
) postgres.SelectStatement {
	return postgres.SELECT(
		table.UserData.ID,
		table.UserData.Type,
		table.UserData.EncryptedData,
		table.UserData.Nonce,
		table.UserData.Version,
		table.UserData.CreatedAt,
		table.UserData.UpdatedAt,
	).
		FROM(table.UserData).
		WHERE(
			table.UserData.UserID.EQ(postgres.Int64(userID)),
		).
		ORDER_BY(
			table.UserData.CreatedAt.DESC(),
			table.UserData.ID.DESC(),
		).
		LIMIT(int64(limit)).
		OFFSET(int64(offset))
}
