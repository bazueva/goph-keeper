package entities

import (
	"time"

	"github.com/google/uuid"
)

type Vault struct {
	ID           uuid.UUID
	UserID       int64
	EncryptedKey []byte
	Salt         []byte
	ArgonTime    uint32
	ArgonMemory  uint32
	ArgonThreads uint8
	ArgonKeyLen  uint32
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
