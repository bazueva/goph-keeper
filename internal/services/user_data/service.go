package userdata

import (
	"context"
	"errors"
	"fmt"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/pagination"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	nonceSize         = 12
	tagSize           = 16
	minBinaryDataSize = nonceSize + tagSize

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

	CountUserData(
		ctx context.Context,
		userID int64,
	) (uint64, error)

	ListUserData(
		ctx context.Context,
		userID int64,
		offset uint64,
		limit uint32,
	) ([]entities.UserData, error)

	Update(
		ctx context.Context,
		data entities.UserData,
	) (entities.UserData, error)

	Delete(
		ctx context.Context,
		userID int64,
		dataID uuid.UUID,
		version uint32,
	) error
}

// FileStorage определяет методы работы с бинарными файлами.
type FileStorage interface {
	Save(userID int64, data []byte) (string, error)
	Read(userID int64, fileName string) ([]byte, error)
	Delete(userID int64, fileName string) error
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

	if dataType == entities.UserDataTypeBinary && len(binaryData) == 0 {
		return entities.UserData{}, entities.ErrInvalidBinaryData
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

	if len(encryptedData) < tagSize {
		return entities.ErrInvalidEncryptedData
	}

	if len(encryptedData) > maxUserDataSize {
		return entities.ErrUserDataTooLarge
	}

	if len(nonce) != nonceSize {
		return entities.ErrInvalidNonce
	}

	if dataType == entities.UserDataTypeBinary {
		if len(binaryData) != 0 &&
			len(binaryData) < minBinaryDataSize {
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

// ListUserData список записей пользователя
func (s *service) ListUserData(
	ctx context.Context,
	userID int64,
	p *pagination.Pagination,
) ([]entities.UserData, error) {
	totalItems, err := s.repository.CountUserData(ctx, userID)
	if err != nil {
		return nil, err
	}

	p.SetTotalItems(totalItems)

	if p.Offset() >= totalItems {
		return []entities.UserData{}, nil
	}

	return s.repository.ListUserData(
		ctx,
		userID,
		p.Offset(),
		p.PerPage(),
	)
}

// UpdateUserData обновляет запись пользователя
func (s *service) UpdateUserData(
	ctx context.Context,
	userID int64,
	req entities.UpdateUserDataRequest,
) (entities.UserData, error) {
	if req.Version == 0 {
		return entities.UserData{}, entities.ErrInvalidUserDataVersion
	}

	data, err := s.repository.GetByID(ctx, userID, req.DataID)
	if err != nil {
		return entities.UserData{}, err
	}

	if data.Version != req.Version {
		return entities.UserData{}, entities.ErrUserDataVersionConflict
	}

	if err := validateUserData(
		data.Type,
		req.EncryptedData,
		req.Nonce,
		req.BinaryData,
	); err != nil {
		return entities.UserData{}, err
	}

	if data.Type == entities.UserDataTypeBinary &&
		(data.FilePath == nil || *data.FilePath == "") {
		return entities.UserData{}, errors.New("binary file path is missing")
	}

	data.EncryptedData = req.EncryptedData
	data.Nonce = req.Nonce

	oldFilePath := data.FilePath

	var newFilePath *string

	if len(req.BinaryData) != 0 {
		filePath, err := s.fileStorage.Save(userID, req.BinaryData)
		if err != nil {
			return entities.UserData{}, fmt.Errorf("save binary data: %w", err)
		}

		newFilePath = &filePath
		data.FilePath = newFilePath
	}

	result, err := s.repository.Update(ctx, data)
	if err != nil {
		if newFilePath != nil {
			if errors.Is(err, entities.ErrUserDataVersionConflict) {
				s.deleteBinaryFile(userID, *newFilePath)
			} else {
				s.logger.Error(
					"Failed to update user data after saving binary file",
					zap.Int64("user_id", userID),
					zap.String("file_path", *newFilePath),
					zap.Error(err),
				)
			}
		}

		return entities.UserData{}, fmt.Errorf("update user data: %w", err)
	}

	if newFilePath != nil && oldFilePath != nil {
		s.deleteBinaryFile(userID, *oldFilePath)
	}

	return result, nil
}

func (s *service) deleteBinaryFile(
	userID int64,
	filePath string,
) {
	if err := s.fileStorage.Delete(userID, filePath); err != nil {
		s.logger.Error(
			"Failed to delete binary file",
			zap.Int64("user_id", userID),
			zap.String("file_path", filePath),
			zap.Error(err),
		)
	}
}

// DeleteUserData удаляет запись пользователя
func (s *service) DeleteUserData(
	ctx context.Context,
	userID int64,
	req entities.DeleteUserDataRequest,
) error {
	if req.Version == 0 {
		return entities.ErrInvalidUserDataVersion
	}

	data, err := s.repository.GetByID(ctx, userID, req.DataID)
	if err != nil {
		return err
	}

	if data.Version != req.Version {
		return entities.ErrUserDataVersionConflict
	}

	if err := s.repository.Delete(
		ctx,
		userID,
		req.DataID,
		req.Version,
	); err != nil {
		return fmt.Errorf("delete user data: %w", err)
	}

	if data.Type == entities.UserDataTypeBinary &&
		data.FilePath != nil &&
		*data.FilePath != "" {
		s.deleteBinaryFile(userID, *data.FilePath)
	}

	return nil
}
