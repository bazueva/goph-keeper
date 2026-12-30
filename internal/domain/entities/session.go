package entities

import (
	"time"

	"github.com/google/uuid"
)

// Session представляет сессию пользователя.
type Session struct {
	ID               uuid.UUID
	UserID           int64
	RefreshTokenHash []byte
	CreatedAt        time.Time
	UpdatedAt        time.Time
	ExpiresAt        time.Time
}
