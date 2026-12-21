package queries

import (
	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"
	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
)

// GetActiveSession формирует запрос на получение активной сессии.
func GetActiveSession(sessionID uuid.UUID) postgres.SelectStatement {
	return table.Sessions.SELECT(
		table.Sessions.ID,
		table.Sessions.UserID,
		table.Sessions.CreatedAt,
		table.Sessions.UpdatedAt,
		table.Sessions.ExpiresAt,
	).WHERE(
		table.Sessions.ID.EQ(postgres.UUID(sessionID)).
			AND(table.Sessions.ExpiresAt.GT(postgres.NOW())),
	)
}
