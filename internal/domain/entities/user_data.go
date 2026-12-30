package entities

import (
	"time"

	"github.com/google/uuid"
)

type UserDataType string

const (
	UserDataTypeCredentials UserDataType = "credentials"
	UserDataTypeText        UserDataType = "text"
	UserDataTypeBinary      UserDataType = "binary"
	UserDataTypeCard        UserDataType = "card"
)

type UserData struct {
	ID            uuid.UUID
	UserID        int64
	Type          UserDataType
	EncryptedData []byte
	Nonce         []byte
	FilePath      *string
	Version       uint32
	CreatedAt     time.Time
	UpdatedAt     time.Time

	BinaryData []byte
}

type UpdateUserDataRequest struct {
	DataID        uuid.UUID
	Version       uint32
	EncryptedData []byte
	Nonce         []byte
	BinaryData    []byte
}

type DeleteUserDataRequest struct {
	DataID  uuid.UUID
	Version uint32
}
