package queries

import (
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"
	"github.com/go-jet/jet/v2/postgres"
)

// NewUpdateUserData запрос для обновления данных пользователя.
func NewUpdateUserData(
	data entities.UserData,
) postgres.UpdateStatement {
	return table.UserData.
		UPDATE(
			table.UserData.EncryptedData,
			table.UserData.Nonce,
			table.UserData.FilePath,
			table.UserData.Version,
			table.UserData.UpdatedAt,
		).
		SET(
			data.EncryptedData,
			data.Nonce,
			data.FilePath,
			table.UserData.Version.ADD(postgres.Int(1)),
			postgres.NOW(),
		).
		WHERE(
			table.UserData.ID.EQ(postgres.UUID(data.ID)).
				AND(table.UserData.UserID.EQ(postgres.Int64(data.UserID))).
				AND(table.UserData.Version.EQ(postgres.Int64(int64(data.Version)))),
		).
		RETURNING(
			table.UserData.Version,
			table.UserData.UpdatedAt,
		)
}
