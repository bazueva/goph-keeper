package queries

import (
	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"
	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
)

// DeleteSession формирует запрос на удаление сессии пользователя.
func DeleteSession(sessionID uuid.UUID) postgres.DeleteStatement {
	return table.Sessions.DELETE().WHERE(
		table.Sessions.ID.EQ(postgres.UUID(sessionID)),
	)
}
