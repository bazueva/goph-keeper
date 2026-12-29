package queries

import (
	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"
	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
)

// NewDeleteUserData запрос для удаления записи пользователя.
func NewDeleteUserData(
	userID int64,
	dataID uuid.UUID,
	version uint32,
) postgres.DeleteStatement {
	return table.UserData.
		DELETE().
		WHERE(
			table.UserData.ID.EQ(postgres.UUID(dataID)).
				AND(table.UserData.UserID.EQ(postgres.Int64(userID))).
				AND(table.UserData.Version.EQ(postgres.Int64(int64(version)))),
		)
}
