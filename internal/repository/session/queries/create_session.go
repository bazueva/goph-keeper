package queries

import (
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/schema.gen/gophkeeper/public/table"
	"github.com/go-jet/jet/v2/postgres"
)

// CreateSession формирует запрос на создание сессии пользователя.
func CreateSession(session entities.Session) postgres.InsertStatement {
	return table.Sessions.INSERT(
		table.Sessions.ID,
		table.Sessions.UserID,
		table.Sessions.RefreshTokenHash,
		table.Sessions.ExpiresAt,
	).VALUES(
		session.ID,
		session.UserID,
		session.RefreshTokenHash,
		session.ExpiresAt,
	)
}
