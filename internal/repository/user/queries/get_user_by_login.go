package queries

import (
	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"
	"github.com/go-jet/jet/v2/postgres"
)

// GetUserByLogin формирует запрос получения пользователя по логину.
func GetUserByLogin(login string) postgres.SelectStatement {
	return table.Users.SELECT(
		table.Users.ID,
		table.Users.Login,
		table.Users.PasswordHash,
	).WHERE(
		table.Users.Login.EQ(postgres.String(login)),
	)
}
