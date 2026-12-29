package userdata

import (
	"context"
	"errors"
	"fmt"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	nonceSize         = 12
	maxUserDataSize   = 64 * 1024
	maxBinaryDataSize = 2 * 1024 * 1024
)

// UserDataRepository определяет методы работы с данными пользователей.
type UserDataRepository interface {
	Create(
		ctx context.Context,
		data entities.UserData,
	) (entities.UserData, error)

	GetByID(
		ctx context.Context,
		userID int64,
		dataID uuid.UUID,
	) (entities.UserData, error)
}

// FileStorage определяет методы работы с бинарными файлами.
type FileStorage interface {
	Save(userID int64, data []byte) (string, error)
	Read(userID int64, fileName string) ([]byte, error)
}
type service struct {
	repository  UserDataRepository
	fileStorage FileStorage

	logger *zap.Logger
}

// NewService создаёт сервис управления приватными данными.
func NewService(
	repository UserDataRepository,
	fileStorage FileStorage,
	logger *zap.Logger,
) *service {
	return &service{
		repository:  repository,
		fileStorage: fileStorage,
		logger:      logger,
	}
}

// CreateUserData создаёт приватную запись пользователя.
func (s *service) CreateUserData(
	ctx context.Context,
	userID int64,
	dataType entities.UserDataType,
	encryptedData []byte,
	nonce []byte,
	binaryData []byte,
) (entities.UserData, error) {
	if err := validateUserData(
		dataType,
		encryptedData,
		nonce,
		binaryData,
	); err != nil {
		return entities.UserData{}, err
	}

	data := entities.UserData{
		UserID:        userID,
		Type:          dataType,
		EncryptedData: encryptedData,
		Nonce:         nonce,
	}

	if dataType == entities.UserDataTypeBinary {
		filePath, err := s.fileStorage.Save(userID, binaryData)
		if err != nil {
			return entities.UserData{}, fmt.Errorf("save binary data: %w", err)
		}

		data.FilePath = &filePath
	}

	result, err := s.repository.Create(ctx, data)
	if err != nil {
		if data.FilePath != nil {
			s.logger.Error(
				"Failed to create user data after saving binary file",
				zap.Int64("user_id", userID),
				zap.String("file_path", *data.FilePath),
				zap.Error(err),
			)
		}

		return entities.UserData{}, fmt.Errorf("create user data: %w", err)
	}

	return result, nil
}

// GetUserData возвращает данные пользователя по идентификатору.
func (s *service) GetUserData(
	ctx context.Context,
	userID int64,
	dataID uuid.UUID,
) (entities.UserData, error) {
	data, err := s.repository.GetByID(ctx, userID, dataID)
	if err != nil {
		return entities.UserData{}, err
	}

	if data.Type != entities.UserDataTypeBinary {
		return data, nil
	}

	if data.FilePath == nil || *data.FilePath == "" {
		return entities.UserData{}, errors.New("binary file path is missing")
	}

	binaryData, err := s.fileStorage.Read(userID, *data.FilePath)
	if err != nil {
		return entities.UserData{}, fmt.Errorf("read binary data: %w", err)
	}

	data.BinaryData = binaryData

	return data, nil
}

// validateUserData проверяет тип, размер и состав приватных данных.
func validateUserData(
	dataType entities.UserDataType,
	encryptedData []byte,
	nonce []byte,
	binaryData []byte,
) error {
	switch dataType {
	case entities.UserDataTypeCredentials,
		entities.UserDataTypeText,
		entities.UserDataTypeBinary,
		entities.UserDataTypeCard:
	default:
		return entities.ErrInvalidUserDataType
	}

	if len(encryptedData) == 0 {
		return entities.ErrInvalidEncryptedData
	}

	if len(encryptedData) > maxUserDataSize {
		return entities.ErrUserDataTooLarge
	}

	if len(nonce) != nonceSize {
		return entities.ErrInvalidNonce
	}

	if dataType == entities.UserDataTypeBinary {
		if len(binaryData) == 0 {
			return entities.ErrInvalidBinaryData
		}

		if len(binaryData) > maxBinaryDataSize {
			return entities.ErrUserDataTooLarge
		}
	} else if len(binaryData) != 0 {
		return entities.ErrInvalidBinaryData
	}

	return nil
}
