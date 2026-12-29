package queries

import (
	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"
	"github.com/go-jet/jet/v2/postgres"
)

// CountUserData запрос для получения общего количества записей
func CountUserData(userID int64) postgres.SelectStatement {
	return postgres.SELECT(
		postgres.COUNT(postgres.STAR),
	).
		FROM(table.UserData).
		WHERE(
			table.UserData.UserID.EQ(postgres.Int64(userID)),
		)
}
