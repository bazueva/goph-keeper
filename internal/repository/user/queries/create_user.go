package queries

import (
	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"

	"github.com/go-jet/jet/v2/postgres"
)

// NewCreateUser создаёт запрос для добавления нового пользователя
func NewCreateUser(login, passwordHash string) postgres.InsertStatement {
	return table.Users.
		INSERT(
			table.Users.Login,
			table.Users.PasswordHash,
		).
		VALUES(
			login,
			passwordHash,
		).
		RETURNING(table.Users.ID)
}
