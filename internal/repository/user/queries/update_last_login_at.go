package queries

import (
	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"
	"github.com/go-jet/jet/v2/postgres"
)

// UpdateLastLoginAt формирует запрос обновления времени последнего входа пользователя.
func UpdateLastLoginAt(userID int64) postgres.UpdateStatement {
	return table.Users.UPDATE(
		table.Users.LastLoginAt,
	).SET(
		postgres.NOW(),
	).WHERE(
		table.Users.ID.EQ(postgres.Int64(userID)),
	)
}
