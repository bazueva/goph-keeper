package queries

import (
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"
	"github.com/go-jet/jet/v2/postgres"
)

// NewCreateUserData создаёт запрос для добавления
// приватных данных пользователя.
func NewCreateUserData(data entities.UserData) postgres.InsertStatement {
	var encryptedData any
	if data.EncryptedData != nil {
		encryptedData = data.EncryptedData
	}

	var filePath any
	if data.FilePath != nil {
		filePath = *data.FilePath
	}

	return table.UserData.
		INSERT(
			table.UserData.UserID,
			table.UserData.Type,
			table.UserData.EncryptedData,
			table.UserData.Nonce,
			table.UserData.FilePath,
		).
		VALUES(
			data.UserID,
			string(data.Type),
			encryptedData,
			data.Nonce,
			filePath,
		).
		RETURNING(
			table.UserData.ID,
			table.UserData.Version,
			table.UserData.CreatedAt,
			table.UserData.UpdatedAt,
		)
}
