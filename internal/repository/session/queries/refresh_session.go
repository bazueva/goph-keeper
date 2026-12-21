package queries

import (
	"time"

	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"
	"github.com/go-jet/jet/v2/postgres"
)

// RefreshSession формирует запрос на обновление активной сессии.
func RefreshSession(
	oldTokenHash []byte,
	newTokenHash []byte,
	expiresAt time.Time,
) postgres.UpdateStatement {
	return table.Sessions.UPDATE(
		table.Sessions.RefreshTokenHash,
		table.Sessions.ExpiresAt,
		table.Sessions.UpdatedAt,
	).SET(
		newTokenHash,
		expiresAt,
		postgres.NOW(),
	).WHERE(
		table.Sessions.RefreshTokenHash.EQ(postgres.Bytea(oldTokenHash)).
			AND(table.Sessions.ExpiresAt.GT(postgres.NOW())),
	).RETURNING(
		table.Sessions.ID,
		table.Sessions.UserID,
		table.Sessions.CreatedAt,
		table.Sessions.UpdatedAt,
		table.Sessions.ExpiresAt,
	)
}
